# Gateway-User-DB Example

This example demonstrates a complete three-service setup using jekymicro:

- **Gateway** (`gateway/`) — accepts client TCP connections on `:8082` and
  proxies them to the User service using go-micro service discovery.
- **User** (`user/`) — manages sessions via `user.Service`, registers a
  `demoModule` with CS/SS/Forward/Cyclic handlers, and calls the DB service
  through the transport layer.
- **DB** (`db/`) — exposes a file-store-backed `QueryRouter` as a gRPC service.

## Architecture

```
Client  --TCP-->  Gateway(:8082)  --TCP-->  User(:9091)
                                        |
                                        | gRPC
                                        v
                                    DB(:9093)
```

- Gateway uses `gateway.WithGateway` with a registry-backed selector to discover
  the User service by name (`gw-user-db-user`).
- User service uses `user.Service` as a `transport.TakeoverHandler`. The
  transport layer calls `OnConnect`, `TakeoverConn`, and `OnDisconnect`;
  `SessionLifecycle` owns the per-connection read loop.
- Inside a handler, `agent.CallDB` issues a gRPC query to the DB service via
  go-micro client discovery (`gw-user-db-db`).

## Session Lifecycle

1. `OnConnect` creates a pre-session, starts its lifecycle, and registers the
   `conn -> session` mapping.
2. `RegisterAgent` promotes the pre-session to a real agent bound to a
   `userID`/`uid`.
3. `RegisterOnConnect` is a convenience wrapper that performs both steps.

## Running

Start the services in order:

```bash
# Terminal 1: DB service
go run ./db

# Terminal 2: User service
go run ./user

# Terminal 3: Gateway service
go run ./gateway
```

Then connect a client to `localhost:8082` and send a protocol packet with
`MsgId = 1001` to trigger the demo CS handler.

## Module Example

The `demoModule` in `user/module.go` shows how to implement `user.Module` and
register one handler of each type:

- `RegisterCS` — client-to-server handler
- `RegisterSS` — server-to-server handler
- `RegisterForward` — forwarded message handler
- `RegisterCyclic` — per-session periodic callback

## Plugins

See `../plugins/` for runtime plugin source examples that can be built with
`-buildmode=plugin` and loaded via `user/plugin.Load` or `db/plugin.Load`.
