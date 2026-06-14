# jekymicro

A microservice framework built on go-micro v3, extracted from a production-grade game backend.

## Design Goals

- **Minimal boilerplate**: Reduce service bootstrap code from ~120 lines to ~20 lines.
- **Registry-agnostic**: Nacos, Consul, etcd, or custom registries are all first-class citizens.
- **Transport-agnostic**: gRPC by default; KCP, TCP, Unix Domain Socket supported via options.
- **Config-centric**: Hot-reloadable static data with dependency ordering and rollback.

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
    app.Run()
}
```

## Directory Layout

```
jekymicro/
├── app/              # Application core & Option pattern
├── config/           # CommonConfig & YAML loading
├── data/             # DataManager & IData interface
├── registry/         # Registry abstraction
│   └── nacos/        # Nacos plugin (optional sub-module)
├── transport/grpc/   # CommonHandler placeholder
├── cmd/jekymicro/    # CLI tools
├── examples/         # Usage examples
└── docs/             # Documentation
```

## Requirements

- Go 1.25.8 (`go1.25.8`)

## Build

```bash
cd /home/jekin/yeahka/jekymicro
go1.25.8 mod tidy
go1.25.8 build ./...
```

## TODO

See [TODO.md](TODO.md) for the full task list and priorities.
