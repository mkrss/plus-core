# Puller RabbitMQ 最大重试与 DLX 策略

## 目标和语义

Puller 补偿消费采用**有界业务重试 + 终态死信 + 至少一次投递**。业务 Handler 的失败最多重试 5 次（连同首投最多执行 6 次），超出后进入 DLQ；无法解析的 JSON 和非法重试计数也直接进入 DLQ。初次投递成功则 ACK。

重新发布的消息使用 Publisher Confirm，只有 Broker 确认重试消息或死信消息后，才 ACK 当前投递。若重发未确认、NACK 或调用 Context 取消，当前投递返回 `NackRequeue`，确保不会因重发失败而主动丢弃原消息。此语义允许重复投递（例如 Broker 已接收重发，但 ACK 原消息前进程退出），所以 Handler 必须以业务 ID/幂等键实现幂等。

## 默认值和配置

`pkg/puller/mq/retry.go` 定义策略与默认值：

| 配置 | 默认值 | 说明 |
| --- | ---: | --- |
| `MaxRetries` | 5 | 首次执行之外的最大重试次数；设为 0 表示不重试，首次失败即进入 DLQ |
| `InitialDelay` | 1 秒 | 首次重试退避基数 |
| `MaxDelay` | 30 秒 | 指数退避上限 |
| 退避 | 等比例抖动的指数退避 | 每次延迟在理论退避值的 50% 至 100% 间随机；用于分散故障恢复后的重试洪峰 |

已有调用 `NewMQConsumer(ctx, url, queue, vendors)` 自动使用上述默认值。需要自定义时调用 `NewMQConsumerWithRetryPolicy(ctx, url, queue, vendors, RetryPolicy{...})`。构造时会拒绝负 `MaxRetries`、小于 1ms 的 `InitialDelay` 或小于初始值的 `MaxDelay`。

消息通过 AMQP Header `x-plus-core-retry-count` 记录已安排的重试次数，`x-plus-core-failure-reason` 记录失败类别：`handler_error`、`invalid_json`、`invalid_retry_count`、`retry_limit_exceeded`。不应由业务生产者设置/篡改这些内部头；异常类型或负数计数会被送入 DLQ。

## Broker 拓扑

拓扑在 `pkg/puller/mq/consumer.go:declareRetryTopology` 声明，处理逻辑见同文件 `StartConsuming`、`republishForRetry`、`republishToDeadLetter`：

```mermaid
flowchart LR
    P[补偿 Producer] --> M[现有 topic exchange\npuller.compensate.topic]
    M --> Q[业务消费队列]
    Q -->|Handler 失败且未耗尽| RP[Confirm 发布\npuller.compensate.retry]
    RP --> RQ[持久 quorum retry queue\n单消息 TTL]
    RQ -->|TTL 到期；at-least-once dead lettering| M
    Q -->|耗尽 / 非法消息；Confirm 发布| DX[持久 topic DLX\npuller.compensate.dlx]
    DX --> DQ[持久 quorum DLQ\npuller.compensate.dlq]
```

重试/死信 Exchange 和 Queue 使用 durable；Retry 与 DLQ 队列使用 quorum。Retry 队列设 `x-dead-letter-strategy=at-least-once` 和 `x-overflow=reject-publish`，使 TTL 到期转发依赖 quorum 队列的至少一次死信传递能力。部署 RabbitMQ 需支持 quorum queue 的 at-least-once dead lettering（RabbitMQ 3.10+；生产建议使用当前受支持版本）。主业务 Exchange `puller.compensate.topic` 仍按当前 Producer 的非 durable 设置声明，避免与已有生产拓扑不一致；升级主 Exchange 耐久性应作为单独拓扑迁移进行。

拓扑名称固定且共享：`puller.compensate.retry`、`puller.compensate.retry.queue`、`puller.compensate.dlx`、`puller.compensate.dlq`。所有应用实例的队列参数和 RabbitMQ vhost 必须一致。现有同名队列若是 classic 类型或参数不同，RabbitMQ 会因 inequivalent declaration 拒绝启动；切换队列类型前应先在维护窗口迁移/清空旧队列，不能直接覆盖声明。

## 运维和业务约定

- 监控 retry queue/DLQ 的 ready/unacked 数量、Handler 失败率、DLQ 入队速率和消费积压；应为 DLQ 建立告警及人工检查/重放流程。
- DLQ 保留原始 Body、Routing Key 和消息属性，并补充重试计数及失败原因。当前策略不自动重放 DLQ，避免 poison message 形成循环。
- 当前采用一个 retry queue，并对每条消息设置 TTL。RabbitMQ 按队列头部处理过期消息，较长 TTL 的消息可能延迟后续较短 TTL 消息；因此延迟是下限而非严格准点。若需要严格延迟或很大规模的延迟分布，应改为多个固定 TTL 队列/分级重试拓扑或经运维评审启用延迟消息插件。
- `MaxRetries` 只限制业务 Handler 失败；Broker 不可用、发布无法确认时返回 `NackRequeue`，消息会留在原队列等待基础设施恢复。需配合 Broker 告警、消费速率控制和 Handler 超时，避免长时间故障时的重投压力。
- Handler 失败只写日志，不写消息正文；应使用 `routing_key` 和错误信息做排障，避免把敏感业务载荷放入日志。

## 测试

- `pkg/puller/mq/retry_test.go` 覆盖策略校验、退避上下限和重试头类型/非法值。
- `pkg/puller/mq/mq_producer_integration_test.go:TestMQConsumerStopsAfterMaxRetriesAndPublishesToDLQ` 使用真实 RabbitMQ 验证 2 次重试后（总 Handler 调用 3 次）进入 DLQ，并校验 `retry_limit_exceeded` 原因/计数；同时发送畸形 JSON，确认直接进入 DLQ 且不调用业务 Handler。
- 在仓库根目录运行 `tests/puller/run-integration.sh`，脚本会启动 RabbitMQ 与 MySQL 并运行 `pkg` 全部测试。
