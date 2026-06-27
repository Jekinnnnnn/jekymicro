package transport

import "net"

// NewTCPTransport returns a ProxyTransport that uses plain TCP.
func NewTCPTransport() ProxyTransport {
	return &tcpTransport{}
}

type tcpTransport struct{}

func (t *tcpTransport) Dial(addr string) (net.Conn, error) {
	return net.Dial("tcp", addr)
}

func (t *tcpTransport) Listen(addr string) (net.Listener, error) {
	return net.Listen("tcp", addr)
}
