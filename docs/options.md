# jekymicro Options Reference

## Core Options

### `WithVersion(v string)`
Sets the service version reported to the registry. Defaults to `"1.0.0"`.

### `WithGRPCAddr(addr string)`
Sets the gRPC listen address (e.g., `":8080"`).

### `WithMetadata(md map[string]string)`
Sets service metadata visible to the registry (e.g., `type`, `Weight`).

### `WithRegistry(r registry.Registry)`
Injects a custom service registry. If omitted, the service runs without service discovery.

### `WithSelector(s selector.Selector)`
Injects a custom node selector. If omitted and a registry is provided, a default selector is created.

## Handler Options

### `WithHandler(registerFunc, handler)`
Registers a gRPC handler on the service server.

```go
jekymicro.WithHandler(pb.RegisterMyServiceHandler, &MyServiceHandler{})
```

## Lifecycle Options

### `WithBeforeStart(fn func() error)`
Hook executed before the go-micro server starts.

### `WithAfterStart(fn func() error)`
Hook executed after the server starts (and after config service registration).

### `WithBeforeStop(fn func() error)`
Hook executed before graceful shutdown.

## Infrastructure Options

### `WithPoolSize(n int)`
Capacity of the internal `ants` goroutine pool. Default: `10000`.

### `WithChannelMessage()`
Enables the internal channel message system (timing-wheel based).

### `WithPprof(addr string)`
Enables the pprof HTTP server on the given address.

### `WithDataHandlers(handlers ...IData)`
Registers hot-reloadable data handlers with the global `DataManager`.

### `WithConfigClient(cc ConfigClient)`
Sets the client for auto-integration with a config service.

### `WithConfigFile(path string)`
Explicitly sets the YAML config file path, bypassing auto-discovery.

## Gateway-Specific Options

### `WithHTTPAddr(addr string)`
Sets the HTTP listen address for Gateway mode (e.g., `":8081"`).

### `WithHTTPHandler(handler http.Handler)`
Attaches an HTTP server (e.g., Gin) alongside the gRPC server.

### `WithProxyTransport(t ProxyTransport)`
Sets the byte-proxy transport for gateway-to-user traffic.

## User-Specific Options

### `WithCustomListener(ln net.Listener)`
Attaches a custom network listener (KCP, TCP, UDS) for game traffic.

### `WithPacketHandler(h PacketHandler)`
Registers the packet processor for custom transport connections.

## DB-Specific Options

### `WithQueryRouter(r db.QueryRouter)`
Sets the query router for DB mode. The router maps query types to `BlockQuery` / `AsyncQuery` handlers.

### `WithDBService(router db.QueryRouter)`
Convenience option that registers the built-in DB gRPC service backed by the given `QueryRouter`.

## Config-Specific Options

### `WithDataLoader(l config.DataLoader)`
Sets the data loader for Config mode. Used by the config center to load and watch data sources (local fsnotify, Nacos, etcd, Apollo, etc.).
