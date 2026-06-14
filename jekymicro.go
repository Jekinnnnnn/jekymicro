// Package jekymicro is a microservice framework built on go-micro v3.
// It provides a high-level Application abstraction that automates service
// bootstrapping, registry integration, lifecycle management, and hot-reload
// data distribution.
package jekymicro

import (
	"github.com/jekymicro/jekymicro/app"
	"github.com/jekymicro/jekymicro/data"
)

// Application is the core framework abstraction.
type Application = app.Application

// New creates a new Application with the given service name and options.
func New(name string, opts ...app.Option) (Application, error) {
	return app.New(name, opts...)
}

// Option configures an Application.
type Option = app.Option

// Re-export all option constructors for ergonomic root-level usage.
var (
	WithVersion        = app.WithVersion
	WithGRPCAddr       = app.WithGRPCAddr
	WithMetadata       = app.WithMetadata
	WithRegistry       = app.WithRegistry
	WithSelector       = app.WithSelector
	WithHandler        = app.WithHandler
	WithPoolSize       = app.WithPoolSize
	WithChannelMessage = app.WithChannelMessage
	WithPprof          = app.WithPprof
	WithDataHandlers   = app.WithDataHandlers
	WithBeforeStart    = app.WithBeforeStart
	WithAfterStart     = app.WithAfterStart
	WithBeforeStop     = app.WithBeforeStop
	WithConfigFile     = app.WithConfigFile
	WithConfigClient   = app.WithConfigClient
	WithHTTPHandler    = app.WithHTTPHandler
	WithHTTPAddr       = app.WithHTTPAddr
	WithProxyTransport = app.WithProxyTransport
	WithCustomListener = app.WithCustomListener
	WithPacketHandler  = app.WithPacketHandler
	WithQueryRouter    = app.WithQueryRouter
	WithDataLoader     = app.WithDataLoader
	WithDBService      = app.WithDBService
)

// Re-export data types.
type IData = data.IData

var GetDataManager = data.GetDataManager
