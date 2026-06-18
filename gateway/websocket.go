package gateway

import (
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// ClientConnection carries metadata for an accepted WebSocket client.
type ClientConnection struct {
	IP      string
	Conn    *websocket.Conn
	Env     string
	Version string
}

// UpgraderOptions configures the websocket.Upgrader used by the gateway.
type UpgraderOptions struct {
	HandshakeTimeout time.Duration
	WriteBufferSize  int
	ReadBufferSize   int
	// CheckOrigin is passed directly to the websocket.Upgrader.
	// If nil, all origins are allowed (func(r *http.Request) bool { return true }).
	CheckOrigin func(r *http.Request) bool
	// UseBufferPool enables a sync.Pool-backed WriteBufferPool.
	UseBufferPool bool
}

func defaultCheckOrigin(r *http.Request) bool { return true }

// NewWebSocketHandler returns an http.Handler that upgrades WebSocket
// connections and sends them to connCh.
// The HTTP request is expected to provide "version" and "env" query
// parameters; the client IP is taken from r.RemoteAddr.
//
// Note: this standalone handler cannot know when the consumer has stopped, so
// connections submitted after the consumer is shut down may leak. Prefer
// ConnectionProcessor.NewWebSocketHandler when lifecycle management matters.
func NewWebSocketHandler(opts *UpgraderOptions, connCh chan<- ClientConnection) http.Handler {
	return newWebSocketHandler(opts, connCh, nil, nil)
}

// newWebSocketHandler is the internal implementation shared by the public
// NewWebSocketHandler and ConnectionProcessor.NewWebSocketHandler.
// stoppedFn, if non-nil, is consulted before each send to avoid submitting
// connections after shutdown.
func newWebSocketHandler(
	opts *UpgraderOptions,
	connCh chan<- ClientConnection,
	stopCh <-chan struct{},
	stoppedFn func() bool,
) http.Handler {
	if opts == nil {
		opts = &UpgraderOptions{}
	}
	handshake := opts.HandshakeTimeout
	if handshake == 0 {
		handshake = 10 * time.Second
	}
	writeBuf := opts.WriteBufferSize
	if writeBuf == 0 {
		writeBuf = 256
	}
	readBuf := opts.ReadBufferSize
	if readBuf == 0 {
		readBuf = 32
	}
	checkOrigin := opts.CheckOrigin
	if checkOrigin == nil {
		checkOrigin = defaultCheckOrigin
	}

	upgrader := websocket.Upgrader{
		HandshakeTimeout: handshake,
		WriteBufferSize:  writeBuf,
		ReadBufferSize:   readBuf,
		CheckOrigin:      checkOrigin,
	}
	if opts.UseBufferPool {
		upgrader.WriteBufferPool = &sync.Pool{}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			zap.L().Debug("gateway: websocket upgrade failed", zap.Error(err))
			return
		}

		cc := ClientConnection{
			IP:      r.RemoteAddr,
			Conn:    conn,
			Env:     r.URL.Query().Get("env"),
			Version: r.URL.Query().Get("version"),
		}

		// Fast path: if a lifecycle-aware caller has already stopped, close the
		// connection immediately without touching the channel.
		if stoppedFn != nil && stoppedFn() {
			_ = conn.Close()
			return
		}

		select {
		case connCh <- cc:
		case <-stopCh:
			_ = conn.Close()
		default:
			// Channel full: reject connection cleanly.
			zap.L().Warn("gateway: websocket connection channel full, dropping client")
			_ = conn.WriteControl(websocket.CloseInternalServerErr, nil, time.Now().Add(time.Second))
			_ = conn.Close()
		}
	})
}
