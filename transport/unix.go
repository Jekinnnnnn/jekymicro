package transport

import "net"

// NewUnixTransport returns a ProxyTransport that uses Unix Domain Sockets.
func NewUnixTransport() ProxyTransport {
	return &unixTransport{}
}

type unixTransport struct{}

func (t *unixTransport) Dial(addr string) (net.Conn, error) {
	return net.Dial("unix", addr)
}

func (t *unixTransport) Listen(addr string) (net.Listener, error) {
	return net.Listen("unix", addr)
}
