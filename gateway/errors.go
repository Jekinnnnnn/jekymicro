package gateway

import (
	"errors"
	"io"
	"net"

	"github.com/gorilla/websocket"
)

// isClosedError reports whether err indicates that a connection has been
// closed by the peer or by the local side. It is used to suppress noisy log
// lines when proxy loops terminate for ordinary shutdown reasons.
func isClosedError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	if errors.Is(err, net.ErrClosed) {
		return true
	}
	if websocket.IsUnexpectedCloseError(err) || websocket.IsCloseError(err) {
		return true
	}
	return false
}
