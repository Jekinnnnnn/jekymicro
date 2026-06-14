# Getting Started

## Prerequisites

- Go 1.25.8 (`go1.25.8` command available)
- A running service registry (e.g., Nacos) — optional for local dev

## Create a Standard Service

### 1. Initialize your module

```bash
mkdir my-service && cd my-service
go1.25.8 mod init example.com/my-service
```

### 2. Add jekymicro dependency

```bash
go1.25.8 get github.com/jekymicro/jekymicro
```

### 3. Write main.go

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
        jekymicro.WithBeforeStart(func() error {
            log.Println("initializing...")
            return nil
        }),
    )
    if err != nil {
        log.Fatal(err)
    }
    app.Run()
}
```

### 4. Create config file

```bash
mkdir -p config/dev
cat > config/dev/my-service@dev.yaml <<EOF
---
BinName: "my-service"
Version: "1.0.0"
GRPCListenAddr: ":8080"
PPROFAddr: ":6060"
Log:
  Level: "debug"
  FilePath: "./zaplog/"
Nacos:
  my-service:
    Addr: ["127.0.0.1:8848"]
    Group: "yaml"
    NamespaceId: "dev"
    DataId: "my-service.yaml"
Service: {}
EOF
```

### 5. Run

```bash
go1.25.8 run ./cmd -env=dev
```

## Using the CLI Scaffold

If you have the `jekymicro` CLI installed:

```bash
go1.25.8 install github.com/jekymicro/jekymicro/cmd/jekymicro@latest
jekymicro init-service -name=my-service
```

This generates the standard directory layout and template files.

## Adding gRPC Handlers

```go
app, err := jekymicro.New("my-service",
    jekymicro.WithHandler(pb.RegisterMyServiceHandler, &MyServiceHandler{}),
)
```

## Connecting to Nacos

```go
import (
    "github.com/jekymicro/jekymicro"
    nacosRegistry "github.com/jekymicro/jekymicro/registry/nacos"
)

reg, _ := nacosRegistry.NewRegistry(nacosRegistry.RegistryArgs{
    Addrs:     []string{"127.0.0.1:8848"},
    Namespace: "dev",
    Weight:    "10",
})

app, err := jekymicro.New("my-service",
    jekymicro.WithRegistry(reg),
    jekymicro.WithSelector(selector.NewSelector(
        selector.SetStrategy(nacosRegistry.NewVersionStrategy(callLimitConfig)),
    )),
)
```

## Registering Hot-Reload Data

```go
import "github.com/jekymicro/jekymicro/data"

type ItemData struct{ /* ... */ }

func (d *ItemData) Validate(raw []byte) ([]byte, error) { /* ... */ }
func (d *ItemData) GetValidByteData() []byte           { /* ... */ }
func (d *ItemData) Apply(raw []byte) error             { /* ... */ }
func (d *ItemData) Rollback()                          { /* ... */ }

func init() {
    data.GetDataManager().Add("item.json", &ItemData{})
}
```

The framework automatically applies data pushed from the Config service.
