# 性能瓶颈与系统优化方案

> 结论均来自静态代码路径；收益是基于减少复杂度、分配或阻塞给出的预期方向，具体百分比需压测验证。本次未运行基准测试。

## 1. 高优先级瓶颈

> 本轮已修正 P-01、P-02 对应窗口重试与并发结果聚合问题，并让窗口任务生产可响应 context 取消；P-04 的 Hash 查询 panic、前缀匹配及全局扫描已改为字段索引；P-05 的限流器已加容量/TTL/FNV 分片；P-08 的 Room 广播消费路径也已修复。其他行仍是待处理优化，收益需要压测验证。

| ID | 当前表现 | 位置 | 优化方案 | 预期收益 |
|---|---|---|---|---|
| P-01 | `SlidingWindow` 每次 callback 后创建指标 Counter，并覆盖 callback 的 err；会误重试成功任务或吞掉失败，增加回调、DB/MQ负载 | `pkg/puller/timeslider/sliding_window.go:137-163` | 先判断 callback err；将指标 instrument 在启动时创建并复用；重试用可取消 timer/select，记录真实错误 | 消除无效重试；成功路径最多一次回调，失败路径最多按策略重试；降低 DB/API/MQ 重复流量 |
| P-02 | 每窗口结果都保留在 `allResults`，与 `results` 双份汇总；并发 append 存竞争，日志还打印全部结果 | `pkg/puller/puller/puller.go:26-46` | 结果统一由 collector 单 goroutine 汇总；只返回必要字段；不要 debug 输出整批记录 | 消除数据竞争；大型回溯任务峰值内存可近似减少重复结果集占用，日志 I/O 随结果量下降 |
| P-03 | SlidingWindow 创建 worker pool，但 task/result 通道无缓冲；生产者和收集器背压耦合，ctx 取消不会停止生产/worker 回调等待 | `pkg/puller/timeslider/sliding_window.go:68-118,137-160` | 通道选择 ctx.Done；保证 callback 遵守 deadline；合理缓冲或流式结果；取消时关闭 taskCh 并等待退出 | 取消任务响应时间由 callback 超时约束；避免停机/超时后遗留 goroutine 与队列阻塞 |
| P-04 | `HashLen` 与 `HashGetAll` 每次遍历整个内存缓存 key 集合，复杂度随全局 key 数增加 | `sdk/cache/memory/memory.go:121-157` | 用每个 hash 独立 map/索引，或维护 key 前缀索引；精确按 `key + ":"` 匹配 | 查询从全局 O(N) 降到目标 hash O(H) 或 O(1)；减少字符串扫描 |
| P-05 | 每个新 IP 都永久分配 limiter；key 最终 rune hash 使分片倾斜 | `pkg/ratelimit/ip/ratelimit.go:58-79,84-121` | 分片 LRU+TTL、上限和清理；修复 hash | IP churn 下内存有上限；分片均衡后减少 RWMutex 热点 |
| P-06 | Consul watch 响应体无界 `io.ReadAll`，极端/异常服务端响应可造成峰值内存；配置 map 仅浅拷贝 | `sdk/config/consul_kv_bridge.go:50-60,117-130` | 限制响应大小；深拷贝或不可变快照；为配置拉取设置最大 JSON 深度/大小 | 响应内存占用上界明确；避免并发 reload 下共享嵌套数据复制问题 |
| P-07 | TUS Created/Completed hooks 在请求 goroutine 同步发送 channel，消费者慢或未启动会阻塞上传请求 | `pkg/tus/api.go:107-124` | 定义有界异步事件队列、超时/丢弃策略和积压指标；或明确要求 consumer 并验证启动 | 隔离上传延迟与钩子消费者；consumer 故障时 API 不无限挂起 |
| P-08 | WebSocket dispatcher 向每个 bucket 同步发送 job；单个 bucket 满会卡住 dispatcher，阻塞全局广播分发 | `pkg/ws/connMgr.go:97-101` | 给 bucket 队列定义溢出策略；监控队列积压；使用有界 fan-out worker/超时；慢连接及时摘除 | 降低单 shard 阻塞对其他 bucket 的尾延迟影响；广播吞吐更可预测 |
| P-09 | WebSocket room 遍历持读锁并向所有连接发送；满队列错误未处理，消息可能静默丢失 | `pkg/ws/Room.go:63-76` | 快照连接后释放锁再发送；统计并处置慢消费者；按房间批量编码 | 降低房间成员增多时锁占用时间和尾延迟；减少不可见丢消息 |
| P-10 | 单实例下 Redis 默认 MaxActive=100；配置太低会排队超时，太高会放大 Redis/FD 压力 | `sdk/redisclient/client.go:14,51-55,72-79,83-88` | 结合并发与服务端连接上限做容量规划，监控 pool wait/hit/miss；不同 workload 分池 | 通过匹配 pool size 降低排队延迟；避免盲目增加连接导致 Redis 饱和 |

## 2. 并发与锁风险

- `pkg/puller/puller/puller.go:28-39` 的 callback 并发写共享 slice，性能问题同时是正确性问题；优先使用返回值由单 collector 合并，而非全局锁包围业务 handler。
- `pkg/ws/connection.go:222-291` 房间成员 map 的 join/leave helper 对 `conn.rooms` 读写未统一锁保护；当前 RouterHandle 对 join/leave 路由有注释掉的分支，若未来启用或被并发调用，需用 `go test -race` 验证。房间广播也应避免持锁执行外部发送。
- `pkg/ws/connMgr.go:40-58` 和 `pkg/ws/socket.go:19-32` 覆盖全局对象可能让旧 goroutine 永久等待 channel；为组件增加 `Close(ctx)` 是主要生命周期优化。
- `pkg/ws/merger.go:85-155` worker 通过 `for { select }` 常驻，无退出通道；应使用 ctx 与 WaitGroup 管理关停。

## 3. 数据库与 I/O

- `pkg/puller/cursor/mysql_repo.go:19,32` 当前查询按 vendor 读写游标，SQL 已参数化；建议对 `pull_cursor(vendor)` 建唯一索引，避免每次取游标扫描和 upsert 冲突（是否已有索引需查真实 schema，本仓库未发现迁移 DDL）。
- `pkg/puller/scheduler/scheduler.go:24-44` 以 15 分钟窗口串行逐段补拉，时间跨度很大时吞吐受单窗口耗时限制。修复窗口执行错误后，可按 vendor 与外部 API 限额受控并发，保持游标提交顺序与幂等性。
- `pkg/security/auth/verifier.go:61-63` 和 `sdk/middleware/crypto.go:31-35` 把整个 body 读入内存。除安全限制外，应对上传/大请求单独走流式处理或最大体积限制，避免重复全量复制。
- `pkg/tus/api.go:127-139` chunk 写入可受锁和存储后端影响；检查具体 datastore 的 chunk append 是否流式、文件 fsync 策略是否符合吞吐目标。本审计未测量磁盘 I/O。

## 4. 可观测性与验证建议

补充以下指标后再定量验收：puller callback 成功/失败/重试次数和窗口耗时分布；Redis pool wait；WebSocket dispatch/job/connection 队列深度、慢连接数和丢弃数；限流器 entry 数；TUS hook 队列深度；heap profile 与 GC pause。

建议基准负载：不同 IP 基数下 limiter heap；puller 1/5/20 并发和长时间范围；WebSocket 1k/10k 慢连接与 room fan-out；TUS 大文件分块上传。当前只是优化方案，不代表已验证的具体百分比。
