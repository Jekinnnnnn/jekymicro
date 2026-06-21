# Plugin Examples

These directories contain example Go plugin sources that can be built with
`-buildmode=plugin` and loaded at runtime.

## User Plugins

Each user plugin exports `PluginRegister(reg pluginapi.Registrar)` and replaces
one handler type in the host registry.

```bash
go build -buildmode=plugin -o cs_plugin.so ./user/cs
go build -buildmode=plugin -o ss_plugin.so ./user/ss
go build -buildmode=plugin -o forward_plugin.so ./user/forward
go build -buildmode=plugin -o cyclic_plugin.so ./user/cyclic
```

Load from the host:

```go
import "github.com/jekymicro/jekymicro/user/plugin"

plugin.Load("/path/to/cs_plugin.so", svc.Registry())
```

## DB Plugins

Each DB plugin exports `DBPluginRegister(reg pluginapi.Registrar)` and replaces
a query handler in the host router.

```bash
go build -buildmode=plugin -o query_plugin.so ./db/query
```

Load from the host:

```go
import "github.com/jekymicro/jekymicro/db/plugin"

plugin.Load("/path/to/query_plugin.so", router)
```

## Note

Go plugins require the same Go version and dependency versions as the host
binary. The adapter-level tests in `user/plugin/` and `db/plugin/` verify the
plugin contract without building real `.so` files.
