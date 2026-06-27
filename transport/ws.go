package transport

import (
	"bytes"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// NewWebSocketTransport returns a ProxyTransport that dials backends over
// WebSocket. It is intended for Gateway-to-User backend use; Listen is not
// supported.
func NewWebSocketTransport(dialer *websocket.Dialer) ProxyTransport {
	if dialer == nil {
		dialer = websocket.DefaultDialer
	}
	return &wsTransport{dialer: dialer}
}

type wsTransport struct {
	dialer *websocket.Dialer
}

func (t *wsTransport) Dial(addr string) (net.Conn, error) {
	if !strings.HasPrefix(addr, "ws://") && !strings.HasPrefix(addr, "wss://") {
		addr = "ws://" + addr
	}
	conn, _, err := t.dialer.Dial(addr, nil)
	if err != nil {
		return nil, err
	}
	return newWSConn(conn), nil
}

func (t *wsTransport) Listen(addr string) (net.Listener, error) {
	return nil, errors.New("websocket transport does not support listening")
}

// wsConn wraps a *websocket.Conn as a net.Conn using binary messages.
type wsConn struct {
	conn   *websocket.Conn
	reader io.Reader

	closeOnce sync.Once
	closed    chan struct{}
}

func newWSConn(conn *websocket.Conn) *wsConn {
	return &wsConn{conn: conn, closed: make(chan struct{})}
}

func (c *wsConn) Read(b []byte) (int, error) {
	for {
		select {
		case <-c.closed:
			return 0, net.ErrClosed
		default:
		}

		if c.reader == nil {
			_, data, err := c.conn.ReadMessage()
			if err != nil {
				return 0, err
			}
			c.reader = bytes.NewReader(data)
		}

		n, err := c.reader.Read(b)
		if err == io.EOF {
			c.reader = nil
			if n > 0 {
				return n, nil
			}
			continue
		}
		return n, err
	}
}

func (c *wsConn) Write(b []byte) (int, error) {
	select {
	case <-c.closed:
		return 0, net.ErrClosed
	default:
	}

	if err := c.conn.WriteMessage(websocket.BinaryMessage, b); err != nil {
		return 0, err
	}
	return len(b), nil
}

func (c *wsConn) Close() error {
	var err error
	c.closeOnce.Do(func() {
		close(c.closed)
		// Best-effort graceful close message.
		_ = c.conn.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
			time.Now().Add(time.Second))
		err = c.conn.Close()
	})
	return err
}

func (c *wsConn) LocalAddr() net.Addr  { return c.conn.LocalAddr() }
func (c *wsConn) RemoteAddr() net.Addr { return c.conn.RemoteAddr() }

func (c *wsConn) SetDeadline(t time.Time) error {
	if err := c.SetReadDeadline(t); err != nil {
		return err
	}
	return c.SetWriteDeadline(t)
}

func (c *wsConn) SetReadDeadline(t time.Time) error  { return c.conn.SetReadDeadline(t) }
func (c *wsConn) SetWriteDeadline(t time.Time) error { return c.conn.SetWriteDeadline(t) }
