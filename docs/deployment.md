# 部署指南

## 目录结构约定

```
<service>/
├── cmd/
│   └── main.go              # 服务入口
├── config/
│   ├── dev/
│   │   └── <name>@dev.yaml  # 开发环境配置
│   ├── test/
│   │   └── <name>@test.yaml # 测试环境配置
│   └── prod/
│       └── <name>@prod.yaml # 生产环境配置
├── internal/
│   └── micro_handler/grpc/  # gRPC handler 实现
├── data/                    # 热重载数据 handler（可选）
└── const/
    └── const.go             # 服务常量
```

## YAML 配置说明

框架使用 `config.CommonConfig` 作为最小必需集，业务可自定义扩展段。

### 最小配置示例

```yaml
BinName: "my-service"
Version: "1.0.0"
GRPCListenAddr: ":9090"
PPROFAddr: ":6060"
Weight: "100"
GRPCServerType: "standard"

Log:
  Level: "info"
  FilePath: "./logs/"
  FileName: "my-service"

Nacos:
  default:
    Addr:
      - "127.0.0.1:8848"
    Group: "yaml"
    NamespaceId: "my-project-dev"
    DataId: "my-service.yaml"

Service:
  user:
    Version:
      - "1.0.0"
      - "1.1.0"
  db:
    Version:
      - "1.0.0"
```

### 配置字段说明

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `BinName` | string | 否 | 二进制名称，用于日志文件名 |
| `Version` | string | 否 | 服务版本，覆盖代码中设置的版本 |
| `GRPCListenAddr` | string | 否 | gRPC 监听地址，默认随机端口 |
| `PPROFAddr` | string | 否 | pprof HTTP 监听地址，空则不启用 |
| `Weight` | string | 否 | Nacos 注册权重 |
| `GRPCServerType` | string | 否 | 服务类型标识，用于版本感知路由 |
| `Log.Level` | string | 否 | 日志级别：debug / info / warn / error |
| `Log.FilePath` | string | 否 | 日志文件目录，空则输出到 stdout |
| `Log.FileName` | string | 否 | 日志文件名前缀 |
| `Nacos.<name>` | object | 否 | Nacos 客户端配置，可配置多个 |
| `Service.<name>` | object | 否 | 下游服务版本约束 |

### 环境配置最佳实践

1. **每个环境独立目录**：`config/dev/`、`config/test/`、`config/prod/`，避免文件混杂。
2. **敏感信息不外泄**：Nacos 密码、数据库连接串等应通过环境变量或 Nacos 配置中心动态注入，不要硬编码在 YAML 中。
3. **版本约束显式声明**：`Service` 段明确列出允许调用的下游服务版本，防止灰度期间流量串版本。

## Nacos 部署要点

### 注册中心配置

```go
import (
    "github.com/jekymicro/jekymicro/registry/nacos"
)

reg, err := nacos.NewRegistry(nacos.RegistryArgs{
    Addrs:       []string{"127.0.0.1:8848"},
    NamespaceID: "my-project-dev",
    Group:       "DEFAULT_GROUP",
})

app, err := jekymicro.New("my-service",
    jekymicro.WithRegistry(reg),
)
```

### 版本感知路由

框架内置 `registry/nacos/selector.go` 中的 `NewVersionStrategy`，配合 `Service` 配置实现版本过滤：

```go
sel := selector.NewSelector(
    selector.Registry(reg),
    selector.SetStrategy(nacos.NewVersionStrategy(cfg.Service)),
)

app, err := jekymicro.New("my-service",
    jekymicro.WithRegistry(reg),
    jekymicro.WithSelector(sel),
)
```

### 多集群隔离

- 使用 `NamespaceId` 隔离不同环境（dev / test / prod）。
- 使用 `Group` 隔离不同业务线或地区。
- 跨集群调用时，确保 registry 和 selector 的 `NamespaceId` / `Group` 一致。

## 进程锁与单实例保障

框架在 `New()` 中自动调用 `setServiceRecord`，在工作目录创建 `<service>@work` 文件锁：

- 同一工作目录下禁止启动同名服务的第二个进程。
- 服务停止时自动删除锁文件。
- 若服务异常退出，手动删除 `<service>@work` 后重新启动。

## 启动脚本示例

```bash
#!/bin/bash
set -e

ENV=${1:-dev}
SERVICE="my-service"
CONFIG="./config/${ENV}/${SERVICE}@${ENV}.yaml"

# 清理异常退出留下的锁文件
rm -f "./${SERVICE}@work"

exec ./${SERVICE} -env="${ENV}" -config="${CONFIG}" -withPprof=true
```
