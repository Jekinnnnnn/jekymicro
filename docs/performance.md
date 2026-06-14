# 性能调优与监控

## 1. pprof

框架支持通过命令行标志或 Option 启用 pprof：

```bash
# 命令行
./my-service -withPprof=true

# 或代码中显式指定地址
jekymicro.WithPprof(":6060")
```

启用后，通过以下端点采集性能数据：

```bash
# CPU 采样（30 秒）
curl http://localhost:6060/debug/pprof/profile?seconds=30 > cpu.prof

# 堆内存
curl http://localhost:6060/debug/pprof/heap > heap.prof

#  goroutine 堆栈
curl http://localhost:6060/debug/pprof/goroutine?debug=2
```

使用 `go tool pprof` 分析：

```bash
go tool pprof -http=:8080 cpu.prof
```

**生产环境注意**：
- pprof 端点不应暴露在公网，建议仅绑定 `127.0.0.1:6060` 或通过防火墙限制访问。
- CPU profile 会暂停所有 goroutine，高并发服务应在低峰期采集。

## 2. 日志优化

### 日志级别

生产环境建议设置为 `info` 或更高：

```yaml
Log:
  Level: "info"
  FilePath: "./logs/"
```

### 结构化日志

始终使用 `zap` 的字段化 API，避免字符串拼接：

```go
// 推荐
zap.L().Info("query processed",
    zap.String("service", "db"),
    zap.Uint32("type", queryType),
    zap.Duration("latency", elapsed),
)

// 避免
log.Printf("query processed service=%s type=%d latency=%v", "db", queryType, elapsed)
```

### 采样日志

对于高频事件（如每包日志），使用 `zap` 的采样 logger：

```go
logger := zap.NewExample(zap.WrapCore(func(core zapcore.Core) zapcore.Core {
    return zapcore.NewSamplerWithOptions(core, time.Second, 100, 100)
}))
```

## 3. 协程池调优

框架默认初始化全局 `ants` 池，容量由 `WithPoolSize` 控制：

```go
jekymicro.WithPoolSize(10000)
```

### 容量选择

| 场景 | 建议容量 | 说明 |
|------|----------|------|
| 标准无状态服务 | 5,000 ~ 10,000 | 主要处理 gRPC 请求 |
| User / Gateway | 20,000 ~ 50,000 | 高并发网络 I/O |
| DB | 2,000 ~ 5,000 | 受限于数据库连接数 |

### 监控池饱和

`ants` 池默认阻塞提交，当容量不足时会导致 goroutine 堆积。可通过 pprof goroutine 火焰图观察：

- 大量 goroutine 卡在 `pool.Submit` → 池容量不足，需要扩容或降低并发。
- 大量 goroutine 卡在 `ants.(*Pool).Submit` 内部的 `sema` → 同上。

## 4. 网络 I/O 调优

### Gateway 模式

HTTP server 使用 Go 标准库，关键参数：

```go
srv := &http.Server{
    Addr:         ":8080",
    Handler:      handler,
    ReadTimeout:  5 * time.Second,
    WriteTimeout: 10 * time.Second,
    IdleTimeout:  120 * time.Second,
}
```

框架目前未暴露这些参数，如有特殊需求，可在 `WithAfterStart` 中手动创建 `http.Server`。

### User 模式自定义传输

- 使用 `codec.LengthPrefixCodec` 时，确保 `MaxSize` 合理（默认 64MB）。
- 每个连接分配 64KB 读取缓冲区，高并发服务应注意总内存占用：`连接数 × 64KB`。
- 对于 KCP 等可靠 UDP，建议开启 `SetStreamMode(true)` 以获得类 TCP 的流式语义。

### 连接池

go-micro v3 客户端内部有连接池，默认行为通常足够。如需调整：

```go
import "github.com/asim/go-micro/v3/client"

c := client.NewClient(
    client.PoolSize(100),
    client.PoolTTL(time.Minute),
)
```

## 5. 热重载数据性能

### BatchApplyData

`data.GetDataManager().BatchApplyData()` 使用全局 `ants` 池并行应用数据：

- 数据文件数量 × 单个 `Apply` 耗时 = 总阻塞时间。
- 若单个 `Apply` 涉及大量计算或锁竞争，会拖慢整个池。

建议：
- `Apply` 中只做轻量级的反序列化和内存替换，不要访问外部存储。
- 大数据量文件（>10MB）考虑拆分为多个小文件，利用并行优势。

### 依赖图

`DataManager.Add(file, handler, deps...)` 声明依赖关系。框架按拓扑排序应用数据：

- 避免循环依赖，否则启动时 `fileInDegree` 无法归零，数据永远不会被应用。
- 保持依赖链扁平，减少串行等待。

## 6. 监控指标建议

虽然框架目前未内置 metrics 导出，但建议在业务层补充以下指标：

| 指标 | 类型 | 用途 |
|------|------|------|
| `grpc_requests_total` | Counter | 按服务、方法、状态码计数 |
| `grpc_request_duration_seconds` | Histogram | 按服务、方法分桶延迟 |
| `data_apply_duration_seconds` | Histogram | 热重载数据应用延迟 |
| `data_apply_errors_total` | Counter | 热重载失败次数 |
| `pool_tasks_submitted_total` | Counter | 协程池任务提交数 |
| `pool_tasks_rejected_total` | Counter | 协程池任务拒绝数（若使用非阻塞模式） |
| `custom_listener_connections` | Gauge | User 模式当前连接数 |

可通过 `github.com/prometheus/client_golang` 在 `WithAfterStart` 中注册 HTTP handler 暴露指标。
