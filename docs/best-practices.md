# 服务间调用最佳实践

## 1. 客户端创建与复用

框架在 `New()` 中创建的 `client.Client` 已通过 `app.Client()` 暴露，应在服务生命周期内复用，不要每次调用都新建客户端：

```go
func (s *myService) callUser(ctx context.Context) error {
    c := s.app.Client() // 复用，不要重复创建
    // ...
}
```

## 2. 超时与重试

go-micro v3 客户端默认没有超时和重试限制。建议在调用时显式设置：

```go
import (
    "github.com/asim/go-micro/v3/client"
    "time"
)

req := c.NewRequest("user", "User.RemoteCall", &pb.Req{}, client.WithRequestTimeout(time.Second*3))
```

对于重试敏感的操作（如扣款、发货），应在业务层实现幂等，而不是依赖传输层重试。

## 3. 版本感知调用

使用 `registry/nacos` 提供的过滤器，按需固定到特定节点：

```go
// 按 IP 固定（调试或灰度）
selector.FilterNodeByIP("10.0.0.5")

// 按 metadata 匹配
selector.FilterNodeByMetadata("region", "ap-southeast-1")
```

不要在业务代码中硬编码目标地址，始终通过 registry + selector 发现。

## 4. 异步调用与背压

### DB 异步查询

使用 `db.DefaultRouter.AsyncQuery` 将查询提交到全局协程池：

```go
router.AsyncQuery(queryType, args)
```

适用于日志写入、非关键缓存更新等场景。注意：
- `AsyncQuery` 不返回错误，失败静默丢失。
- 关键业务逻辑应使用 `BlockQuery`。

### 自定义异步任务

对于非 DB 的异步工作，使用框架提供的 `workerqueue` 或 `pool`：

```go
// 固定大小 worker pool（有界队列）
wp := workerqueue.NewWorkerPool(50)
wp.Start()
wp.AddTask(func() { /* async work */ })

// 或直接使用全局 ants pool
pool.Submit(func() { /* async work */ })
```

## 5. 热重载数据接入

```go
itemData := &ItemData{}
data.GetDataManager().Add("item", itemData)

app, err := jekymicro.New("my-service",
    jekymicro.WithConfigClient(configClient), // 自动注册监听 + BatchApplyData
)
```

- 所有 `IData` 实现应在 `New()` 之前注册到 `DataManager`。
- `Validate` 中做严格校验，失败时返回错误，`BatchApplyData` 会聚合所有错误。
- `Rollback` 中实现可回退逻辑，但目前框架的 `BatchApplyData` 是并行应用，失败时不会自动回滚已成功的项，业务需谨慎设计。

## 6. 健康检查与优雅关闭

框架 `BeforeStop` 钩子会自动：
1. 从 Config service 注销监听
2. 释放 goroutine pool
3. 关闭自定义 listener（User 模式）
4. 关闭 HTTP server（Gateway 模式）

业务应把清理逻辑放在 `WithBeforeStop` 中：

```go
jekymicro.WithBeforeStop(func() error {
    dbConn.Close()
    redisPool.Close()
    return nil
}),
```

## 7. 错误处理与日志

- 框架全局使用 `zap` 日志，通过 `zap.L()` 获取 logger。
- 不要在热路径（每请求/每包）打印 `Debug` 日志，使用 `zap.L().Debug(...)` 并在生产环境调高日志级别。
- 服务间调用错误应包含目标服务名、方法名、版本，便于分布式追踪。
