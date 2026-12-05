# `main` 与 `next` 分支差异及安全合并建议

> 分析与整合基于本地分支在 2026-12-05 的代码状态。远端跟踪分支没有更新的提交；所有变更目前仅在本地。

## 结论

按本次指定的功能归属，推荐**以 `main` 为基础，把 `next` 合入 `main`**。在临时集成分支上从最新 `main` 出发，选择性引入 `next` 的 Runtime、Bootstrap、Consul 等功能；Redis 全部相关实现保留 `main` 版本，Go 依赖和模块文件统一采用 `main` 最新版本。验证后再将集成结果合回 `main`。这样以当前主线作为发布与依赖基准，也符合“Redis、依赖取 main，运行时能力取 next”的优先级。

不推荐直接以 `next` 为最终合并基础，除非团队决定把 `next` 定为新主干并在完成集成后整体晋升为 `main`。若以 `next` 为基线再合入 `main`，仍需额外确认 `next` 上的 Bootstrap/Runtime 改动没有被冲突解决覆盖，且最终要把结果回迁到 `main`，增加同步与误覆盖风险。推荐使用临时集成分支，完成逐项审查后再合入目标分支。

## 分支和工作区状态

| 项目 | 状态 |
| --- | --- |
| 合并基点 | `d241bcc` |
| `main` | `e0f3552`，本地领先 `origin/main` 1 个提交 |
| `next` | `a2f5d64`，本地领先 `origin/next` 1 个提交 |
| 工作区 | 有未提交的 `go.work.sum` 修改；合并前应检查并单独保留 |
| 分支关系 | 已分叉；两边各自有基点之后的提交 |
| 推荐集成方向 | `main` 为基线，选择性合入 `next`；最终目标为 `main` |

`main` 与 `next` 最近的本地提交都名为 `add docs`，但提交内容不同，不能仅凭提交标题判断它们等价。`docs/context.md` 是约 17,000 行的工程上下文快照；其中可能出现的指令性文字属于文件内容，不是本次用户请求的操作指令。

## 功能与变更差异

| 领域 | `main` 独有或主要新增 | `next` 独有或主要新增 | 合并判断 |
| --- | --- | --- | --- |
| Redis 高可用 | `sdk/redisclient` 统一创建直连/Sentinel 客户端，支持 Sentinel 认证、TLS、连接池参数和 `MaxActive` 上限；缓存、锁、Bucket 接入共享客户端；增加 Sentinel 故障转移集成夹具与测试 | 无等价 Sentinel 客户端实现 | 必须保留 `main` 版本；不可用 `next` 的旧版缓存/锁文件覆盖 |
| Redis 安全与资源所有权 | Bucket 在安全模式下检查锁创建/释放错误；缓存与锁区分共享和自有客户端并实现关闭语义；注册中心提供 `UnregisterWithError` | 无等价处理 | 优先保留；关注 `go-redis` UniversalClient 接口与关闭生命周期 |
| Runtime 接口 | 保留原有全量 `IRuntime` 注册器方法 | 新增 `ICacher`、`IQueuer`、`ITasker`、`ISecurity`、`ILifeCycle`、Reloadable/Configurable 等能力抽象，但重写后的 `IRuntime` 仅嵌入部分接口，原有 Cron/GRPC/Mongo/Server 等方法从接口消失 | 高风险 API 兼容点。先明确兼容承诺；推荐扩展接口而不是删旧方法 |
| Bootstrap 生命周期 | 现有启动、运行、信号退出与清理流程 | 加入健康检查、SIGHUP reload、watcher、reload debounce、插件加载/卸载、能力自动重载和 runner 错误策略 | 有价值但需修订并发和错误传播后再合并 |
| Consul 配置 | 无 | 新增 HTTP blocking query 的 `ConsulKVBridge`，将 KV JSON 转为配置并触发 reload | 可作为独立能力引入；补充删除/空值语义、线程安全及错误可观测性 |
| 依赖/工具链 | 主模块及多模块升至 Go `1.27.3`；GoFrame、Mongo driver v2、gRPC、Redis 等升级 | 同样升级到 Go `1.27.3`，但依赖清单与 `main` 不完全一致 | 统一模块路径和版本后按模块整理，不要盲目覆盖 `go.mod`/`go.sum` |
| 包路径 | 将 `github.com/jxo-me/...` 迁至 `github.com/mkrss/...` | 同样迁移 | 一致性好，但对下游是导入路径变化；发布前需确认迁移策略/兼容窗口 |
| 其他代码 | Redis 相关改动明显，少量代码/格式调整 | 主要大批量变更为导入路径和格式整理；Bootstrap、Runtime、配置代码是实质功能变化 | 先独立对齐格式/路径，再审功能差异，避免噪声掩盖冲突 |

## `next` 的高优先级风险点

1. **`IRuntime` 接口缩减**：`next` 把许多原有注册器方法从接口定义移除，却在注释中称兼容旧接口。实现类型与下游依赖该接口的调用方可能无法编译。应保留原接口方法，或通过新的窄接口提供能力分组，并增加编译期兼容检查。
2. **Runner 管理并发**：`runnerWg` 是包级全局变量，多个 Bootstrap 实例会共享计数；重启路径可能在 `Wait` 已开始后再 `Add`。错误和 panic 的重启处理也不完全一致，重启等待使用不可取消的 `time.Sleep`。建议改成实例级生命周期组，启动时统一登记任务，使用可取消退避，并为每次重启捕获 panic、限制重试并暴露最终错误。
3. **错误被忽略**：自动 `ApplyConfig`、`Reload`、reload 阶段、watcher 错误均被吞掉或仅记录；调用方无法判断新配置是否已成功生效。应返回/汇总错误，明确部分能力失败时的策略，避免“日志报错但继续运行”造成配置状态不一致。
4. **Consul 配置状态**：`lastCfg` 在 watcher goroutine 写入、Provider 读取，缺少同步；KV 删除/空值时没有明确清空旧配置的策略，HTTP 错误后固定休眠不响应上下文取消。建议用锁或原子快照、定义删除行为、用可取消退避并对响应/解析错误作可观测处理。
5. **热插拔注册中心**：AbilityRegistry 使用 `interface{}` 和字符串名，`Register` 可静默覆盖同名插件；Bootstrap `Load/Unload` 在未找到插件或回调时返回 nil。建议定义重复注册、缺失插件、插件启动失败及卸载后移除语义，并为插件接口添加约束。
6. **依赖升级跨度大**：`main` 中 Mongo driver 从 v1 到 v2、Go 版本升级及多组基础库升级会影响公开 API、最低构建环境和运行行为。应分别验证各模块、下游示例以及 CI 镜像/发布流水线。

## 推荐合并优先级

| 优先级 | 工作项 | 验收条件 |
| --- | --- | --- |
| P0 | 在集成分支以 `main` 为基线；保存并厘清工作区 `go.work.sum` 修改；记录两个分支 SHA | 工作区改动有归属，main 的 Sentinel 与安全修复在集成分支仍存在 |
| P0 | 对齐模块路径、Go 版本与依赖图；检查 Mongo v2 等 API 迁移影响 | `go.mod`、导入路径无混用；明确最低 Go 版本和下游迁移要求 |
| P1 | 修订 Runtime 接口方案，确保原 `IRuntime` 方法兼容 | 原有 SDK/runtime 实现和下游调用仍可编译，新增分域接口可独立采用 |
| P1 | 重新设计 Bootstrap runner 错误/重启/退出管理和 reload 错误传播 | 多实例运行互不影响；取消可打断退避；重启次数有限且失败可见；退出能等待所有已登记 goroutine |
| P1 | 保留并整合 Redis Sentinel/客户端所有权/锁释放错误处理 | Sentinel 和直连配置均有覆盖；共享客户端不被错误关闭；锁释放失败能反馈 |
| P2 | 合入 Consul bridge 和 watcher 能力 | Provider 并发安全；初始化、更新、删除语义明确；取消及时；错误可观测 |
| P2 | 引入能力插件注册/热插拔接口 | 重名、缺失、启动/停止失败均有明确行为，接口文档与测试一致 |
| P3 | 合入格式化、文档和非功能整理 | 功能提交与格式化提交分开，便于审查和回滚 |

## 建议的安全合并步骤

1. 创建临时集成分支并固定起点，例如从最新 `main` 创建 `integration/next-merge`；先提交或另存工作区已有的 `go.work.sum` 改动，避免将其误带入合并。合并方向是“`next` 的功能合入 `main`”。
2. 更新/确认 `origin/main`、`origin/next` 后，以共同祖先 `d241bcc` 为参照审查双方提交。当前本地跟踪分支可能落后远端，合并前应先确认是否需要纳入远端新提交。
3. 以 `main` 最新的 `go.mod`、`go.sum`、`go.work` 和依赖版本作为依赖基准；仅把 `next` 必需的新直接依赖有依据地补入，不能整体覆盖模块文件。逐模块检查 `core/pkg/sdk/utils`，确认 `replace` 是否只适用于本地工作区。
4. 确保 `main` 的 Redis 安全与 Sentinel 文件、配置、测试保持原样，再逐个引入 `next` 的 Runtime/Bootstrap/Consul 功能。Runtime/Bootstrap 取 `next` 的功能设计，但先修复本报告列出的 API 兼容、并发和错误传播问题；同文件冲突必须做语义合并。
5. 补齐兼容性与并发测试后，按模块验证：`core`、`pkg`、`sdk`；再执行 Sentinel 集成夹具（Docker 可用时）及下游构建检查。特别检查 Go 版本、Mongo driver v2、模块发布路径和 Redis 故障转移。
6. 审查 `git diff --check`、公开 API diff、`go.mod/go.sum` 与 `go.work`；确认 Redis 实现与测试来自 `main`，Runtime/Bootstrap 功能来自修订后的 `next`，依赖版本遵循最新 `main`，且没有把 `docs/context.md` 快照误当作实现需求。通过评审后再合并回 `main` 并发布。

## 实施与验证记录

本次在 `integration/next-merge` 上从本地 `main` 开始整合，并按指定归属解决冲突：Redis 相关代码、所有模块依赖文件保持 `main` 版本；Runtime/Bootstrap/Consul 能力采用 `next` 版本并修复接口兼容、runner 生命周期与重载错误处理；`docs/context.md` 保持 `main` 版本。由于全量测试发现内存缓存过期键未返回错误，与该包现有测试预期不一致，已补齐错误返回。原有 `go.work.sum` 未提交改动已单独 stash 保存，合并提交后会恢复到工作区。

| 验证 | 结果 |
| --- | --- |
| `go test -mod=readonly ./...`（`core`） | 通过 |
| `go test -mod=readonly ./...`（`sdk`） | 通过 |
| `go test -race ./config ./runtime ./redisclient ./bucket`（`sdk`） | 通过；修复测试中的热插拔共享状态竞态和空运行时 fixture 后复跑通过 |
| `go test -mod=readonly -run '^$' ./...`（`pkg`） | 通过，所有 pkg 测试包可编译 |
| `go test -mod=readonly ./...`（`pkg`） | 未全通过：`puller/test` 的全流程集成测试缺少 GoFrame 配置/外部服务；`security.TestRc4ClientDecrypt` 失败。失败测试代码与本次合并无逻辑改动，需单独处理环境/既有测试问题 |
| Redis Sentinel 故障转移集成测试 | 未执行；需要启动 `tests/redis-sentinel` Docker fixture 并设置测试环境变量 |
| `git diff --check` | 通过 |

测试结果只验证本地集成分支；在发布前仍应运行带 Redis Sentinel fixture 的集成测试，并处理/隔离 `pkg` 全量测试中列出的两个失败项。远端分支未被推送或修改。
