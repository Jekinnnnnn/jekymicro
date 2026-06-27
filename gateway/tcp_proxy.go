package gateway

import (
	"net"
	"net/http"

	"github.com/jekymicro/jekymicro/transport"
)

// TCPProxy is a Proxy implementation that accepts plain TCP client
// connections and dials User services over TCP.
type TCPProxy struct {
	addr      string
	ln        net.Listener
	transport transport.ProxyTransport
}

// NewTCPProxy creates a TCP proxy. If addr is empty, the proxy provides a
// backend transport but no listener.
func NewTCPProxy(addr string) (*TCPProxy, error) {
	p := &TCPProxy{
		addr:      addr,
		transport: transport.NewTCPTransport(),
	}
	if addr != "" {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return nil, err
		}
		p.ln = ln
	}
	return p, nil
}

// Setup returns the TCP listener as the frontend.
func (p *TCPProxy) Setup(_ *Gateway) (http.Handler, net.Listener, error) {
	return nil, p.ln, nil
}

// Transport returns the TCP backend transport.
func (p *TCPProxy) Transport() transport.ProxyTransport {
	return p.transport
}

// Close closes the listener, if any.
func (p *TCPProxy) Close() error {
	if p.ln != nil {
		return p.ln.Close()
	}
	return nil
}
