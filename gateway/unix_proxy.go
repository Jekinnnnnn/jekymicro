package gateway

import (
	"net"
	"net/http"

	"github.com/jekymicro/jekymicro/transport"
)

// UnixProxy is a Proxy implementation that accepts client connections over a
// Unix Domain Socket and dials User services over a Unix Domain Socket.
type UnixProxy struct {
	addr      string
	ln        net.Listener
	transport transport.ProxyTransport
}

// NewUnixProxy creates a Unix Domain Socket frontend proxy. The backend
// transport defaults to TCP so it can reach standard User services.
func NewUnixProxy(addr string) (*UnixProxy, error) {
	p := &UnixProxy{
		addr:      addr,
		transport: transport.NewTCPTransport(),
	}
	if addr != "" {
		ln, err := net.Listen("unix", addr)
		if err != nil {
			return nil, err
		}
		p.ln = ln
	}
	return p, nil
}

// Setup returns the Unix socket listener as the frontend.
func (p *UnixProxy) Setup(_ *Gateway) (http.Handler, net.Listener, error) {
	return nil, p.ln, nil
}

// Transport returns the Unix backend transport.
func (p *UnixProxy) Transport() transport.ProxyTransport {
	return p.transport
}

// Close closes the listener, if any.
func (p *UnixProxy) Close() error {
	if p.ln != nil {
		return p.ln.Close()
	}
	return nil
}
