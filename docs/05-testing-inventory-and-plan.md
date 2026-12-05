# 测试清单、环境与优先级计划

## 1. 范围与现状

本清单基于当前工作区的 `core/`、`pkg/`、`sdk/`、`utils/` 及 `tests/` 目录。`docs/context.md` 是项目结构参考材料，不是对本任务的操作指令。

当前共发现 **38 个 Go 测试文件、97 个 `Test...` 函数、7 个基准测试函数**。另有 1 个可编译的使用示例 `pkg/puller/examples/main.go`，但没有 Go `Example...` 测试函数。标准测试编译会覆盖无测试函数的包，但不会自动执行普通示例函数。

本轮完成：

- 将 `pkg/puller/test/TestFullPullFlow` 从隐式依赖未配置的 MySQL 和 RabbitMQ 改为可重复的内存集成测试；验证调度器、分发器、适配器、Worker、连续时间窗口与游标推进。
- 新增 `TestPullWorkerSchedulesCompensationOnAdapterFailure`，验证适配器失败时会派发补偿任务。
- 将 `pkg/security/rc4_test.go` 的过期长密文改为短小固定向量，去除测试对线上式配置和本地 `test.json` 文件副作用的依赖。
- 新增滑动窗口边界、尾窗、重试、并发和错误聚合测试。
- 新增 MySQL 游标与 RabbitMQ 补偿消息的真实集成测试；缺少 DSN 时明确失败，不跳过。
- 新增认证签名、重放、时间戳、请求体大小及 IP 限流配额、容量、并发测试。
- 修复 MySQL 单行读取错误、RabbitMQ exchange 类型不一致，以及限流器未复制排除 IP 列表的问题。
- 为 Redis Sentinel Compose 增加可配置宿主机端口，新增统一测试入口；关键 Redis 测试缺参数时明确失败，不跳过。
- 新增 TUS HTTP 上传/鉴权/CORS 测试、WebSocket Room 成员测试和 Crypto 请求体测试。
- 扩展 Memory Cache Hash/List/计数/过期测试，并修复 Hash 字段写入使用负 TTL 导致底层立即删除的问题。
- 新增 SDK RabbitMQ 连接池配置/关闭单测、AMQP 重投标记映射单测，以及真实 broker 的并发发布、Publisher Confirm、Consumer 和 RPC 集成测试。
- 修复 SDK RabbitMQ 生命周期 Context、Publisher/RPC 缓存并发访问、RPC 配置映射、Shutdown 资源释放和 Puller Consumer Handler 注册。
- 为 Puller RabbitMQ 增加默认最大 5 次重试、指数退避、quorum retry/DLQ 队列，并验证重试耗尽及畸形消息死信路径；策略细节见 `docs/07-rabbitmq-retry-and-dlx.md`。

## 2. 测试用例完整清单

### 2.1 `core/`

| 文件 | 用例 | 类型 | 验证内容 |
|---|---|---|---|
| `core/app/ability_plugin_test.go` | `TestAbilityRegistry_RegisterAndGet`、`TestAbilityRegistry_Remove`、`TestAbilityRegistry_List`、`TestAbilityRegistry_Concurrent` | 单元 | 能力注册、读取、删除、列表和并发访问 |
| `core/app/iRuntime_test.go` | `TestRuntime_CompositeContract`、`TestPlatform_LifeCycleCall` | 组件/契约 | Runtime 组合契约与生命周期调用 |

### 2.2 `pkg/`

| 文件 | 用例 | 类型 | 验证内容 |
|---|---|---|---|
| `pkg/captcha/store_test.go` | `TestSetGet`、`TestGetClear`、`TestStore_SetGoCollect`、`TestStore_CollectNotExpire`、`TestNewCacheStore` | 单元 | 验证码存取、清理、过期回收和 Cache Store 行为 |
| `pkg/export_test.go` | `TestGetNonEmptyFields`、`TestGetTagsMap`、`TestIsSlice` | 单元 | 反射字段、标签和切片判断 |
| `pkg/openid_test.go` | `TestOpenIdWithKeyEncode`、`TestOpenIdWithKeyDecode`、`TestOpenIdEncode`、`TestOpenIdDecode` | 单元 | OpenID 编解码及带密钥路径 |
| `pkg/puller/cursor/mysql_repo_integration_test.go` | `TestMySQLCursorRepoIntegration` | MySQL 集成 | 游标插入、读取、upsert；由 `tests/puller/run-integration.sh` 提供 MySQL 服务与 DSN，不满足前置条件即失败 |
| `pkg/puller/mq/mq_producer_integration_test.go` | `TestMQProducerPublishesCompensationMessage`、`TestMQConsumerInvokesStartConsumingHandler`、`TestMQConsumerStopsAfterMaxRetriesAndPublishesToDLQ` | RabbitMQ 集成 | Producer 消息确认、业务 Handler 调用、最大重试与 DLQ 终态投递；无 URL 即失败 |
| `pkg/puller/mq/retry_test.go` | `TestRetryPolicyValidationAndDelayBounds`、`TestRetryCount` | 单元 | 默认/非法策略、指数退避区间及 AMQP 重试计数解析 |
| `pkg/puller/timeslider/sliding_window_test.go` | `TestSlidingWindowRejectsInvalidBoundsAndConfig`、`TestSlidingWindowIncludesPartialFinalWindow`、`TestSlidingWindowRetriesFailedWindow`、`TestSlidingWindowReturnsErrorAfterRetryLimit`、`TestSlidingWindowHonorsConcurrencyLimit`、`TestSlidingWindowAggregatesMultipleFailures` | 单元 | 参数边界、末窗、重试、并发上限和多错误聚合 |
| `pkg/puller/puller/puller_test.go` | `TestExecutePullTask` | 单元 | 拉取任务窗口执行与部分错误 |
| `pkg/puller/test/full_integration_test.go` | `TestFullPullFlow`、`TestPullWorkerSchedulesCompensationOnAdapterFailure` | 内存集成 | 调度、适配器分发、Worker、游标提交、失败补偿；不访问网络或数据库 |
| `pkg/ws/room_test.go` | `TestRoomJoinLeaveAndDuplicateMembership` | 单元 | 房间加入、重复加入/离开及成员计数 |
| `pkg/ws/connection_integration_test.go` | `TestWebSocketConnectionReceivesAndSendsFrame` | WebSocket 集成 | 真实 WebSocket 文本帧接收与回显 |
| `pkg/security/auth/verifier_test.go` | `TestVerifierAcceptsValidSignatureAndRestoresBody`、`TestVerifierRejectsBadSignatureAndReplay`、`TestVerifierRejectsMissingAndExpiredHeaders`、`TestVerifierRejectsBodyOverLimit`、`TestVerifierRejectsUnknownAPIKey`、`TestVerifierBansIPAfterRepeatedFailures` | 单元 | 签名、重放、时间戳、请求体限制 |
| `pkg/ratelimit/ip/ratelimit_test.go` | `TestRateLimiterAppliesPerIPQuota`、`TestRateLimiterBoundsEntriesAndCopiesExclusions`、`TestRateLimiterConcurrentAccess` | 单元 | IP 配额、容量上限、排除列表和并发访问 |
| `pkg/security/aes_test.go` | `TestEncryptAndDecrypt`、`TestDecrypt` | 单元 | AES 加解密路径 |
| `pkg/security/rc4_test.go` | `TestRc4EncryptDecrypt`、`TestRc4Decrypt`、`TestRc4EncryptAndDecrypt`、`TestRc4ClientEncryptAndDecrypt`、`TestRc4ClientDecrypt` | 单元 | RC4 兼容路径和固定客户端格式向量 |
| `pkg/security/rsa_test.go` | `TestRsaEncryptAndDecrypt` | 单元 | RSA 加解密兼容路径 |
| `pkg/tus/http_integration_test.go` | `TestTusHTTPUploadAuthorizationAndCORS` | HTTP 集成 | 预检/来源白名单、创建 Hook、未授权与授权 PATCH、HEAD offset；使用本机临时端口和临时目录 |
| `pkg/tus/filelocker/filelocker_test.go` | `TestFileLocker` | 本地资源单测 | 文件锁行为 |
| `pkg/tus/filestore/filestore_test.go` | `TestFilestore`、`TestMissingPath`、`TestNotFound`、`TestConcatUploads`、`TestDeclareLength` | 本地资源单测 | 文件存储、路径缺失、上传合并和长度声明 |
| `pkg/tus/memorylocker/memorylocker_test.go` | `TestMemoryLocker` | 单元 | 内存锁行为 |

### 2.3 `sdk/`

| 文件 | 用例 | 类型 | 验证内容 |
|---|---|---|---|
| `sdk/bucket/bucket_redis_test.go` | `TestSet`、`TestGet`、`TestHas`、`TestDel`、`TestLen` | Redis 集成 | Bucket 对 Redis 的读写、存在判断、删除和计数；由 `tests/redis-sentinel/run-integration.sh` 提供参数；缺少时失败 |
| `sdk/cache/memory/memory_test.go` | `TestMemory_Get`、`TestMemoryHashAndListOperations`、`TestMemoryAtomicClaimAndCounterExpiry` | 单元 | 读取、Hash/List、原子占位、计数和 TTL |
| `sdk/middleware/crypto_test.go` | `TestDecryptRequestRestoresPlaintextBodyAndLength` | 单元 | 解密后请求体和 Content-Length 恢复 |
| `sdk/middleware/crypto_http_test.go` | `TestDecryptRequestHTTPErrorResponses` | HTTP 集成 | nil cipher、解密失败和超限请求的 HTTP 错误响应 |
| `sdk/config/bootstrap_ability_registry_test.go` | `TestAbilityRegistry_Integration` | 组件集成 | Bootstrap 与能力注册组合 |
| `sdk/config/bootstrap_apply_reload_test.go` | `TestApplyConfigThenReload_ByWatcher`、`TestApplyConfigThenReload_BySIGHUP` | 组件集成 | 配置应用后经文件监听或 SIGHUP 重载 |
| `sdk/config/bootstrap_debounce_test.go` | `TestReload_Debounce_MergesEvents` | 单元 | 合并抖动的重载事件 |
| `sdk/config/bootstrap_reload_test.go` | `TestBootstrap_WatcherReload`、`TestBootstrap_SIGHUP_Reload`、`TestBootstrap_HotPlug_LoadUnload` | 组件集成 | Watcher、SIGHUP、热插拔生命周期 |
| `sdk/config/bootstrap_test.go` | `TestBootstrap_Lifecycle`、`TestBootstrap_InitFail`、`TestBootstrap_HealthCheck`、`TestBootstrap_RunnerAutoRestart`、`TestBootstrap_HotReloadSignal` | 组件集成 | 启停、初始化失败、健康检查、Runner 重启和热重载信号 |
| `sdk/config/consul_kv_bridge_test.go` | `TestParseConsulValue_Base64`、`TestParseConsulValue_PlainJSON` | 单元 | Consul KV Base64 与普通 JSON 解码 |
| `sdk/queue/memory/memory_test.go` | `TestMemory_Publish`、`TestMemory_Consumer` | 单元 | 内存队列发布与消费 |
| `sdk/redisclient/client_test.go` | `TestValidateConfig`、`TestNewClientRejectsMultipleDirectAddresses`、`TestNewClientUsesConfigurableActiveConnectionCap`、`TestMakeTLSConfig`、`TestValidateConfigRejectsInsecureTLS` | 单元 | Redis 配置验证、连接上限及 TLS 配置 |
| `sdk/redisclient/sentinel_integration_test.go` | `TestRedisSentinelIntegration` | Redis/Sentinel 集成 | 认证、DB 选择、缓存解析器、锁、共享 Client 生命周期和故障切换；由 `tests/redis-sentinel/run-integration.sh` 提供参数；缺少时失败 |
| `sdk/queue/rabbitmq/rabbitmq_pool_test.go` | `TestNewConnectionPoolDefaultsAndValidates`、`TestConnectionPoolRejectsCanceledContextsAndClose`、`TestConnectionPoolRejectsCanceledLifecycleContext` | 单元 | 默认连接/重连配置、非法配置、取消和关闭后拒绝获取连接 |
| `sdk/queue/rabbitmq/rabbitmq_test.go` | `TestMessageFromDeliveryDoesNotTreatDeliveryTagAsRetryCount` | 单元 | 将 AMQP `Redelivered` 映射为至少一次重投标记，不把 channel DeliveryTag 当重试次数 |
| `sdk/queue/rabbitmq/rabbitmq_integration_test.go` | `TestRabbitMQAdapterIntegration` | RabbitMQ 集成 | SDK 适配器在首个请求 Context 取消后仍可复用、并发发布、broker confirms、Consumer 收件及 RPC 请求/响应；由 Redis Sentinel Compose 同时提供 RabbitMQ 服务 |

### 2.4 基准测试

| 文件 | 基准测试 | 内容 |
|---|---|---|
| `pkg/captcha/store_test.go` | `BenchmarkSetCollect` | 验证码 Store 写入与回收 |
| `pkg/security/aes_test.go` | `BenchmarkEncrypt256`、`BenchmarkEncrypt192`、`BenchmarkEncrypt128` | 三种 AES 密钥长度的加密耗时 |
| `pkg/security/rc4_test.go` | `BenchmarkRc4Cipher_EncryptAndDecrypt`、`BenchmarkRc4EncryptAndDecrypt` | RC4 兼容加解密耗时 |
| `pkg/security/rsa_test.go` | `BenchmarkRsaEncryptAndDecrypt` | RSA 加解密耗时 |

运行基准：`go test -C pkg ./security ./captcha -run '^$' -bench .`。基准用于性能比较，不属于通过/失败用例。

### 2.5 使用示例

- `pkg/puller/examples/main.go`：`StartPuller(ctx, config)` 展示如何构造并启动 Puller。调用方负责安全加载 MySQL/RabbitMQ DSN；示例校验 context、厂商和 DSN，配置真实 MySQL 驱动，启动周期任务，并在 context 取消后关闭 Producer 与数据库。它是普通包函数，不是独立可执行程序；运行还需要部署侧提供 `pull_cursor` 表及可用 RabbitMQ。`pkg/puller/config/config.yaml` 不含示例口令。
- 全仓库没有 `func Example...` 文档示例测试。

## 3. 测试环境与运行方式

### 3.1 统一完整验证（所有关键测试必跑）

前置条件：Go 1.27.3 或兼容的新版本、Docker Compose 和可用镜像仓库。在仓库根目录运行：

```sh
tests/run-all-tests.sh
```

入口依次运行 core、启动 MySQL/RabbitMQ 并运行 pkg 全量测试、启动 Redis Sentinel 并在 Compose 网络内运行 sdk 全量测试。集成测试缺少必需变量会失败，不会标记跳过。各子脚本也可独立运行：`tests/puller/run-integration.sh`、`tests/redis-sentinel/run-integration.sh`。

`utils/go.mod` 当前没有 Go 包，故在 `utils` 执行 `go test ./...` 会返回 `no packages to test`，不是一个失败的测试用例。需要在新增包后再纳入上述验证命令。

### 3.2 Redis 与 Sentinel 集成验证

环境：Docker Compose、Redis 7.4 和 RabbitMQ 4.1 镜像。`tests/redis-sentinel/compose.yaml` 启动 RabbitMQ、一个 Redis 主节点、两个副本和三个 Sentinel；容器仅用于测试，使用一次性本地口令。按 `tests/redis-sentinel/README.md` 执行 SDK 容器化测试。容器化运行是必要的：Sentinel 会返回集群内 Redis 地址，宿主机通常无法直接路由到 Docker 私有网段。

宿主机映射端口可以通过 `PLUS_CORE_REDIS_PRIMARY_PORT`、`PLUS_CORE_REDIS_REPLICA_1_PORT`、`PLUS_CORE_REDIS_REPLICA_2_PORT`、`PLUS_CORE_REDIS_SENTINEL_1_PORT`、`PLUS_CORE_REDIS_SENTINEL_2_PORT`、`PLUS_CORE_REDIS_SENTINEL_3_PORT` 覆盖。若存在端口冲突，应先设定这些变量，再运行 Compose。测试容器内部使用 `redis-primary:6379` 和 `sentinel-{1,2,3}:26379`，不受宿主机映射端口影响。

关键测试环境变量：

| 变量 | 用途 |
|---|---|
| `PLUS_CORE_REDIS_TEST_ADDR` | 启用 Redis Bucket 集成测试 |
| `PLUS_CORE_REDIS_TEST_SENTINEL_ADDRS` | 启用 Sentinel 集成测试，并让 Bucket 测试走 Sentinel |
| `PLUS_CORE_REDIS_TEST_MASTER_NAME` | Sentinel 主节点组名，Compose 默认 `plus-core-test` |
| `PLUS_CORE_REDIS_TEST_USERNAME` / `PLUS_CORE_REDIS_TEST_PASSWORD` | Redis 数据节点认证 |
| `PLUS_CORE_REDIS_TEST_SENTINEL_USERNAME` / `PLUS_CORE_REDIS_TEST_SENTINEL_PASSWORD` | Sentinel 认证；Compose 默认只设密码 |
| `PLUS_CORE_REDIS_TEST_DB` | Redis DB 选择；集成说明使用 DB 7 |
| `PLUS_CORE_RABBITMQ_TEST_URL` | SDK RabbitMQ 适配器集成测试；Compose 内部地址由脚本传入 |

Redis/Sentinel 用例覆盖 Bucket 操作、GoFrame 与原生 Redis 缓存、Redis 锁、密码错误拒绝、逻辑 DB 隔离、共享客户端关闭语义、Sentinel 故障切换和切换后读写。

### 3.3 Puller 集成依赖

`tests/puller/compose.yaml` 启动 MySQL 8.4 和 RabbitMQ 4.1；`tests/puller/run-integration.sh` 自动提供 `PLUS_CORE_MYSQL_TEST_DSN` 和 `PLUS_CORE_RABBITMQ_TEST_URL`，执行 pkg 全量测试，清理容器和测试记录。宿主机端口可通过 `PLUS_CORE_MYSQL_TEST_PORT` 与 `PLUS_CORE_RABBITMQ_TEST_PORT` 覆盖。无需 Consul Server 或外网。

## 4. 本轮验证结果

| 命令/环境 | 结果 | 备注 |
|---|---|---|
| `tests/puller/run-integration.sh` | 通过 | MySQL 8.4 + RabbitMQ 4.1，执行 pkg 全量测试；含新增窗口、认证、限流、DB、MQ 用例 |
| `tests/redis-sentinel/run-integration.sh` | 通过 | Redis 7.4 + 三 Sentinel + RabbitMQ 4.1，SDK 全量测试及 RabbitMQ 并发集成 `-race` |
| SDK RabbitMQ adapter tests | 通过 | 连接池单测、AMQP 重投标记映射、真实 RabbitMQ 并发发布/确认/消费/RPC |
| `go test -C core ./...` | 通过 | 本地单元/组件测试 |
| `tests/run-all-tests.sh` | 通过 | core + pkg 全量 + sdk 全量；关键服务测试均执行 |
| 新增 TUS/WS/Cache/Middleware 定向测试 | 通过 | TUS HTTP、Room、Crypto body、Memory Cache Hash/List/counter/TTL |
| `go test -C utils ./...` | 无包 | `utils` 模块当前没有 Go 源码包 |

宿主机直接访问 Docker Sentinel 的首次尝试失败，因为 Sentinel 将容器私网地址返回给宿主机客户端。最终验证按文档改为在 Compose 网络内运行测试容器，测试全部通过；没有停止或改动工作区原有 Redis 服务。

## 5. 优先级工作计划

| 优先级 | 编号 | 工作项 | 涉及模块 | 验收标准 | 估算 |
|---|---|---|---|---|---:|
| P0 | T-001 | 当前无已确认的测试阻断项 | — | 三个有包模块的默认测试和 Redis Sentinel 集成均可通过 | — |
| 完成 | T-002 | 滑动窗口边界、尾窗、重试、并发和错误聚合测试 | `pkg/puller/timeslider/` | 新增 6 项单测通过 | 完成 |
| 完成 | T-003 | MySQL 游标与 RabbitMQ Producer 真实集成 | `pkg/puller/cursor/`、`pkg/puller/mq/`、`tests/puller/` | Compose 自动启动，upsert 与消息投递验证通过 | 完成 |
| 完成 | T-004 | 认证验证器与 IP 限流安全测试 | `pkg/security/auth/`、`pkg/ratelimit/ip/` | 签名/重放/时间戳/大小限制、配额/容量/并发测试通过 | 完成 |
| 完成 | T-005 | TUS HTTP API 测试，覆盖 CORS、鉴权 Hook 与上传流程 | `pkg/tus/` | 本机临时 HTTP 服务验证创建、预检、拒绝/授权上传与 HEAD | 完成 |
| 完成 | T-006 | WebSocket 帧与 SDK Crypto 中间件错误路径测试 | `pkg/ws/`、`sdk/middleware/` | Room 成员、WebSocket 帧收发、解密请求体及 nil cipher/无效密文/超限 HTTP 响应通过 | 完成 |
| 完成 | T-007 | Memory Cache Hash/List/过期/计数覆盖 | `sdk/cache/memory/` | Hash、List、占位、计数与 TTL 用例通过；修复负 TTL 删除字段缺陷 | 完成 |
| 完成 | T-008 | 整理 Puller 配置示例并明确资源生命周期 | `pkg/puller/examples/`、`pkg/puller/config/` | 显式注入配置、真实 MySQL 驱动、取消时关闭连接，示例配置无占位密码 | 完成 |
| 完成 | T-009 | 确认空 `utils` 模块的处理策略 | `utils/`、`go.work` | 暂保留模块骨架；没有 Go 包时不将其加入统一测试入口，首次添加实际包时再纳入全量验证 | 完成 |

T-002 至 T-009 已完成并由统一测试入口或对应定向测试验证。`utils` 当前保留模块骨架，因无 Go 包暂不作为测试目标；新增实际包后再纳入统一入口。
