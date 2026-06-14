# jekymicro Architecture

## Overview

jekymicro is a microservice framework built on top of go-micro v3. It abstracts the repetitive bootstrap code found in every service into a single `Application` interface, while keeping the underlying transport layer pluggable.

## Layered Architecture

```
┌─────────────────────────────────────────────┐
│  User Service Code (handlers, business logic) │
├─────────────────────────────────────────────┤
│  jekymicro Application (app/app.go)           │
│  - Lifecycle management                       │
│  - Config loading                             │
│  - Registry / Selector wiring                 │
│  - Handler registration                       │
│  - Config service auto-integration            │
├─────────────────────────────────────────────┤
│  go-micro v3 (transport & service framework)  │
├─────────────────────────────────────────────┤
│  Registry Plugins (Nacos / Consul / etcd ...) │
├─────────────────────────────────────────────┤
│  Custom Transports (gRPC / KCP / TCP / UDS)   │
└─────────────────────────────────────────────┘
```

## Key Design Decisions

### 1. Registry-Agnostic

The framework does not hard-code Nacos. Users inject a `registry.Registry` via `WithRegistry()`.

A Nacos plugin is provided as an optional sub-module under `registry/nacos/`.

### 2. Transport-Agnostic

The default path is standard gRPC. For game backends requiring custom protocols:

- **Gateway** mode: `WithHTTPHandler()` + `WithProxyTransport()`
- **User** mode: `WithCustomListener()` + `WithPacketHandler()`

The transport layer is decoupled from the business packet handler.

### 3. Config-Centric

Two kinds of configuration:

- **Static YAML** (`<service>@<env>.yaml`): loaded once at startup. Defines log, registry, gRPC address, etc.
- **Hot-reload Data** (JSON / etc.): managed by `DataManager` and `IData`. Changes are pushed from a Config service and applied with rollback support.

### 4. Service Morphologies

| Morphology | Key Options | Typical Usage |
|-----------|-------------|---------------|
| **Standard** | `WithHandler()` | Account, Mail, Rank — pure gRPC |
| **Gateway** | `WithHTTPHandler()`, `WithProxyTransport()`, `EnableWebSocket` | Edge gateway, WebSocket proxy, RTT-aware selector |
| **User** | `WithCustomListener()`, `WithPacketHandler()` | Game logic server with custom protocol |
| **DB** | `WithQueryRouter()` | Unified data access layer |
| **Config** | `WithDataLoader()` | Configuration center |

## Bootstrap Flow

```
Parse Flags -> Process Lock -> Load YAML -> Init Logger -> Init Pool
     -> Create gRPC Server -> Inject Registry/Selector -> Register Handlers
     -> BeforeStart -> Start Service -> AfterStart (Config Register + Data Apply)
     -> Block on Run()
     -> BeforeStop (Config Unregister + Release Pool) -> Exit
```

## Directory Layout

```
jekymicro/
├── app/              # Application core & Option pattern
├── config/           # CommonConfig & YAML loading
├── data/             # DataManager & IData interface
├── registry/         # Registry abstraction
│   └── nacos/        # Nacos plugin (sub-module)
├── transport/
│   └── grpc/         # CommonHandler placeholder
├── cmd/jekymicro/    # CLI tools (init-service)
├── examples/         # Usage examples
└── docs/             # Documentation
```
