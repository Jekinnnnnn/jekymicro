# jekymicro 框架提炼 TODO（按优先级排序）

> 说明：本列表按优先级从高到低排列。当前阶段聚焦**高层架构设计与基础功能验证**，不迁移现有游戏业务服务。
> 新框架根目录：`/home/jekin/yeahka/jekymicro`

---

## P0 — 基础设施与核心抽象

- [x] **1. 初始化框架仓库**
  - 在 `/home/jekin/yeahka/jekymicro` 创建目录结构
  - `go mod init github.com/jekymicro/jekymicro`（或用户指定的 module path）
  - 建立目录：`app/`、`registry/`、`config/`、`data/`、`transport/`、`codec/`、`cmd/`、`examples/`

- [x] **2. 定义 Application 接口**
  - 设计 `Application` 接口：`Name() / Run() / Stop() / Client() / Server()`
  - 设计 `Option` 模式，定义扩展点
  - 输出设计文档到 `docs/application.md`

- [x] **3. 提取标准服务启动模板**
  - 从 `cattie/service/account/cmd/main.go` + `cmd/service.go` 中抽象出通用启动流程
  - 在 `app/app.go` 中实现：args → rc lock → YAML 加载 → logger → Nacos → gRPC server → registry → selector → pool → lifecycle hooks → run
  - 目标：用户代码从 ~120 行降到 ~20 行

---

## P1 — 框架核心能力

- [x] **4. 设计通用 Registry 抽象，Nacos 作为可选实现**
  - 定义 `Registry` 接口，框架不绑定具体注册中心
  - 将 `cattie/lib/go-micro/util.go` 中的 Nacos 逻辑作为可选插件：`registry/nacos/`
  - 提供 `WithRegistry(r Registry)` 选项，由用户选择注册中心（Nacos、Consul、etcd 或自研）
  - 版本感知加权随机选择策略作为 selector 的通用能力保留

- [x] **5. Config Service 自动集成**
  - 将 `cattie/service/config/util/util.go` 的 Register/UnRegister 逻辑下沉为框架内置 `ConfigClient`
  - 在 `AfterStart` 中自动完成：注册监听 → 接收初始配置 → `BatchApplyData`
  - 在 `BeforeStop` 中自动完成：注销

- [x] **6. CommonHandler 占位**
  - 将 `cattie/lib/service/handler.go` 的 `GRPCCommonHandler` 迁移到 `transport/grpc/common.go`
  - 由于框架保持 proto-agnostic，CommonHandler 提供占位接口，实际注册由用户通过 `WithHandler` 完成

- [x] **7. 迁移热重载数据管理**
  - 将 `cattie/lib/data_manager/manager.go` 迁移到 `data/manager.go`
  - 保留 `IData` 接口：`Validate / GetValidByteData / Apply / Rollback`
  - 保留 `BatchApplyData` 并行应用与错误聚合逻辑

---

## P2 — 特殊服务形态适配（高层设计）

- [x] **8. 设计 Gateway 模式**
  - 提供 `WithHTTPHandler(http.Handler)` 用于 Gin/HTTP 服务
  - 提供通用传输层代理选项：`WithProxyTransport(transport ProxyTransport)`，传输层可插拔（KCP / TCP / Unix Domain Socket / WebSocket 等）
  - Gateway 作为边缘网关的形态是 "HTTP + gRPC + 可选自定义传输代理"

- [x] **9. 设计 User 模式**
  - 提供 `WithCustomListener(ln net.Listener)` 用于接入自定义传输层（KCP / TCP / Unix Domain Socket 等）
  - 业务层通过 `WithPacketHandler(handler PacketHandler)` 注册包处理器，与传输层解耦
  - gRPC 控制面保持标准流程

- [x] **10. 设计 DB 模式**
  - 提供 `WithQueryRouter(router QueryRouter)` 用于 QueryHandlerMap
  - 保留 `BlockQuery / AsyncQuery` 语义
  - 异步查询缓冲与背压机制作为默认行为

- [x] **11. 设计 Config 模式**
  - 提供 `WithDataLoader(loader DataLoader)` 接口
  - 内置 `LocalDataLoader`（fsnotify），可选提供远程数据源加载器（如 Nacos、etcd、Apollo 等）
  - 保留依赖图排序与热重载推送逻辑

---

## P3 — 工具链与基础验证

- [x] **12. 实现 `jekymicro init-service` CLI**
  - 命令入口：`cmd/jekymicro/main.go`
  - 实现 `init-service` 子命令，生成标准目录和模板文件
  - 生成标准服务目录：`cmd/`、`config/`、`internal/micro_handler/grpc/`、`const/`
  - 生成最小 `main.go` 模板
  - 生成对应环境的 YAML 模板

- [x] **13. 最小 echo-service 验证**
  - 示例位于 `examples/echo/main.go`
  - `go1.25.8 build ./...` 通过，echo 示例编译通过
  - 在 `examples/echo/` 创建一个标准 gRPC 服务
  - 验证：
    - 能启动并注册到 Nacos
    - 能响应 `Healthy` / `StopServer` RPC
    - 能通过 Config service 接收并应用热重载数据
    - 能被其他服务通过 gRPC 调用

- [x] **14. Gateway → User → DB 链路验证（最小化版本）**
  - 在 `examples/minigame/` 搭建最简化三服务链路
  - 验证：Gateway (HTTP + 自定义传输代理) → User (自定义传输监听 + gRPC) → DB (BlockQuery) 的端到端连通性
  - 不引入真实业务逻辑，仅做协议转发和调用验证

- [x] **15. 编写高层架构文档**
  - `docs/architecture.md`：框架分层、服务形态、启动流程
  - `docs/getting-started.md`：从零创建一个标准服务
  - `docs/options.md`：所有 Option 的参考文档

---

## P4 — gateway-user-db 核心模块实现（当前阶段）

> 目标：将 `cattie` 中最经典的 `gateway-user-db` 三层架构提炼为 `jekymicro` 核心模块。
> 协议：测试阶段字符串作为 `[]byte` 内容，未来可替换为 protobuf。
> 存储：DB 层使用简单 key-value 文件存储，内置读写分离。

按实现优先级排序：

### P4.0 — 协议层（最优先，上层全依赖）

- [x] **19. 实现 `protocol` 包**
  - 文件：`protocol/protocol.go`
  - 定义 `Base` 结构体：`MsgId` / `ErrCode` / `Seq` / `Buffer []byte`
  - 实现 `Marshal(base *Base) ([]byte, error)` 和 `Unmarshal(data []byte) (*Base, error)`
  - 测试阶段 `Buffer` 直接承载字符串字节，未来只改内部编解码
  - 提供 `String()` 调试辅助方法
  - 写单元测试验证字符串内容的编解码一致性

### P4.1 — DB 文件存储层（User 层依赖 DB 调用）

- [x] **20. 实现 `db/store` 文件存储 + 读写分离**
  - 文件：`db/store/filestore.go`
  - `FileStore` 结构体：`dataDir` + `cache map[string][]byte` + `sync.RWMutex` + `writeCh`
  - 启动时扫描 `dataDir`，将所有 `.dat` 加载到内存 `cache`
  - `Get(key)`：读内存 cache（`RLock`），纯内存、不走文件 IO
  - `Set(key, value)`：先写内存 cache（`Lock`），再推入 `writeCh` 异步刷盘
  - `Delete(key)`：同上，异步删除文件
  - 后台 goroutine 消费 `writeCh`，每个 key 对应一个文件 `dataDir/<key>.dat`
  - 单元测试：读写一致性、文件落盘验证、并发安全

- [x] **20b. 实现 DB Service 与一键启动封装**
  - 文件：`db/service.go`
  - 实现 `DBService`：go-micro gRPC handler，暴露 `BlockQuery` / `AsyncQuery`
  - 实现 `DBClient`：封装对 DB 服务的 gRPC 调用，支持 `client.CallOption`
  - 实现 `NewFileStoreRouter(dataDir)`：一键启动封装，返回 `(*FileStore, QueryRouter, error)`，内置 load/save/delete 三个 handler
  - 通过 `app.WithDBService(router)` 将 DB 服务注册为 jekymicro 核心组件

### P4.2 — User 核心模块（含 Agent + Module 接入）

- [x] **21. 实现 `user` 包 — Agent 与消息分发**
  - 文件：`user/agent.go`
  - 定义 `Agent` 接口：`UID() / Conn() / Send(*protocol.Base) error / CallDB(queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error) / Close()`
  - `DefaultAgent` 持有 `net.Conn` + gRPC DB client
  - 支持 `GetData(key) / SetData(key, val)`：per-agent 数据嵌入，供 module 生命周期使用
  - 文件：`user/module.go`
  - 定义 `Module` 接口：`Name() / OnAttach(Agent) error / OnDetach(Agent) error`
  - 全局 `csHandlers` / `ssHandlers` / `forwardHandlers` map + `sync.RWMutex`
  - `RegisterCSHandler(msgId uint32, handler CSProtoHandler)`
  - `RegisterSSHandler(msgId uint32, handler SSProtoHandler)`
  - `RegisterForwardHandler(msgId uint32, handler ForwardProtoHandler)`：dispatch 优先级最高
  - 文件：`user/db_client.go`
  - 封装通过 gRPC 调用 DB 服务 `BlockQuery` / `AsyncQuery` 的逻辑（已合并到 `db/service.go`）

- [x] **22. 实现 `user` 包 — UserService 与 PacketHandler**
  - 文件：`user/user.go`
  - `UserService` 实现 `transport.PacketHandler` 接口
  - `OnPacket` 流程：`protocol.Unmarshal` → 按 `MsgId` 查 handler map → 创建 `Agent` → 调用 handler
  - 提供 `user.WithUser(opts *Options) (net.Listener, *UserService, error)` 高层封装

### P4.3 — Gateway 核心模块（全双工通信）

- [x] **23. 实现 `gateway` 包 — 全双工 Proxy**
  - 文件：`gateway/proxy.go`
  - `Proxy` 结构体，提供 `Start(clientConn, userConn net.Conn)`
  - 启动两个 goroutine：`clientToUser`（`copyLoop`）和 `userToClient`（`copyLoop`）
  - 任一方向断开即清理双向连接
  - 文件：`gateway/gateway.go`
  - `Gateway` 结构体：HTTP handler、TCP proxy、服务发现（Selector）
  - 收到连接后，通过 Selector 或直接地址获取 User 地址，Dial 建立连接，启动 Proxy
  - 实现 `gateway.WithGateway(opts *GatewayOptions) ([]app.Option, *Gateway, error)`：一键启动封装，自动注册 HTTP handler + TCP proxy listener 生命周期，使 Gateway 成为与 User/DB 同级的核心组件

### P4.4 — 端到端集成验证

- [x] **24. 编写 `examples/gw_user_db/` 三服务集成示例**
  - `examples/gw_user_db/db/main.go`：使用 `db.NewFileStoreRouter("./db_data")` 一键启动 DB 服务
  - `examples/gw_user_db/user/main.go`：注册 module（含 `OnAttach`/`OnDetach`）+ echo handler（含 proactive server-push），使用 `user.WithUser` 启动 User 服务
  - `examples/gw_user_db/gateway/main.go`：使用 `gateway.WithGateway` 一键启动 Gateway（HTTP + TCP proxy 全生命周期托管）
  - 验证链路：TCP → Gateway → User handler → DB `BlockQuery` → 返回结果
  - 验证全双工：User handler 中主动 `agent.Send()`，确认客户端能收到推送

- [x] **25. 跑通集成测试**
  - `go test ./protocol/... ./db/store/... ./user/... ./gateway/...` ✅ 全部通过
  - `go build ./examples/gw_user_db/...` ✅ 编译通过
  - `go build ./...` ✅ 全部编译通过

### P4.5 — cattie user service 核心设计迁移到 jekymicro/user

- [x] **26. 实现 WriteWorker（networker）**
  - 文件：`user/net/writer.go`
  - `InitAllWriteWorker()` 创建 `runtime.NumCPU()` 个写工 goroutine
  - `GetWriteWorker(userID)` 用 FNV-1a 哈希 userID 选择固定 worker，保证同一用户消息有序
  - `DefaultAgent.Send` 优先投递到 writeWorker channel，异步不阻塞 handler
  - 单元测试：哈希一致性、有序性、StopAll 安全退出

- [x] **27. 实现 Agent 状态机**
  - 文件：`user/agent_status.go`
  - `uint64` 高 32 位存 epoch（防重用计数），低 32 位存 status
  - 状态：INIT / LISTENING / CLOSING / SLEEP / CHANGING_CONN / VLLOGIN / INIT_FAIL / LOAD_FAIL
  - `CompareAndSwapAgentStatus` 无锁 CAS 切换，防止并发停服与重连竞态
  - 单元测试：CAS 成功/失败、epoch 不变性、并发安全

- [x] **27b. 修复 Agent 状态机并发竞态**
  - 文件：`user/agent.go` / `user/user.go` / `user/manager_actions.go`
  - `stop(cacheEpoch)` 增加 epoch guard，旧连接 stop 不会误伤复用后的新 agent
  - `RegisterAgent` 用 CAS `INIT -> LISTENING`，失败则关闭 agent 不再服务
  - `handleRelogin` 用 CAS `CHANGING_CONN -> LISTENING`，失败关闭新连接
  - `handleRelogin` 中 `agent.conn = args.Conn` 改为 `SetConn(args.Conn)`，消除 data race
  - 新增 race 测试：start/stop 竞态、relogin/stop 竞态、stop epoch guard

- [x] **27c. 移除冗余的 `closed atomic.Bool`，统一由 `statusTag` 表达关闭状态**
  - 文件：`user/agent.go` / `user/manager_test.go` / `user/agent_status_test.go`
  - 删除 `closed` 字段，新增 `isClosed()` 由 `CLOSING / SLEEP` 推导
  - `Close()` 用 CAS 切到 `CLOSING` 后关闭连接，保证幂等和状态一致
  - `wakeup()` / `sleep()` 不再维护独立的 closed 标志
  - `manager_test.go` 改用 `mockConn`，避免 `net.TCPConn{}` Close 风险
  - 新增测试：`isClosed` 状态推导、`Close()` 幂等性

- [x] **28. 实现 AgentManager**
  - 文件：`user/manager.go` + `user/manager_actions.go`
  - 多 shard 设计：`runtime.NumCPU()` 个独立 goroutine，按 userID 哈希路由
  - 每个 shard 串行处理消息，天然线程安全
  - 支持：RegisterAgent / UnregisterAgent / KickoutAgent / ReloginAgent / StopAllAgents / FetchOnlineUsers
  - Sleep agent 复用池：销毁后进入复用池，减少 GC 压力（epoch 区分新老 Agent）
  - `InitAgentArgs` 支持传入已有 Agent（兼容 jekymicro `OnConnect` 先创建 Agent 的模式）
  - 单元测试：注册/注销、踢人、全停、在线用户查询

- [x] **29. 实现 Module 生命周期钩子**
  - 文件：`user/lifecycle.go`
  - 全局钩子注册：`RegisterAfterInit`、`RegisterBeforeStartRealAgent`、`RegisterBeforeStopRealAgent`、`RegisterBeforeStartVirtualAgent`、`RegisterBeforeStopVirtualAgent`
  - 在 `UserService.RegisterAgent` 和 `OnDisconnect` 的合适位置自动调用
  - 单元测试：钩子注册、调用顺序、错误传播

- [x] **30. 集成到 UserService**
  - 文件：`user/user.go`（重构）
  - `UserService` 内嵌 `AgentManager` + `WriteWorkerList`
  - `OnConnect`：创建 Agent → 绑定 WriteWorker → OnAttach 模块 → 存入 conn map
  - `RegisterAgent(conn, userID, uid)`：auth 成功后注册到 Manager，调用生命周期钩子，状态设为 LISTENING
  - `OnDisconnect`：调用 beforeStopRealAgent → Manager 注销 → OnDetach 模块 → Close
  - 完全向后兼容：不调用 `RegisterAgent` 的 Agent 仍通过 conn map 正常工作
  - `go test ./user/...` ✅ 全部通过，`go build ./...` ✅ 编译通过

- [x] **30b. 支持运行时 Go plugin 热替换 handler**
  - 文件：`user/pluginapi/pluginapi.go` + `user/plugin_loader.go`
  - 新增共享包 `user/pluginapi`：定义 `Agent` 接口、`CS/SS/Forward` handler 类型、`Registrar` 接口
  - `user.Agent` 改为 `pluginapi.Agent` 别名，保证主程序与插件类型一致
  - 保留 `user/module.go` 的 `RWMutex`；新增 `ReplaceCSHandler / ReplaceSSHandler / ReplaceForwardHandler`
  - 提供 `user.LoadPlugin(path)`：加载 `-buildmode=plugin` 编译的 `.so`，调用 `PluginRegister(pluginapi.Registrar)`
  - 插件只操作 `[]byte`（`base.Buffer`），同一 `MsgId` 多次替换只保留最新
  - 单元测试：替换 API + Linux 插件集成测试（非 short mode）

- [x] **30c. 创建 `user/internal/agentutil` 模块公共库**
  - 文件：`user/internal/agentutil/agentutil.go`
  - 保持 `Agent` interface 小巧，插件边界不受影响
  - 提供 `AsDefaultAgent` 应急转换
  - 定义内部专用 `RichAgent` interface（含 `Status()`、`WriteWorker()`）
  - 提供 `Get/Set` typed wrapper（string / int / []byte / bool）
  - 业务相关 helpers（如 `GetAllItem`）留在服务自己的 `internal/agentutil`
  - 验证：`go test ./user/...` 通过


- [x] **31. 实现 WebSocket 接入层**
  - 文件：`gateway/websocket.go`
  - 定义 `ClientConnection{IP, Conn, Env, Version}`
  - `NewWebSocketHandler` 在指定 path（默认 `/connect`）升级 WebSocket，将连接投递到 channel
  - 支持自定义 `CheckOrigin`、读写 buffer、`sync.Pool` 缓冲池

- [x] **32. 实现 ConnectionProcessor（连接分发）**
  - 文件：`gateway/processor.go`
  - 带缓冲 channel 串行接收 `ClientConnection`
  - 使用 `ants/v2` goroutine pool 异步分发
  - 暴露 `Handler func(ClientConnection)`，Gateway 注入 `handleWSClient` 完成代理
  - `Stop()` 安全关闭 channel 并释放 pool

- [x] **33. 实现 WebSocket↔Backend 全双工代理**
  - 文件：`gateway/proxy.go` 扩展 `WebSocketProxy`
  - `Start(wsConn, backendConn, opts)` 启动两个 goroutine：`wsToNet` / `netToWs`
  - 任一方向出错即双向清理；`Wait()` 阻塞直到两端结束
  - 支持 BinaryMessage、读写超时、backend 读写超时

- [x] **34. 实现 RTT 感知的服务选择器**
  - 文件：`gateway/selector.go`
  - `RTTSelector` 基于 go-micro `registry.Registry` 拉取 User 服务节点
  - 从节点 metadata 读取 `kcp` 地址与 `Weight`
  - 可选 `VersionFilter` 版本过滤（不依赖 go-version 库）
  - 按 RTT 升序、Weight 降序排序；支持软限流丢弃
  - 自动清理 registry 中已消失的 stale RTT 记录

- [x] **35. 实现限流与登录等待队列**
  - 文件：`gateway/ratelimit.go`
  - 端口 cattie `ServiceRateLimit` / `ServiceRTTSample`
  - 100 个样本循环数组，加权平均（每 10 个一组权重递减 7%，越新权重越大）
  - `ShouldDrop` 软过载丢弃规则
  - `LoginWaitList` 链表队列：`InsertWaitList / QuitWaitList / WaitListHead`，退出后自动重排位置

- [x] **36. Gateway 一键启动集成**
  - 文件：`gateway/gateway.go`
  - `GatewayOptions` 新增 `EnableWebSocket / WSPath / UpgraderOpts / ProcessorBuf / RateLimiter / RTTSelector / WSProxyOpts`
  - `WithGateway` 自动注册 WebSocket handler + `ConnectionProcessor` 生命周期
  - TCP proxy 与 HTTP handler 保持向后兼容；未启用 WebSocket 时原有代码零改动
  - `go test ./gateway/...` ✅ 全部通过，`go build ./...` ✅ 编译通过

- [x] **37. 移植 cattie RealAgent 核心生命周期**
  - 文件：`user/real_agent.go`、`user/extensions.go`、`user/user.go`、`user/manager_actions.go`、`user/agent.go`、`transport/conn.go`
  - `transport.TakeoverHandler`：UserService 接管连接读写循环，使 `changeConn` 可以安全替换底层 `net.Conn`
  - `RealAgent.Start`：启动 `startReadClientMessage` + `mainLoop`（client/service/newConn/tick/close）
  - `RealAgent.Stop`：epoch-guarded CAS 到 CLOSING，触发 `beforeStopRealAgent`、数据保存、登出、关闭旧连接、注销 Manager
  - `changeConn`：CAS LISTENING→CHANGING_CONN，执行重连前后钩子，替换连接并重启读 goroutine
  - 业务相关步骤抽象为扩展点：`AgentLoader`、`AgentSaver`、`LoginTracker`、`AuthSender`、`KickoutSender`、`CyclicTrigger`
  - 新增 `user/real_agent_test.go` 覆盖消息分发、Stop 钩子、changeConn、并发安全
  - `go test ./...` ✅ 全部通过，`go test -race ./user/...` ✅ 无 race，`go build ./examples/gw_user_db/...` ✅ 编译通过

- [x] **38. DBClient 提取为全局公共函数**
  - 文件：`user/db_client.go`、`user/agent.go`、`user/user.go`、测试与示例
  - `DefaultAgent` 不再嵌入 `dbClient`/`dbSvcName`
  - 新增包级 `user.SetDBClient(c client.Client, serviceName string)` 和 `user.CallDB(queryType, args, opts...)`
  - `DefaultAgent.CallDB` 委托给全局 `CallDB`，保持 `pluginapi.Agent` 接口兼容
  - `UserService` / `WithUser` 不再携带 DB 相关参数
  - 示例 `examples/gw_user_db/user/main.go` 改为 `user.SetDBClient(app.Client(), "gw-user-db-db")`
  - `go build ./...` ✅、`go test ./...` ✅、`go test -race ./user/...` ✅

---

## P5 — 完善与扩展（后续阶段）

- [x] **16. 纯工具包子模块化**
  - 评估 `cattie/lib/proto_codec`、`net_writer`、`worker_queue`
  - 作为框架可选子模块或独立包暴露

- [x] **17. 设计 datasrc → data handler 代码生成工具**
  - 从 JSON schema 生成 Go struct 和 `IData` 模板
  - 降低 `data/` 包的手写维护成本

- [x] **18. 编写完整文档与最佳实践**
  - 部署指南（Nacos、YAML 环境配置）
  - 服务间调用最佳实践
  - 性能调优与监控（pprof、日志）

---

## 关键设计约束

1. **不替换 go-micro v3**：继续作为底层传输，框架只负责封装和编排。
2. **不迁移现有业务服务**：当前 `cattie/` 中的业务逻辑保持不动，仅作为抽象参考。
3. **Config service 为框架必需组件**：用于服务治理和热重载数据分发。
4. **YAML 配置结构可扩展**：框架提供最小必需集 `CommonConfig`，业务可自定义扩展段。
