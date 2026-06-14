package gateway

import (
	"io"
	"net"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// Proxy holds a pair of connections and pumps data in both directions.
type Proxy struct {
	wg sync.WaitGroup
}

// Start begins full-duplex forwarding between clientConn and serverConn.
// It returns immediately; the forwarding happens in background goroutines.
func (p *Proxy) Start(clientConn, serverConn net.Conn) {
	p.wg.Add(2)
	go p.copyLoop(clientConn, serverConn, "server->client")
	go p.copyLoop(serverConn, clientConn, "client->server")
}

// Wait blocks until both directions have finished (at least one side closed).
func (p *Proxy) Wait() {
	p.wg.Wait()
}

func (p *Proxy) copyLoop(dst, src net.Conn, label string) {
	defer p.wg.Done()
	copied, err := io.Copy(dst, src)
	if err != nil && !isClosedError(err) {
		zap.L().Debug("proxy copy error", zap.String("direction", label), zap.Error(err))
	}
	_ = copied
	// Close the write side of the destination to signal EOF to the other end.
	if cw, ok := dst.(interface{ CloseWrite() error }); ok {
		_ = cw.CloseWrite()
	}
}

func isClosedError(err error) bool {
	if err == nil {
		return false
	}
	if err == io.EOF {
		return true
	}
	if opErr, ok := err.(*net.OpError); ok {
		return !opErr.Temporary()
	}
	return false
}

// WSProxyOptions configures a WebSocket-to-net.Conn proxy.
type WSProxyOptions struct {
	// MessageType is the gorilla websocket message type used when writing
	// backend data to the WebSocket client. Defaults to BinaryMessage.
	MessageType int
	// ReadTimeout is applied to each websocket read. Zero means no timeout.
	ReadTimeout time.Duration
	// WriteTimeout is applied to each websocket write. Zero means no timeout.
	WriteTimeout time.Duration
	// BackendReadTimeout is applied to each backend read. Zero means no timeout.
	BackendReadTimeout time.Duration
	// BackendWriteTimeout is applied to each backend write. Zero means no timeout.
	BackendWriteTimeout time.Duration
	// ReadBufSize is the buffer size for reading from the backend. Defaults to 8 KiB.
	ReadBufSize int
}

func (o *WSProxyOptions) messageType() int {
	if o == nil || o.MessageType == 0 {
		return websocket.BinaryMessage
	}
	return o.MessageType
}

func (o *WSProxyOptions) readBufSize() int {
	if o == nil || o.ReadBufSize == 0 {
		return 8 * 1024
	}
	return o.ReadBufSize
}

// WebSocketProxy pumps messages between a gorilla websocket.Conn and a net.Conn.
type WebSocketProxy struct {
	wg      sync.WaitGroup
	close   sync.Once
	closeCh chan struct{}
}

// NewWebSocketProxy returns a ready-to-use WebSocketProxy.
func NewWebSocketProxy() *WebSocketProxy {
	return &WebSocketProxy{closeCh: make(chan struct{})}
}

// Start pumps messages in both directions and returns immediately.
func (p *WebSocketProxy) Start(wsConn *websocket.Conn, backendConn net.Conn, opts *WSProxyOptions) {
	p.wg.Add(2)
	go p.wsToNet(wsConn, backendConn, opts)
	go p.netToWs(wsConn, backendConn, opts)
}

// Wait blocks until both pump directions have finished.
func (p *WebSocketProxy) Wait() {
	p.wg.Wait()
}

// Close stops both directions and closes the underlying connections once.
func (p *WebSocketProxy) Close() {
	p.close.Do(func() {
		close(p.closeCh)
	})
}

func (p *WebSocketProxy) stop(wsConn *websocket.Conn, backendConn net.Conn) {
	p.Close()
	_ = wsConn.Close()
	_ = backendConn.Close()
}

func (p *WebSocketProxy) wsToNet(wsConn *websocket.Conn, backendConn net.Conn, opts *WSProxyOptions) {
	defer p.wg.Done()
	for {
		select {
		case <-p.closeCh:
			return
		default:
		}

		if opts != nil && opts.ReadTimeout > 0 {
			_ = wsConn.SetReadDeadline(time.Now().Add(opts.ReadTimeout))
		}
		msgType, data, err := wsConn.ReadMessage()
		if err != nil {
			if !isWSClosedError(err) {
				zap.L().Debug("gateway: websocket read error", zap.Error(err))
			}
			p.stop(wsConn, backendConn)
			return
		}

		// Only accept configured message type; treat others as EOF.
		if msgType != opts.messageType() {
			zap.L().Debug("gateway: unexpected websocket message type", zap.Int("type", msgType))
			p.stop(wsConn, backendConn)
			return
		}

		if opts != nil && opts.BackendWriteTimeout > 0 {
			_ = backendConn.SetWriteDeadline(time.Now().Add(opts.BackendWriteTimeout))
		}
		if _, err := backendConn.Write(data); err != nil {
			if !isClosedError(err) {
				zap.L().Debug("gateway: backend write error", zap.Error(err))
			}
			p.stop(wsConn, backendConn)
			return
		}
	}
}

func (p *WebSocketProxy) netToWs(wsConn *websocket.Conn, backendConn net.Conn, opts *WSProxyOptions) {
	defer p.wg.Done()
	buf := make([]byte, opts.readBufSize())
	for {
		select {
		case <-p.closeCh:
			return
		default:
		}

		if opts != nil && opts.BackendReadTimeout > 0 {
			_ = backendConn.SetReadDeadline(time.Now().Add(opts.BackendReadTimeout))
		}
		n, err := backendConn.Read(buf)
		if err != nil {
			if !isClosedError(err) {
				zap.L().Debug("gateway: backend read error", zap.Error(err))
			}
			p.stop(wsConn, backendConn)
			return
		}
		if n == 0 {
			continue
		}

		if opts != nil && opts.WriteTimeout > 0 {
			_ = wsConn.SetWriteDeadline(time.Now().Add(opts.WriteTimeout))
		}
		if err := wsConn.WriteMessage(opts.messageType(), buf[:n]); err != nil {
			if !isWSClosedError(err) {
				zap.L().Debug("gateway: websocket write error", zap.Error(err))
			}
			p.stop(wsConn, backendConn)
			return
		}
	}
}

func isWSClosedError(err error) bool {
	if err == nil {
		return false
	}
	if websocket.IsUnexpectedCloseError(err) || websocket.IsCloseError(err) {
		return true
	}
	if opErr, ok := err.(*net.OpError); ok {
		return !opErr.Temporary()
	}
	return false
}
