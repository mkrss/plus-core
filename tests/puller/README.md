# Puller 集成测试环境

该测试环境为 Puller 的 MySQL 游标仓库和 RabbitMQ 补偿消息提供真实依赖。配置定义在 `compose.yaml`，入口脚本为 `run-integration.sh`。

## 依赖与默认配置

| 服务 | 镜像 | 宿主机地址 | 测试凭据/数据库 |
|---|---|---|---|
| MySQL | `mysql:8.4` | `127.0.0.1:13306` | root / `puller-local-pass`，数据库 `plus_core_test` |
| RabbitMQ | `rabbitmq:4.1-alpine` | `127.0.0.1:15672` | puller / `puller-local-pass` |

这些凭据只用于本机临时测试容器，不得复用于部署环境。测试执行期间会创建和删除 Compose 服务及其卷；请勿在同一 Compose 项目中放置需要保留的数据。

前置条件：安装 Go（项目模块要求版本见各 `go.mod`）、Docker Engine 与 Docker Compose，并能拉取上述镜像。无需 Consul 或额外外部服务。

## 运行

从仓库根目录运行：

```sh
tests/puller/run-integration.sh
```

脚本启动并等待 MySQL、RabbitMQ 健康检查通过，设置所需 DSN，再运行 `go test -C pkg ./... -count=1 -timeout=180s`。此测试套件会运行 `pkg` 下全部测试，MySQL 与 RabbitMQ 集成用例不会因缺少环境变量而跳过。脚本退出时执行 `docker compose down -v` 清理容器和卷。

也可以用统一入口一起执行三个 Go module 的测试与 Redis Sentinel 集成：

```sh
tests/run-all-tests.sh
```

## 端口冲突

可在启动前覆盖宿主机端口：

```sh
PLUS_CORE_MYSQL_TEST_PORT=23306 PLUS_CORE_RABBITMQ_TEST_PORT=25672 tests/puller/run-integration.sh
```

端口绑定在 `127.0.0.1`。如果使用自定义端口，脚本会将对应地址写入测试 DSN/URL。Compose 网络内仍使用服务端口 `3306` 和 `5672`。

## 覆盖范围

- `pkg/puller/cursor/mysql_repo_integration_test.go`：检查游标首次插入、读取和重复写入更新。
- `pkg/puller/mq/mq_producer_integration_test.go`：发布补偿消息并由 RabbitMQ 消费端验证消息内容。

脚本每次运行均重新执行测试；`-count=1` 禁用 Go 测试缓存。
