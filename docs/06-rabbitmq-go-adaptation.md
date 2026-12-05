# `rabbitmq-go` 版本适配与验证

## 1. 版本结论

核查日期：2026-12-05。`go list -m -json github.com/mkrss/rabbitmq-go@latest` 和 `@main` 均解析为 `v1.0.18`，上游提交为 `0d97a1ebd6700e0d8cdac39893c85fa42ad524ee`。`core/go.mod`、`pkg/go.mod`、`sdk/go.mod` 都固定在 `v1.0.18`，与当日上游最新标签一致；依赖声明要求 Go 1.27.3，工程 `go.work` 也是 Go 1.27.3。

源码调用的 `NewConn`、`NewPublisher`、`NewConsumer`、`NewRpcClient`、`PublishWithContext`、`Run` 和 `Close` API 与 v1.0.18 匹配。`go test -C sdk ./queue/rabbitmq` 可编译该适配包；具体运行验证由第 4 节的集成入口执行。无需为追版本升级依赖，主要工作是修正工程适配层的生命周期、并发和可靠性语义。

## 2. 本轮修复

| 优先级 | 位置 | 修复与验证 |
|---|---|---|
| P1 | `sdk/queue/rabbitmq/rabbitmq_pool.go` | 连接使用 `NewRabbitMQ` 服务 Context 创建，不再被首个请求 Context 取消；`maxConnections=0` 默认 1，`reconnectInterval=0` 默认 5 秒，负数、空 URL、nil Context 和 nil Logger 提前报错；连接池关闭后拒绝新连接。 |
| P1 | `sdk/queue/rabbitmq/rabbitmq.go` | Publisher 与 RPC Client 缓存访问受同一把锁保护；请求 Context 只作用于单次 Publish/RPC，长生命周期客户端使用服务 Context；新增活动操作计数，Shutdown 阻止新请求并等待在途请求完成。 |
| P1 | `sdk/queue/rabbitmq/rabbitmq.go` | Publisher 默认启用 broker confirm，Publish 等待 ACK/NACK；注册 mandatory return 通知用于记录不可路由消息；Consumer 回调使用局部错误变量，避免并发 Handler 数据竞争。 |
| P1 | `sdk/queue/rabbitmq/rabbitmq.go`、`core/queue/client_rabbitmq_options.go` | RPC 的 Queue、Consumer、Exchange、Publish 配置整体映射到 v1.0.18 `ClientOptions`；默认启用 RPC publisher confirm；Shutdown 关闭 RPC Client。保持上游生成独立 reply queue，不用业务 routing key 覆盖它。 |
| P2 | `sdk/queue/rabbitmq/rabbitmq.go` | 修正重投计数映射：AMQP 的 `DeliveryTag` 是 channel 序号，不是重试次数；仅在 `Redelivered` 为真时设最小重投标记。 |
| P1 | `pkg/puller/mq/consumer.go` | 实际业务 Handler 在 `NewConsumer` 创建时注册。此前只传给 `Run` 的 Handler 不会替换上游 Consumer 的回调，消息会走空回调并 ACK；现在端到端验证业务 Handler 收到补偿消息。非法 JSON 采用 `NackDiscard`，不再反复投递；`Run` 错误向调用方返回，不再 `log.Fatal` 终止进程。 |
| P1 | `pkg/puller/mq/mq_producer.go` | 使用 `PublishWithDeferredConfirmWithContext` 并等待 broker ACK；publisher 初始化失败时关闭已创建连接。 |

## 3. 剩余风险与后续项

- **P1：mandatory Return 仍是异步通知。** SDK 适配器注册回调并记录不可路由消息，但 `Publish` 的同步返回值反映 broker confirm，不保证路由成功。若业务要求调用方同步获知“没有队列匹配 routing key”，需扩展队列接口以回传 Return 结果，或提供显式的异步错误/监控接口。不要把 Publisher Confirm 等同于消费者已处理。
- **Puller 业务消费重试已补齐。** `pkg/puller/mq` 使用有界重试（默认 5 次）和终态 DLX；重发经 Publisher Confirm 后才 ACK 原投递。详见 [07-rabbitmq-retry-and-dlx.md](07-rabbitmq-retry-and-dlx.md)。SDK 通用 `sdk/queue/rabbitmq` 仍由调用方通过 Broker 队列策略定义重试/DLX，不能把 Puller 的业务策略默认为全局 SDK 策略。
- **P2：连接池是共享 `Conn` 的有界集合，不是按 channel/请求占用量调度的池。** v1.0.18 的 `Conn` 本身用于多个 Publisher/Consumer 共享。当前集合支持配置多连接并轮询，默认一条连接；若配置大于 1，应先用真实并发压测确认确有收益。
- **P2：SDK Adapter 集成目前覆盖关键 happy path 和并发路径，未模拟 broker 断线重连、返回 NACK、不可路由 Return 以及 handler 失败后的 DLX 流程。** 这些场景应在定义重试/回传接口后补充。

## 4. 测试环境与验证

`sdk/queue/rabbitmq/rabbitmq_pool_test.go` 覆盖默认值、配置边界、操作/生命周期 Context 取消和关闭；`rabbitmq_test.go` 覆盖 DeliveryTag/Redelivered 语义；`rabbitmq_integration_test.go` 使用真实 RabbitMQ 验证服务级连接生命周期、32 路并发发布、消费投递、Publisher Confirm、RPC 请求/响应和 Shutdown。

`pkg/puller/mq/mq_producer_integration_test.go` 额外验证 Puller Producer 确认消息、`MQConsumer.StartConsuming` 调用业务 Handler，以及 Handler 连续失败达到上限后消息进入 DLQ。

在仓库根目录运行：

```sh
tests/puller/run-integration.sh
tests/redis-sentinel/run-integration.sh
```

第二个 Compose 环境除了 Redis/Sentinel，也启动 RabbitMQ 并设置 `PLUS_CORE_RABBITMQ_TEST_URL`，因此 SDK 全量测试不会跳过 RabbitMQ 集成用例；随后会以 `-race` 重跑并发 adapter 集成测试。完整验证入口为 `tests/run-all-tests.sh`。本轮已验证 Puller 集成脚本和 Redis Sentinel + RabbitMQ SDK 全量脚本通过。
