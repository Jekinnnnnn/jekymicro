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

// Gateway routes client connections to User services.
// It supports three modes:
//  1. TCP proxy mode (full-duplex) via ServeListener.
//  2. HTTP handler mode (request/response) via HTTPHandler.
//  3. WebSocket mode via the optional WebSocket handler and ConnectionProcessor.
type Gateway struct {
	userSvcName    string
	selector       selector.Selector
	proxyTransport transport.ProxyTransport

	// WebSocket / RTT-aware routing
	rttSelector *RTTSelector
	rateLimiter *RateLimiter
	wsProxyOpts *WSProxyOptions
	wsProcessor *ConnectionProcessor
}

// Options configures the Gateway.
type Options struct {
	UserServiceName string
	Selector        selector.Selector
	ProxyTransport  transport.ProxyTransport

	// RTTSelector enables registry-based RTT-aware backend selection.
	// When set, it takes precedence over Selector for WebSocket connections.
	RTTSelector *RTTSelector
	// RateLimiter provides per-backend RTT tracking and the login wait queue.
	RateLimiter *RateLimiter
	// WSProxyOpts configures the WebSocket-to-backend proxy.
	WSProxyOpts *WSProxyOptions
}

// NewGateway creates a Gateway.
func NewGateway(opts *Options) *Gateway {
	pt := opts.ProxyTransport
	if pt == nil {
		pt = &defaultProxyTransport{}
	}
	return &Gateway{
		userSvcName:    opts.UserServiceName,
		selector:       opts.Selector,
		proxyTransport: pt,
		rttSelector:    opts.RTTSelector,
		rateLimiter:    opts.RateLimiter,
		wsProxyOpts:    opts.WSProxyOpts,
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

	userConn, err := g.proxyTransport.Dial(addr)
	if err != nil {
		zap.L().Error("gateway: dial user failed", zap.String("addr", addr), zap.Error(err))
		return
	}
	defer userConn.Close()

	proxy := &Proxy{}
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

	userConn, err := g.proxyTransport.Dial(addr)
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

	userConn, err := g.proxyTransport.Dial(addr)
	if err != nil {
		zap.L().Error("gateway: dial user failed for websocket", zap.String("addr", addr), zap.Error(err))
		return
	}
	defer userConn.Close()

	proxy := NewWebSocketProxy()
	proxy.Start(cc.Conn, userConn, g.wsProxyOpts)
	proxy.Wait()
}

// ---------------------------------------------------------------------------
// defaultProxyTransport falls back to plain TCP.
// ---------------------------------------------------------------------------

type defaultProxyTransport struct{}

func (d *defaultProxyTransport) Dial(addr string) (net.Conn, error) {
	return net.Dial("tcp", addr)
}

func (d *defaultProxyTransport) Listen(addr string) (net.Listener, error) {
	return net.Listen("tcp", addr)
}

// ---------------------------------------------------------------------------
// Gateway service bootstrap helper
// ---------------------------------------------------------------------------

// GatewayOptions configures a Gateway service for use with jekymicro.New.
type GatewayOptions struct {
	// HTTPAddr is the HTTP listen address (e.g. ":8081"). Empty disables HTTP.
	HTTPAddr string
	// ProxyListenAddr is the TCP proxy listen address (e.g. ":8082").
	// Empty disables the full-duplex TCP proxy.
	ProxyListenAddr string
	// UserServiceName is the target user service name (or direct "host:port").
	UserServiceName string
	Selector        selector.Selector
	ProxyTransport  transport.ProxyTransport

	// WebSocket options
	EnableWebSocket bool
	// WSPath is the HTTP path used for WebSocket upgrades. Defaults to "/connect".
	WSPath string
	// UpgraderOpts configures the websocket.Upgrader. Nil uses defaults.
	UpgraderOpts *UpgraderOptions
	// ProcessorBuf is the capacity of the ConnectionProcessor channel.
	// Zero defaults to 1024.
	ProcessorBuf int
	// RateLimiter enables RTT tracking and the login wait queue.
	RateLimiter *RateLimiter
	// RTTSelector enables registry-based RTT-aware backend selection.
	RTTSelector *RTTSelector
	// WSProxyOpts configures the WebSocket-to-backend proxy. Nil uses defaults.
	WSProxyOpts *WSProxyOptions
}

// WithGateway returns jekymicro options that wire up a Gateway service.
// It configures both HTTP handler and optional TCP proxy listener with
// proper lifecycle hooks, so Gateway is a first-class core component just
// like the User service.
func WithGateway(opts *GatewayOptions) ([]app.Option, *Gateway, error) {
	gw := NewGateway(&Options{
		UserServiceName: opts.UserServiceName,
		Selector:        opts.Selector,
		ProxyTransport:  opts.ProxyTransport,
		RTTSelector:     opts.RTTSelector,
		RateLimiter:     opts.RateLimiter,
		WSProxyOpts:     opts.WSProxyOpts,
	})

	var options []app.Option

	// HTTP mode
	if opts.HTTPAddr != "" {
		options = append(options, app.WithHTTPAddr(opts.HTTPAddr))

		if opts.EnableWebSocket {
			wsPath := opts.WSPath
			if wsPath == "" {
				wsPath = "/connect"
			}
			proc := StartConnectionProcessor(&ProcessorOptions{ConnBuf: opts.ProcessorBuf})
			proc.Handler = gw.handleWSClient
			gw.wsProcessor = proc

			mux := gw.baseHTTPHandler()
			mux.Handle(wsPath, proc.NewWebSocketHandler(opts.UpgraderOpts))
			options = append(options, app.WithHTTPHandler(mux))
			options = append(options, app.WithBeforeStop(func() error {
				proc.Stop()
				return nil
			}))
		} else {
			options = append(options, app.WithHTTPHandler(gw.HTTPHandler()))
		}
	}

	// TCP proxy mode (full-duplex)
	if opts.ProxyListenAddr != "" {
		ln, err := net.Listen("tcp", opts.ProxyListenAddr)
		if err != nil {
			return nil, nil, fmt.Errorf("gateway: proxy listen %s failed: %w", opts.ProxyListenAddr, err)
		}
		options = append(options, app.WithAfterStart(func() error {
			go func() {
				zap.L().Info("gateway tcp proxy started", zap.String("addr", opts.ProxyListenAddr))
				if err := gw.ServeListener(ln); err != nil {
					zap.L().Error("gateway tcp proxy exited", zap.Error(err))
				}
			}()
			return nil
		}))
		options = append(options, app.WithBeforeStop(func() error {
			return ln.Close()
		}))
	}

	return options, gw, nil
}
