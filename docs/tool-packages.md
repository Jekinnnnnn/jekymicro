# 纯工具包评估与子模块化

本文档记录对 `cattie/lib/` 下工具的评估结果，以及它们在 jekymicro 框架中的归属。

---

## 评估结论速览

| 原包 | 框架位置 | 决策 | 原因 |
|------|----------|------|------|
| `proto_codec` | `codec/` | 提取通用接口，不迁移具体实现 | 强耦合项目 proto 定义与 error code |
| `net_writer` | `netwriter/` | 子模块化并解耦 | 核心模式通用，但原实现耦合 channel_message 与 ants |
| `worker_queue` | `workerqueue/` | 子模块化并清理 | 零外部依赖，仅去除示例 main() |
| `channel_message` | — | 暂不提取 | 强耦合 timing wheel 与项目 error code |
| `data_manager` | `data/` | 已迁移 | P1 已完成 |
| `go-micro` | `registry/nacos/` | 已迁移 | P1 已完成 |
| `rc` | `app/app.go` | 已吸收 | 作为 SetServiceRecord 内置于启动流程 |
| `service` | `transport/grpc/common.go` | 已迁移 | P1 已完成 |

---

## 1. codec / proto_codec

### 原貌
`proto_codec` 提供 Client 与 S2S 两套 protobuf 编解码，依赖：
- `cattie/proto/customized/client/core`
- `cattie/proto/customized/server_internal`
- `cattie/data/errcode`

### 框架化方案
由于 proto 定义和 error code 均为项目特定，直接迁移会导致框架与业务耦合。因此框架仅提供：

- **通用 `Codec` 接口** (`codec/codec.go`)：面向自定义传输层（TCP / KCP / UDS）的消息编解码抽象
- **内置 `LengthPrefixCodec`**：4 字节大端长度头 + payload，游戏后端最常见的帧格式
- **`PacketConn`**：基于 `Codec` 的消息导向读写封装

业务若需要 protobuf 编解码，应基于 `Codec` 自行实现，或引用项目内的 `proto_codec` 逻辑。

---

## 2. netwriter / net_writer

### 原貌
`net_writer` 是一个并发网络写入管道：
- 多个 `Worker`，每个 Worker 管理多个 `Writer`
- `Writer` 以令牌桶控制并发写数量，超出的消息排队
- 实际发送通过 `ants` 协程池异步执行
- Worker 与 Writer 之间通过 `channel_message` 通信

### 框架化方案
在 `netwriter/netwriter.go` 中提供解耦版本：

- 移除 `channel_message` 依赖，改为框架内部 `Msg` 结构 + 原生 channel
- 保留 `ants` 依赖，但改用框架全局 `pool` 包（同样基于 `ants/v2`）
- 保留 `Writer` / `Worker` / `Selector` 抽象与默认实现
- 保留令牌桶排队、完成回调、优雅停止等核心语义

### 使用示例
```go
writers := []netwriter.Writer{
    netwriter.NewDefaultWriter(1, 100),
    netwriter.NewDefaultWriter(2, 50),
}
workerList := netwriter.NewWorkerList(nil, 4, writers)

// 提交写任务
ch := netwriter.SelectWorker(workerList, nil)
ch <- netwriter.Msg{
    Type: netwriter.MsgSubmit,
    Args: netwriter.WriteArgs{WriteID: "user-1", Type: 1, Send: func() { conn.Write(buf) }},
}

// 停止
netwriter.StopAll(workerList)
```

---

## 3. workerqueue / worker_queue

### 原貌
`worker_queue` 是一个基于 `container/list` + `sync.Cond` 的固定大小 worker pool。

### 框架化方案
直接迁移到 `workerqueue/workerqueue.go`，仅做以下清理：

- 删除嵌入的 `main()` 示例代码与 `MyTask` 类型
- 将固定 20 worker 改为构造函数参数 `NewWorkerPool(workers int)`
- 保留 `Start / AddTask / Stop` API

### 使用示例
```go
p := workerqueue.NewWorkerPool(20)
p.Start()
p.AddTask(func() { /* work */ })
p.Stop()
```

---

## 4. 暂不提取的包

### channel_message
- 依赖 `yverse-pkg/single_layer_timing_wheel` 与项目 error code
- 框架中已通过 `WithChannelMessage` 选项预留扩展点，具体实现由业务层提供

---

## 构建验证

```bash
go1.25.8 build ./codec/... ./netwriter/... ./workerqueue/...
go1.25.8 vet   ./codec/... ./netwriter/... ./workerqueue/...
```
