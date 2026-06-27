package gateway

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/asim/go-micro/v3/selector"
	"github.com/jekymicro/jekymicro/app"
	"github.com/jekymicro/jekymicro/transport"
	"go.uber.org/zap"
)

// Proxy unifies the client-facing entry point and the backend transport for a
// Gateway protocol. Implementations are provided for TCP, WebSocket and Unix
// Domain Socket.
type Proxy interface {
	// Setup prepares the proxy and returns the frontend artifact.
	//   - listener-based proxies (TCP, Unix) return a non-nil net.Listener and
	//     a nil http.Handler.
	//   - HTTP-based proxies (WebSocket) return a non-nil http.Handler and a
	//     nil net.Listener.
	// Only one of the two return values is non-nil.
	Setup(gw *Gateway) (http.Handler, net.Listener, error)

	// Transport returns the backend ProxyTransport used to dial User services.
	Transport() transport.ProxyTransport

	// Close releases resources acquired in Setup.
	Close() error
}

// Gateway routes client connections to User services.
// It supports three modes:
//  1. TCP proxy mode (full-duplex) via ServeListener.
//  2. HTTP handler mode (request/response) via HTTPHandler.
//  3. WebSocket mode via the optional WebSocket handler and ConnectionProcessor.
type Gateway struct {
	userSvcName string
	selector    selector.Selector
	proxy       Proxy

	// WebSocket / RTT-aware routing
	rttSelector *RTTSelector
	rateLimiter *RateLimiter
	wsProxyOpts *WSProxyOptions
}

// Options configures the Gateway.
type Options struct {
	UserServiceName string
	Selector        selector.Selector
	Proxy           Proxy

	// RTTSelector enables registry-based RTT-aware backend selection.
	// When set, it takes precedence over Selector for WebSocket connections.
	RTTSelector *RTTSelector
	// RateLimiter provides per-backend RTT tracking and the login wait queue.
	RateLimiter *RateLimiter
}

// NewGateway creates a Gateway.
func NewGateway(opts *Options) *Gateway {
	proxy := opts.Proxy
	if proxy == nil {
		// Default to a TCP-only backend transport with no listener.
		proxy, _ = NewTCPProxy("")
	}
	return &Gateway{
		userSvcName: opts.UserServiceName,
		selector:    opts.Selector,
		proxy:       proxy,
		rttSelector: opts.RTTSelector,
		rateLimiter: opts.RateLimiter,
	}
}

// ServeListener accepts connections from ln and proxies them to User services.
// It blocks until ln is closed. Each connection runs in its own goroutine.
func (g *Gateway) ServeListener(ln net.Listener) error {
	for {
		clientConn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			if opErr, ok := err.(*net.OpError); ok && opErr.Temporary() {
				continue
			}
			return err
		}
		go g.handleConn(clientConn)
	}
}

func (g *Gateway) handleConn(clientConn net.Conn) {
	defer clientConn.Close()

	addr, err := g.pickUserAddr()
	if err != nil {
		zap.L().Error("gateway: no user address available", zap.Error(err))
		return
	}

	userConn, err := g.proxy.Transport().Dial(addr)
	if err != nil {
		zap.L().Error("gateway: dial user failed", zap.String("addr", addr), zap.Error(err))
		return
	}
	defer userConn.Close()

	proxy := &ConnBridge{}
	proxy.Start(clientConn, userConn)
	proxy.Wait()
}

// HTTPHandler returns an http.Handler for HTTP/health-check endpoints.
// For test-phase HTTP-to-User proxy, use the /proxy path.
func (g *Gateway) HTTPHandler() http.Handler {
	return g.baseHTTPHandler()
}

// baseHTTPHandler builds the common HTTP mux shared by HTTPHandler and
// HTTPHandlerWithWebSocket.
func (g *Gateway) baseHTTPHandler() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("gateway-ok\n"))
	})
	mux.HandleFunc("/proxy", func(w http.ResponseWriter, r *http.Request) {
		g.handleHTTPProxy(w, r)
	})
	return mux
}

// HTTPHandlerWithWebSocket returns an HTTP handler that also registers the
// WebSocket upgrade handler on wsPath.
//
// Note: the returned handler uses the standalone NewWebSocketHandler, which
// does not know when a ConnectionProcessor has stopped. If you are feeding
// connections into a ConnectionProcessor, use proc.NewWebSocketHandler instead
// and compose the mux via baseHTTPHandler(), or use WithGateway which handles
// this correctly.
func (g *Gateway) HTTPHandlerWithWebSocket(wsPath string, connCh chan<- ClientConnection, upgrader *UpgraderOptions) http.Handler {
	mux := g.baseHTTPHandler()
	mux.Handle(wsPath, NewWebSocketHandler(upgrader, connCh))
	return mux
}

func (g *Gateway) handleHTTPProxy(w http.ResponseWriter, r *http.Request) {
	addr, err := g.pickUserAddr()
	if err != nil {
		http.Error(w, fmt.Sprintf("no user available: %v", err), http.StatusBadGateway)
		return
	}

	userConn, err := g.proxy.Transport().Dial(addr)
	if err != nil {
		http.Error(w, fmt.Sprintf("dial user failed: %v", err), http.StatusBadGateway)
		return
	}
	defer userConn.Close()

	// Forward the request body to the backend.
	if _, err := io.Copy(userConn, r.Body); err != nil {
		zap.L().Debug("gateway: http proxy forward failed", zap.String("addr", addr), zap.Error(err))
		http.Error(w, fmt.Sprintf("forward failed: %v", err), http.StatusBadGateway)
		return
	}

	// Signal EOF to the backend so it can begin generating a response.
	if cw, ok := userConn.(interface{ CloseWrite() error }); ok {
		if err := cw.CloseWrite(); err != nil {
			zap.L().Debug("gateway: http proxy CloseWrite failed", zap.String("addr", addr), zap.Error(err))
			return
		}
	}

	// Stream the response back to the client. Set a read deadline so a
	// misbehaving backend cannot hold the handler open forever.
	if err := userConn.SetReadDeadline(time.Now().Add(30 * time.Second)); err != nil {
		zap.L().Debug("gateway: http proxy SetReadDeadline failed", zap.String("addr", addr), zap.Error(err))
	}
	if _, err := io.Copy(w, userConn); err != nil {
		zap.L().Debug("gateway: http proxy copy response failed", zap.String("addr", addr), zap.Error(err))
	}
}

// pickUserAddr selects a User service address.
// If a selector is configured it uses service discovery; otherwise falls back
// to a direct address derived from UserServiceName (assumed to be "host:port").
func (g *Gateway) pickUserAddr() (string, error) {
	if g.selector == nil {
		if g.userSvcName == "" {
			return "", fmt.Errorf("gateway: no selector and no user service name configured")
		}
		return g.userSvcName, nil
	}

	next, err := g.selector.Select(g.userSvcName)
	if err != nil {
		return "", err
	}
	node, err := next()
	if err != nil {
		return "", err
	}
	return node.Address, nil
}

// selectUserAddr chooses a backend address. When an RTT selector is configured
// it is used (passing version for optional filtering); otherwise the standard
// selector or direct address fallback is used.
func (g *Gateway) selectUserAddr(version string) (string, error) {
	if g.rttSelector != nil {
		return g.rttSelector.Select(g.userSvcName, version)
	}
	return g.pickUserAddr()
}

// handleWSClient proxies a single WebSocket client to a User backend.
func (g *Gateway) handleWSClient(cc ClientConnection) {
	defer cc.Conn.Close()

	addr, err := g.selectUserAddr(cc.Version)
	if err != nil {
		zap.L().Error("gateway: no user address available for websocket", zap.Error(err))
		return
	}

	userConn, err := g.proxy.Transport().Dial(addr)
	if err != nil {
		zap.L().Error("gateway: dial user failed for websocket", zap.String("addr", addr), zap.Error(err))
		return
	}
	defer userConn.Close()

	proxy := NewWebSocketBridge()
	proxy.Start(cc.Conn, userConn, g.wsProxyOpts)
	proxy.Wait()
}

// ---------------------------------------------------------------------------
// Gateway service bootstrap helper
// ---------------------------------------------------------------------------

// GatewayOptions configures a Gateway service for use with jekymicro.New.
type GatewayOptions struct {
	// HTTPAddr is the HTTP listen address (e.g. ":8081"). Empty disables HTTP.
	HTTPAddr string
	// UserServiceName is the target user service name (or direct "host:port").
	UserServiceName string
	Selector        selector.Selector
	// Proxy is the unified client-facing and backend transport configuration.
	Proxy Proxy

	// RateLimiter enables RTT tracking and the login wait queue.
	RateLimiter *RateLimiter
	// RTTSelector enables registry-based RTT-aware backend selection.
	RTTSelector *RTTSelector
}

// WithGateway returns jekymicro options that wire up a Gateway service.
// It configures both HTTP handler and optional proxy listener with proper
// lifecycle hooks, so Gateway is a first-class core component just like the
// User service.
func WithGateway(opts *GatewayOptions) ([]app.Option, *Gateway, error) {
	gw := NewGateway(&Options{
		UserServiceName: opts.UserServiceName,
		Selector:        opts.Selector,
		Proxy:           opts.Proxy,
		RTTSelector:     opts.RTTSelector,
		RateLimiter:     opts.RateLimiter,
	})

	var options []app.Option

	var proxyHandler http.Handler
	var proxyListener net.Listener
	if opts.Proxy != nil {
		handler, ln, err := opts.Proxy.Setup(gw)
		if err != nil {
			return nil, nil, fmt.Errorf("gateway: proxy setup failed: %w", err)
		}
		proxyHandler = handler
		proxyListener = ln
	}

	// HTTP mode
	if opts.HTTPAddr != "" || proxyHandler != nil {
		if opts.HTTPAddr != "" {
			options = append(options, app.WithHTTPAddr(opts.HTTPAddr))
		}
		if proxyHandler != nil {
			options = append(options, app.WithHTTPHandler(proxyHandler))
		} else {
			options = append(options, app.WithHTTPHandler(gw.HTTPHandler()))
		}
	}

	// Listener-based proxy mode (TCP, Unix, ...)
	if proxyListener != nil {
		options = append(options, app.WithAfterStart(func() error {
			go func() {
				zap.L().Info("gateway proxy started", zap.String("addr", proxyListener.Addr().String()))
				if err := gw.ServeListener(proxyListener); err != nil {
					zap.L().Error("gateway proxy exited", zap.Error(err))
				}
			}()
			return nil
		}))
	}

	if opts.Proxy != nil {
		options = append(options, app.WithBeforeStop(func() error {
			return opts.Proxy.Close()
		}))
	}

	return options, gw, nil
}
