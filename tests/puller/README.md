# Puller 集成测试环境

该测试环境为 Puller 的 MySQL 游标仓库和 RabbitMQ 补偿消息提供真实依赖。配置定义在 `compose.yaml`，入口脚本为 `run-integration.sh`。

## 依赖与默认配置

| 服务 | 镜像 | 宿主机地址 | 测试凭据/数据库 |
|---|---|---|---|
| MySQL | `mysql:8.4` | `127.0.0.1:23306` | root / `puller-local-pass`，数据库 `plus_core_test` |
| RabbitMQ | `rabbitmq:4.4-management-alpine` | `127.0.0.1:25672` | puller / `puller-local-pass` |

这些凭据只用于本机临时测试容器，不得复用于部署环境。测试使用按运行进程 ID 生成的独立 Compose 项目名，退出时只删除该项目服务；测试未声明持久卷。broker 默认队列类型特意设为 Classic，用于验证业务代码显式声明 Quorum，而不是依赖 broker 默认值。

前置条件：安装 Go（项目模块要求版本见各 `go.mod`）、Docker Engine 与 Docker Compose，并能拉取上述镜像。无需 Consul 或额外外部服务。

## 运行

从仓库根目录运行：

```sh
tests/puller/run-integration.sh
```

脚本启动并等待 MySQL、RabbitMQ 健康检查通过，运行 `pkg` 下的 MySQL/RabbitMQ 集成测试，再运行 RabbitMQ SDK 发布、RPC、重连用例。最后通过 `rabbitmqctl` 检查隔离 vhost 内全部持久队列均为 Quorum；退出时仅停止和删除本次独立项目容器。

也可以用统一入口一起执行三个 Go module 的测试与 Redis Sentinel 集成：

```sh
tests/run-all-tests.sh
```

## 端口冲突

可在启动前覆盖宿主机端口：

```sh
PLUS_CORE_MYSQL_TEST_PORT=23306 PLUS_CORE_RABBITMQ_TEST_PORT=25672 PLUS_CORE_RABBITMQ_MANAGEMENT_TEST_PORT=25673 tests/puller/run-integration.sh
```

端口绑定在 `127.0.0.1`。如果使用自定义端口，脚本会将对应地址写入测试 DSN/URL。Compose 网络内仍使用服务端口 `3306` 和 `5672`。

## 覆盖范围

- `pkg/puller/cursor/mysql_repo_integration_test.go`：检查游标首次插入、读取和重复写入更新。
- `pkg/puller/mq/mq_producer_integration_test.go`：发布补偿消息、验证 handler 有界重试、DLQ header 和坏消息入 DLQ。
- `sdk/queue/rabbitmq/rabbitmq_integration_test.go`、`rabbitmq_reconnect_integration_test.go`：验证 SDK 发布、RPC 和临时网络中断后的连接/consumer 恢复。
- 脚本结束时检查持久队列类型，确保业务测试队列和共享 retry/DLQ 队列显式使用 Quorum。

脚本每次运行均重新执行测试；`-count=1` 禁用 Go 测试缓存。
