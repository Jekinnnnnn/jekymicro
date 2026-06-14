# jekymicro Application Design

## Core Abstraction

`Application` is the central interface that encapsulates the entire lifecycle of a microservice.

```go
type Application interface {
    Name() string
    Run() error
    Stop() error
    Client() client.Client
    Server() server.Server
}
```

## Bootstrap Flow

When `New(name, opts...)` is called, the framework executes the following flow automatically:

1. **Flag Parsing** — Parse `-env`, `-config`, `-withPprof`, `-name` flags.
2. **Process Lock** — Lock a `<service>@work` file to prevent duplicate instances.
3. **Config Loading** — Load `<service>@<env>.yaml` (or user-specified path).
4. **Logger Init** — Initialize `zap` global logger.
5. **Pprof** — Optional HTTP pprof server.
6. **Goroutine Pool** — Initialize `ants` pool.
7. **gRPC Server** — Create go-micro server with configured address.
8. **Registry & Selector** — Wire user-provided or default registry/selector.
9. **Handler Registration** — Register user handlers + optional common handler.
10. **Config Service Integration** — Auto-register with config center and apply initial data.
11. **Run** — Block on `micro.Service.Run()`.

## Option Pattern

The framework uses functional options for configuration:

```go
app, err := jekymicro.New("my-service",
    jekymicro.WithVersion("1.0.0"),
    jekymicro.WithRegistry(myRegistry),
    jekymicro.WithHandler(pb.RegisterMyServiceHandler, handler),
    jekymicro.WithBeforeStart(func() error { /* init */ return nil }),
)
```

## Service Morphologies

| Morphology | Usage |
|-----------|-------|
| **Standard** | `jekymicro.New(name, WithHandler(...))` — pure gRPC service |
| **Gateway** | `WithHTTPHandler(gin)` + `WithProxyTransport(kcp/tcp/uds)` |
| **User** | `WithCustomListener(kcpLn)` + `WithPacketHandler(handler)` |
| **DB** | `WithQueryRouter(router)` — unified data access layer |
| **Config** | `WithDataLoader(loader)` — configuration center |

## Design Principles

1. **Registry-agnostic** — Nacos is an optional plugin, not a hard dependency.
2. **Transport-agnostic** — KCP is optional; TCP, Unix Domain Socket, or WebSocket can be used.
3. **Config-extendable** — `CommonConfig` is the minimal set; users can inject custom config structs.
4. **Lifecycle-transparent** — Common tasks (config register, data apply, pool release) are automated.
