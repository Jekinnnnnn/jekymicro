# jekymicro

A microservice framework built on go-micro v3, extracted from a production-grade game backend.

jekymicro provides a unified application bootstrap, transport-layer session management,
a modular handler registry, and runtime Go-plugin extension points for both user-session
and database query handlers.

## Features

- **Application bootstrap** — one `jekymicro.New` call wires gRPC server, service registry,
  selector, lifecycle hooks, HTTP gateway, and custom TCP listeners.
- **User session service** — `user.Service` manages per-connection lifecycles, supports
  connection takeover, relogin, sleep pools, and sharded agent storage.
- **Handler registry** — register Client-Server (CS), Server-Server (SS), Forward, and
  Cyclic handlers by ID. Modules can hook into the registry and lifecycle.
- **Gateway proxy** — raw TCP/WebSocket full-duplex proxy from clients to user services
  with registry-based backend selection.
- **DB query service** — `db.QueryRouter` exposes synchronous/asynchronous query handlers
  over gRPC, with a built-in file-store implementation.
- **Runtime plugins** — load compiled Go plugins (`.so`) to replace CS/SS/Forward/Cyclic
  handlers and DB query handlers at runtime.
- **Hot-reload data** — `data.IData` interfaces for static data with lifecycle hooks.

## Requirements

- Go 1.25.8

## Quick Start

```go
package main

import (
	"log"

	"github.com/jekymicro/jekymicro"
)

func main() {
	app, err := jekymicro.New("my-service",
		jekymicro.WithVersion("1.0.0"),
		jekymicro.WithGRPCAddr(":8080"),
	)
	if err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## Core Concepts

### Application

`jekymicro.Application` is the framework entry point. It is created with `jekymicro.New`
and configured through `jekymicro.Option` helpers. The application automatically:

- Builds a go-micro service with registry and selector.
- Starts a gRPC server.
- Starts an optional HTTP server (gateway mode).
- Starts an optional custom TCP listener (user mode).
- Runs `BeforeStart` and `AfterStart` lifecycle hooks.

### User Service

`user.Service` implements `transport.PacketHandler` and `transport.TakeoverHandler`.
It owns the per-connection `SessionLifecycle` and provides:

- `OnConnect` — creates a pre-session and registers the `conn -> session` mapping.
- `RegisterAgent` — promotes a pre-session to a real agent bound to `userID`/`uid`.
- `RegisterOnConnect` — convenience wrapper that runs both steps.
- `OnPacket` / `TakeoverConn` / `OnDisconnect` — transport-layer callbacks.

```go
svc := user.New()
svc.RegisterModule(&myModule{})

ln, _ := net.Listen("tcp", ":9091")
app, _ := jekymicro.New("my-user",
    jekymicro.WithCustomListener(ln),
    jekymicro.WithPacketHandler(svc),
)
app.Run()
```

### Modules

A `user.Module` implements:

```go
type Module interface {
    Name() string
    Register(svc *Service)
}
```

Inside `Register`, modules can hook into:

- `svc.Registry().RegisterCS(id, handler)`
- `svc.Registry().RegisterSS(id, handler)`
- `svc.Registry().RegisterForward(id, handler)`
- `svc.Registry().RegisterCyclic(id, handler)`
- `svc.Lifecycle().RegisterBeforeStartRealAgent(fn)`
- `svc.Lifecycle().RegisterBeforeStopRealAgent(fn)`

### Plugins

Runtime Go plugins export an entry point and receive a minimal `pluginapi.Registrar`:

**User plugin:**

```go
package main

import (
    "github.com/jekymicro/jekymicro/protocol"
    "github.com/jekymicro/jekymicro/user/pluginapi"
)

func PluginRegister(reg pluginapi.Registrar) {
    reg.ReplaceCS(1001, func(agent pluginapi.Agent, base *protocol.Base) error {
        return nil
    })
}

func main() {}
```

Load from the host:

```go
import "github.com/jekymicro/jekymicro/user/plugin"

plugin.Load("/path/to/plugin.so", svc.Registry())
```

**DB plugin:**

```go
package main

import "github.com/jekymicro/jekymicro/db/pluginapi"

func DBPluginRegister(reg pluginapi.Registrar) {
    reg.ReplaceQuery(1, func(queryType uint32, args []byte) ([]byte, error) {
        return args, nil
    })
}

func main() {}
```

### DB Service

`db.QueryRouter` routes block and async queries by `uint32` type:

```go
router := db.NewDefaultRouter()
router.Register(1, func(args []byte) ([]byte, error) {
    return args, nil
})

app, _ := jekymicro.New("my-db",
    jekymicro.WithDBService(router),
)
```

`db.NewFileStoreRouter("./data")` creates a pre-wired router with load/save/delete
handlers backed by a local file store.

### Gateway

`gateway.Gateway` proxies raw client connections to user services. It supports HTTP
control plane, TCP full-duplex proxy, and WebSocket upgrades.

```go
appOpts, _, _ := gateway.WithGateway(&gateway.GatewayOptions{
    HTTPAddr:        ":8081",
    ProxyListenAddr: ":8082",
    UserServiceName: "my-user",
})

app, _ := jekymicro.New("my-gateway", appOpts...)
app.Run()
```

## Directory Layout

```
jekymicro/
├── app/              # Application core & Option pattern
├── cmd/jekymicro/    # CLI tools
├── codec/            # Protocol codec helpers
├── config/           # CommonConfig & YAML loading
├── data/             # DataManager & IData interface
├── db/               # DB query router, service, store, and plugin API
├── docs/             # Documentation
├── examples/         # Usage examples
│   ├── gw_user_db/   # Gateway-User-DB end-to-end example
│   └── plugins/      # Runtime plugin source examples
├── gateway/          # Gateway proxy and HTTP/WebSocket handlers
├── netwriter/        # Buffered connection writer
├── pool/             # Global goroutine pool
├── protocol/         # Base protocol envelope
├── registry/         # Registry abstraction
├── transport/        # Transport interfaces and TCP listener helpers
├── transport/grpc/   # gRPC common handlers
├── user/             # User service, session, manager, registry, plugins
├── workerqueue/      # Worker queue utilities
└── submodule/        # Vendored go-micro and nacos-sdk forks
```

## Examples

See `examples/gw_user_db/` for a complete three-service setup:

- `db/` — FileStore-backed DB service on gRPC `:9093`.
- `user/` — `user.Service` with a `demoModule` registering CS/SS/Forward/Cyclic handlers,
  listening on TCP `:9091` and gRPC `:9092`.
- `gateway/` — Gateway with HTTP `:8081` and TCP proxy `:8082`, discovering the User
  service through the go-micro registry.

Run in order:

```bash
go run ./examples/gw_user_db/db
go run ./examples/gw_user_db/user
go run ./examples/gw_user_db/gateway
```

See `examples/plugins/` for runtime plugin source examples.

## Testing

```bash
cd /home/jekin/yeahka/jekymicro
go test ./...
go build ./...
```

## Build

```bash
go build ./...
```

To build a runtime plugin:

```bash
go build -buildmode=plugin -o plugin.so ./examples/plugins/user/cs
```

## Notes

- Runtime Go plugins must be built with the same Go version and dependency versions
  as the host binary.
- See [TODO.md](TODO.md) for the full task list and priorities.
