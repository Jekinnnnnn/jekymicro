package transport

import "net"

// ProxyTransport abstracts the gateway-to-backend byte proxy layer.
// Implementations can be KCP, TCP, Unix Domain Socket, or WebSocket.
type ProxyTransport interface {
	Dial(addr string) (net.Conn, error)
	Listen(addr string) (net.Listener, error)
}

// PacketHandler processes raw packets from a custom transport layer.
type PacketHandler interface {
	OnPacket(conn net.Conn, data []byte) error
	OnConnect(conn net.Conn) error
	OnDisconnect(conn net.Conn) error
}
