package gateway

import (
	"net"
	"net/http"

	"github.com/jekymicro/jekymicro/transport"
)

// WebSocketProxyConfig configures a WebSocketProxy.
type WebSocketProxyConfig struct {
	// Path is the HTTP path used for WebSocket upgrades.
	// Defaults to "/connect".
	Path string
	// UpgraderOpts configures the websocket.Upgrader. Nil uses defaults.
	UpgraderOpts *UpgraderOptions
	// ProcessorBuf is the capacity of the ConnectionProcessor channel.
	// Zero defaults to 1024.
	ProcessorBuf int
	// WSProxyOpts configures the WebSocket-to-backend bridge. Nil uses defaults.
	WSProxyOpts *WSProxyOptions
	// Backend is the transport used to dial User services. Nil defaults to TCP.
	Backend transport.ProxyTransport
}

// WebSocketProxy is a Proxy implementation that upgrades HTTP clients to
// WebSocket and proxies them to User services.
type WebSocketProxy struct {
	cfg  WebSocketProxyConfig
	proc *ConnectionProcessor
}

// NewWebSocketProxy creates a WebSocket proxy frontend.
func NewWebSocketProxy(cfg *WebSocketProxyConfig) *WebSocketProxy {
	if cfg == nil {
		cfg = &WebSocketProxyConfig{}
	}
	return &WebSocketProxy{cfg: *cfg}
}

// Setup registers the WebSocket upgrade handler on the Gateway's base HTTP mux
// and returns the resulting handler.
func (p *WebSocketProxy) Setup(gw *Gateway) (http.Handler, net.Listener, error) {
	p.proc = StartConnectionProcessor(&ProcessorOptions{ConnBuf: p.cfg.ProcessorBuf})
	p.proc.Handler = gw.handleWSClient

	// Pass WebSocket-specific options down to the per-connection handler.
	gw.wsProxyOpts = p.cfg.WSProxyOpts

	mux := gw.baseHTTPHandler()
	path := p.cfg.Path
	if path == "" {
		path = "/connect"
	}
	mux.Handle(path, p.proc.NewWebSocketHandler(p.cfg.UpgraderOpts))
	return mux, nil, nil
}

// Transport returns the configured backend transport, defaulting to TCP.
func (p *WebSocketProxy) Transport() transport.ProxyTransport {
	if p.cfg.Backend != nil {
		return p.cfg.Backend
	}
	return transport.NewTCPTransport()
}

// Close stops the underlying ConnectionProcessor.
func (p *WebSocketProxy) Close() error {
	if p.proc != nil {
		p.proc.Stop()
	}
	return nil
}
