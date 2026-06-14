package app

import (
	"context"
	"net"
	"net/http"

	"github.com/jekymicro/jekymicro/config"
	"github.com/jekymicro/jekymicro/data"
	"github.com/jekymicro/jekymicro/db"
	"github.com/jekymicro/jekymicro/transport"

	"github.com/asim/go-micro/v3/registry"
	"github.com/asim/go-micro/v3/selector"
	"github.com/asim/go-micro/v3/server"
)

// HandlerRegistration holds a gRPC handler registration pair.
type HandlerRegistration struct {
	RegisterFunc func(server interface{}, handler interface{}) error
	Handler      interface{}
	// ServerType is used for internal dispatch; defaults to grpc.
	ServerType string
}

// ConfigClient defines the interface for auto-integration with a config service.
type ConfigClient interface {
	Register(ctx context.Context, serviceName, address string, files []string) (map[string][]byte, error)
	Unregister(ctx context.Context, serviceName, address string) error
}

// Options holds all configurable options for an Application.
type Options struct {
	Name     string
	Version  string
	GRPCAddr string
	Metadata map[string]string

	Registry registry.Registry
	Selector selector.Selector

	Handlers []HandlerRegistration

	PoolSize             int
	EnableChannelMessage bool
	EnablePprof          bool
	PprofAddr            string

	DataHandlers []data.IData

	BeforeStart []func() error
	AfterStart  []func() error
	BeforeStop  []func() error

	Config       *config.CommonConfig
	ConfigFile   string
	ConfigClient ConfigClient

	// Gateway mode extensions.
	HTTPAddr       string
	HTTPHandler    http.Handler
	ProxyTransport transport.ProxyTransport

	// User mode extensions.
	CustomListener net.Listener
	PacketHandler  transport.PacketHandler

	// DB mode extensions.
	QueryRouter db.QueryRouter

	// Config mode extensions.
	DataLoader config.DataLoader
}

// Option configures an Application.
type Option func(*Options)

// WithVersion sets the service version.
func WithVersion(v string) Option {
	return func(o *Options) {
		o.Version = v
	}
}

// WithGRPCAddr sets the gRPC listen address.
func WithGRPCAddr(addr string) Option {
	return func(o *Options) {
		o.GRPCAddr = addr
	}
}

// WithMetadata sets service metadata (used by registry).
func WithMetadata(md map[string]string) Option {
	return func(o *Options) {
		for k, v := range md {
			o.Metadata[k] = v
		}
	}
}

// WithRegistry injects a custom service registry.
func WithRegistry(r registry.Registry) Option {
	return func(o *Options) {
		o.Registry = r
	}
}

// WithSelector injects a custom service selector.
func WithSelector(s selector.Selector) Option {
	return func(o *Options) {
		o.Selector = s
	}
}

// WithHandler registers a gRPC handler.
func WithHandler(registerFunc func(server interface{}, handler interface{}) error, handler interface{}) Option {
	return func(o *Options) {
		o.Handlers = append(o.Handlers, HandlerRegistration{
			RegisterFunc: registerFunc,
			Handler:      handler,
		})
	}
}

// WithPoolSize sets the goroutine pool capacity.
func WithPoolSize(n int) Option {
	return func(o *Options) {
		o.PoolSize = n
	}
}

// WithChannelMessage enables the internal channel message system.
func WithChannelMessage() Option {
	return func(o *Options) {
		o.EnableChannelMessage = true
	}
}

// WithPprof enables the pprof HTTP server on the given address.
func WithPprof(addr string) Option {
	return func(o *Options) {
		o.EnablePprof = true
		o.PprofAddr = addr
	}
}

// WithDataHandlers registers hot-reloadable data handlers.
func WithDataHandlers(handlers ...data.IData) Option {
	return func(o *Options) {
		o.DataHandlers = append(o.DataHandlers, handlers...)
	}
}

// WithBeforeStart adds a hook executed before the service starts.
func WithBeforeStart(fn func() error) Option {
	return func(o *Options) {
		o.BeforeStart = append(o.BeforeStart, fn)
	}
}

// WithAfterStart adds a hook executed after the service starts.
func WithAfterStart(fn func() error) Option {
	return func(o *Options) {
		o.AfterStart = append(o.AfterStart, fn)
	}
}

// WithBeforeStop adds a hook executed before the service stops.
func WithBeforeStop(fn func() error) Option {
	return func(o *Options) {
		o.BeforeStop = append(o.BeforeStop, fn)
	}
}

// WithConfigFile explicitly sets the config file path.
func WithConfigFile(path string) Option {
	return func(o *Options) {
		o.ConfigFile = path
	}
}

// WithConfigClient sets the config service client for auto-integration.
func WithConfigClient(cc ConfigClient) Option {
	return func(o *Options) {
		o.ConfigClient = cc
	}
}

// WithHTTPAddr sets the HTTP listen address for Gateway mode.
func WithHTTPAddr(addr string) Option {
	return func(o *Options) {
		o.HTTPAddr = addr
	}
}

// WithHTTPHandler attaches an HTTP handler (e.g., Gin) for Gateway mode.
func WithHTTPHandler(h http.Handler) Option {
	return func(o *Options) {
		o.HTTPHandler = h
	}
}

// WithProxyTransport sets the byte-proxy transport for Gateway mode.
func WithProxyTransport(t transport.ProxyTransport) Option {
	return func(o *Options) {
		o.ProxyTransport = t
	}
}

// WithCustomListener attaches a custom network listener for User mode.
func WithCustomListener(ln net.Listener) Option {
	return func(o *Options) {
		o.CustomListener = ln
	}
}

// WithPacketHandler registers the packet processor for User mode.
func WithPacketHandler(h transport.PacketHandler) Option {
	return func(o *Options) {
		o.PacketHandler = h
	}
}

// WithQueryRouter sets the query router for DB mode.
func WithQueryRouter(r db.QueryRouter) Option {
	return func(o *Options) {
		o.QueryRouter = r
	}
}

// WithDataLoader sets the data loader for Config mode.
func WithDataLoader(l config.DataLoader) Option {
	return func(o *Options) {
		o.DataLoader = l
	}
}

// WithDBService registers the DB gRPC service backed by a QueryRouter.
// This is a convenience option that wires both the QueryRouter and the
// corresponding gRPC handler into the application.
func WithDBService(router db.QueryRouter) Option {
	return func(o *Options) {
		o.QueryRouter = router
		o.Handlers = append(o.Handlers, HandlerRegistration{
			RegisterFunc: func(srv interface{}, hdlr interface{}) error {
				return srv.(server.Server).Handle(server.NewHandler(hdlr))
			},
			Handler: db.NewDBService(router),
		})
	}
}
