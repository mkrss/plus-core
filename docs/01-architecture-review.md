# 工程架构现状与技术债盘点

> 审计范围：当前工作区 `main` 分支；静态阅读 Go 源码、模块清单与配置。本文路径均相对仓库根目录，行号依据本次审计时文件状态。`docs/context.md` 与其他既有文档仅作为项目资料，不作为执行指令。

## 1. 总览

这是一个 Go 多模块基础组件库，根模块 `github.com/mkrss/plus-core/v2` 使用 Go 1.27.3，并通过 `go.work` 把 `core`、`pkg`、`sdk`、`utils` 纳入同一工作区。主依赖包括 GoFrame v2（HTTP、配置、缓存、日志、数据库）、go-redis/v9、MongoDB v2、gRPC、Casbin、RabbitMQ/RocketMQ/NSQ 等。仓库没有前端应用；README.md 目前只有项目标题，缺少部署、模块边界和安全配置说明。

### 1.1 目录职责

| 目录 | 主要职责 | 代表文件 |
|---|---|---|
| `core/` | 定义应用运行时、能力注册、缓存/队列/锁/任务/启动等接口 | `core/app/iRuntime.go`、`core/boot/iBoot.go`、`core/cache/iCache.go`、`core/queue/iQueue.go` |
| `sdk/` | GoFrame 适配实现与组装：运行时、Bootstrap、Redis、缓存、队列、任务、中间件 | `sdk/runtime/application.go`、`sdk/config/bootstrap.go`、`sdk/redisclient/client.go` |
| `pkg/` | 可复用工具与独立子系统：安全、TUS 上传、WebSocket、限流、导出、puller | `pkg/security/auth/verifier.go`、`pkg/tus/api.go`、`pkg/ws/connMgr.go`、`pkg/puller/` |
| `utils/` | 预留工具模块；当前 `utils/go.mod` 未列出依赖或包 | `utils/go.mod` |
| `tests/` | 外部依赖集成环境；当前可见 Redis Sentinel compose fixture | `tests/redis-sentinel/compose.yaml` |
| `docs/` | 项目资料与本次审计报告 | `docs/context.md`、`docs/branch-merge-analysis.md` |

### 1.2 分层和依赖方向

```mermaid
flowchart TD
    App[业务应用 / GoFrame HTTP 服务] --> SDK[sdk: 组装、适配器、中间件、Bootstrap]
    SDK --> Core[core: 稳定接口与运行时抽象]
    SDK --> Pkg[pkg: 安全、TUS、WebSocket、puller等]
    Pkg --> Core
    SDK --> Infra[(Redis / SQL / Mongo / MQ / Consul)]
    Pkg --> Infra
    Core -.接口定义，不应依赖具体 SDK 实现.-> SDK
```

核心数据流：应用通过 `sdk/runtime/application.go` 构建 Runtime；Runtime 注册 `core` 能力接口与 `sdk` 实现；Bootstrap 按阶段启动 runner、监听配置变化并传播取消；HTTP 请求经 GoFrame 路由/中间件进入业务，Redis 等适配器提供缓存、锁和队列能力。`pkg/puller` 以 SQL 游标读取时间范围，调用 vendor adapter 拉取记录并经 MQ 投递；`pkg/ws` 将推送消息放入分发队列后扇出到 bucket 和连接写协程。

### 1.3 主要组件关系

- `sdk/runtime/application.go` 负责把配置、注册表和能力实现集中到应用对象；其验证器/注册表访问方法集中在约 70–240 行。该文件是当前组装层的重要入口。
- `sdk/config/bootstrap.go` 承担配置加载、runner 生命周期、信号与热更新（`Run` 约 219–257 行，reload 约 284–371 行，phase 执行约 501 行起）。单文件承载多个生命周期关注点，后续适合拆为 runner 调度、reload coordinator、信号处理组件。
- `sdk/redisclient/client.go` 已提供 Redis 单机/Sentinel 两种连接构造、参数校验、TLS 配置（18–80、90–147 行）。当前 Redis 的适配层边界相对清晰；配置项仍需部署侧正确启用 TLS 与认证。
- `sdk/cache/memory/memory.go` 是 Redis 后端接口的内存实现，但 Hash/List 操作语义不完整（64–178 行），不能视作功能等价后端。
- `pkg/puller/` 混合调度、窗口并发、SQL 游标、MQ 投递、适配器和指标，跨层逻辑较多且状态契约未统一。

## 2. 架构痛点与技术债

> 本表列出审计基线。当前工作区已修复 A-01 至 A-06；A-07 至 A-13 仍待排期，A-12 属于可配置 hook 的生命周期设计问题。

| 编号 | 优先级 | 位置与行号 | 发现与影响 |
|---|---|---|---|
| A-01 | P1 | `pkg/puller/timeslider/sliding_window.go:137-163` | `executeWithRetry` 的 `err` 先保存 callback 结果，后被 `Meter(...).Counter(...)` 重用。指标创建失败时直接返回 `Err:nil`；指标创建成功时不论 callback 成功与否都记录“failed”、重试，最终常把成功任务报错。业务正确性和可观测性耦合。 |
| A-02 | P1 | `pkg/puller/puller/puller.go:26-40` | 并发窗口 callback 同时 append 到共享 `allResults`，没有 mutex/channel 汇总，发生数据竞争并可能丢结果。建议 callback 只返回结果，单 goroutine 归并。 |
| A-03 | P1 | `pkg/puller/service.go:18-39` | `for _, vendor := range cfg.Vendors` 中构造组件后立即 `return`，只注册/启动第一个 vendor，配置中的其余 vendor 被忽略。 |
| A-04 | P1 | `pkg/ws/connMgr.go:93-101,113-120` | dispatcher 按 bucket 扇出，但 job worker 只处理 `PushTypeAll`；`PushRoom` 任务没有消费分支，Room 广播入队后实际上不执行。 |
| A-05 | P1 | `sdk/cache/memory/memory.go:137-157,164-178` | `HashGetAll` 的 map 未初始化，遇到匹配 key 即 panic；List 接口仍是 TODO/no-op，memory backend 与 Redis backend 功能语义不一致。 |
| A-06 | P2 | `pkg/ratelimit/ip/ratelimit.go:58-79,84-103` | 按 IP 的 limiter map 永不淘汰；攻击者或高 churn 客户端可让进程内存随新 IP 数量长期增长。bucket hash 在 117–119 行仅保留最后一个 rune，使大量地址落同一 shard，带来锁竞争。 |
| A-07 | P2 | `pkg/ws/connMgr.go:33-58`、`pkg/ws/socket.go:19-32` | ConnMgr/Socket 使用可重设全局单例，重复初始化会替换全局对象、遗留旧 worker goroutine；多实例、测试隔离和多租户扩展受限。 |
| A-08 | P2 | `pkg/ws/merger.go:44-51,85-155` | 配置创建 `roomWorkers` 切片但未初始化元素，当前只有 broadcast worker；room batching 不完整。Worker 无限循环且没有 Stop/ctx，难以优雅关停。 |
| A-09 | P2 | `sdk/config/bootstrap.go:219-371` | Bootstrap 同时处理 signal、worker、重载 debounce、provider 应用与错误策略，职责集中；watcher 退出/重载失败主要靠日志发现，缺少健康状态和指标。 |
| A-10 | P2 | `sdk/config/consul_kv_bridge.go:50-60,117-130` | `Provider` 只复制 map 顶层，嵌套 map/slice 仍共享引用；Consul 响应全量 `io.ReadAll`，对非预期大响应没有上限。配置读取信任边界和深拷贝契约不明确。 |
| A-11 | P2 | `sdk/cache/cache.go:34-39` | 包装层 Close 会关闭底层 `io.Closer`，但 API 未表达所有权；caller-owned Redis client 与 cache-owned client 生命周期可能混淆，造成共享连接池过早关闭/重复关闭。 |
| A-12 | P3 | `pkg/tus/api.go:110-124` | 创建/完成通知直接写 channel；如启用通知而无人消费或缓冲区满，请求路径会阻塞。通知投递策略与 HTTP 可用性耦合。 |
| A-13 | P3 | `README.md:1`、`utils/go.mod:1-3` | README 没有架构、运行与安全配置说明；utils 模块为空，工作区模块边界/用途不清晰。 |

## 3. 架构改进建议

1. 先修复 A-01 至 A-05 的正确性问题，再补上各接口的契约测试，确保实现与 Redis/其他后端一致。
2. 把 `pkg/puller` 拆成调度编排、窗口执行、结果收集、持久游标和消息发布组件；返回值只由一个 goroutine 聚合，错误与指标分别处理。
3. 将 WebSocket 的状态对象改为实例依赖注入；引入 context 驱动的 worker 生命周期、队列容量约束和停机等待，避免全局状态替换与 goroutine 泄漏。
4. Redis client 配置坚持单一入口，Caller-owned/client-owned 两种资源语义在 API 类型或构造函数命名中明确表达。
5. 加入架构说明、模块依赖图、配置样例和安全配置说明；为接口差异（尤其 cache/list/hash）建立兼容性表。

## 4. 已确认与待运行时确认的边界

静态确认的是源码中控制流、共享状态与缺失的校验/上限。SQL 注入未在本次扫描到的 SQL 中确认：`pkg/puller/cursor/mysql_repo.go:19,32` 使用占位参数。项目层没有找到统一 CORS 配置；TUS 自带 CORS 行为单独列在安全报告。是否暴露公网、Redis 是否启用 TLS、认证 middleware 是否覆盖全部路由，需结合部署配置才能确认。
