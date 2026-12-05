# plus-core

基于 Go 的模块化服务工程，包含 Runtime/Bootstrap、Puller、Redis SDK、认证与限流、TUS 上传及 WebSocket 等模块。工作区由 `core/`、`pkg/`、`sdk/` 和 `utils/` 多个 Go module 组成。

## 快速开始

运行当前全部单元、组件与关键集成测试（需要 Go、Docker Compose 和可拉取的测试镜像）：

```sh
tests/run-all-tests.sh
```

该入口依次测试 `core`，启动 MySQL/RabbitMQ 后测试 `pkg`，再启动 Redis Sentinel 后测试 `sdk`。服务容器使用隔离的测试配置，测试结束后自动清理。环境变量、端口覆盖、依赖版本和单独运行方式见 [`tests/puller/README.md`](tests/puller/README.md)、[`tests/redis-sentinel/README.md`](tests/redis-sentinel/README.md) 及[测试清单](docs/05-testing-inventory-and-plan.md)。

## 工程文档

- [架构现状与技术债](docs/01-architecture-review.md)
- [安全审计与修复建议](docs/02-security-audit.md)
- [性能瓶颈与优化方案](docs/03-performance-optimization.md)
- [优先级工作路线图](docs/04-actionable-roadmap.md)
- [测试用例、环境与优先级](docs/05-testing-inventory-and-plan.md)
- [RabbitMQ 依赖适配与验证](docs/06-rabbitmq-go-adaptation.md)
- [分支差异与合并策略分析](docs/branch-merge-analysis.md)
