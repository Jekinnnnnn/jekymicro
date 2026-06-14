package transport

import (
	"errors"
	"net"

	"go.uber.org/zap"
)

// TakeoverHandler is a PacketHandler that wants full control of a connection.
// When a handler implements this interface and TakeoverConn returns true,
// transport will not run its own read loop; the handler is responsible for
// reading from and closing the connection. transport still guarantees that
// OnDisconnect is called after TakeoverConn returns.
type TakeoverHandler interface {
	PacketHandler
	// TakeoverConn is invoked after OnConnect succeeds. If it returns true,
	// transport skips the default read loop and waits for TakeoverConn to return,
	// then calls OnDisconnect. Implementations typically block until the
	// connection lifecycle ends.
	TakeoverConn(conn net.Conn) bool
}

// ServeListener accepts connections from ln and dispatches them to handler.
// It blocks until ln is closed. Each connection runs in its own goroutine.
func ServeListener(ln net.Listener, handler PacketHandler) error {
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			if opErr, ok := err.(*net.OpError); ok && !opErr.Temporary() {
				return err
			}
			continue
		}
		go handleConn(conn, handler)
	}
}

func handleConn(conn net.Conn, handler PacketHandler) {
	defer conn.Close()
	if err := handler.OnConnect(conn); err != nil {
		zap.L().Error("packet handler OnConnect failed", zap.Error(err))
		return
	}
	defer func() {
		if err := handler.OnDisconnect(conn); err != nil {
			zap.L().Error("packet handler OnDisconnect failed", zap.Error(err))
		}
	}()

	if th, ok := handler.(TakeoverHandler); ok && th.TakeoverConn(conn) {
		// Handler has taken full responsibility for the connection.
		return
	}

	buf := make([]byte, 65536)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			return
		}
		if err := handler.OnPacket(conn, buf[:n]); err != nil {
			zap.L().Error("packet handler OnPacket failed", zap.Error(err))
			return
		}
	}
}
