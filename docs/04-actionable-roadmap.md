# 优先级工作列表与排期建议

> 汇总 `01-architecture-review.md`、`02-security-audit.md`、`03-performance-optimization.md` 中的全部主要发现。人天为单人实现、评审与针对性验证的粗估，不含产品迁移协调和生产发布观察。

## 当前推进状态

本轮已落实 P0 的 AES-GCM 默认加密、签名请求 body 上限、解密 fail-closed；P1 的 puller 错误/并发修正、vendor 循环、WebSocket Room 消费、memory Hash/List、RC4/RSA 安全默认、TUS CORS/授权 hook、原子 replay claim、Consul 响应上限和 Redis TLS 校验；并开始 P2：限流器容量治理、memory Hash 索引、Consul 配置深拷贝。迁移兼容构造器与 TUS 授权 callback 需要应用按部署逐步接入。完整测试中仍有既存 RC4 固定密文用例失败和 puller 集成测试缺少配置文件；见交付说明。

下表中以 **已落实** 标注的任务已修改源码，仍需在目标部署配置和完整 CI 中验收；**部分落实** 表示代码侧只能提供边界能力，部署侧仍有动作。

| 优先级 | 任务编号 | 类别(架构/安全/性能) | 涉及文件/模块 | 问题描述与优化方案 | 关联文档锚点 | 预估工作量(人天) |
|---|---|---|---|---|---|---:|
| P0 | SEC-01 | 安全 | `pkg/security/aes.go`、调用方 | **已落实**：AES-GCM `v2:` 新写入，旧格式改为显式兼容解密；安排密文迁移与轮换 | [S-01](02-security-audit.md#s-01自定义-aes-like-ctr-加密缺少完整性保护) | 3–6 |
| P0 | SEC-02 | 安全 | `pkg/security/auth/verifier.go`、HTTP接入方 | **已落实**：1 MiB body 上限，读取失败或超限拒绝 | [S-03](02-security-audit.md#s-03认证签名读取请求体没有上限) | 1–2 |
| P0 | SEC-03 | 安全 | `sdk/middleware/crypto.go` | **已落实**：1 MiB 上限，解密失败返回 400 并退出 | [S-04](02-security-audit.md#s-04加密请求解密失败后仍放行) | 1–2 |
| P1 | SEC-04 | 安全 | `pkg/security/rc4.go`、使用方 | **已落实**：RC4 默认禁用，旧调用需显式兼容构造器；畸形密文增加长度/零值检查 | [S-02](02-security-audit.md#s-02rc4弱加密与畸形密文-panic) | 2–4 |
| P1 | SEC-05 | 安全 | `pkg/security/auth/verifier.go`、`pkg/security/auth/config.go` | **已落实**：验签后原子 claim，内置 cache 支持 SetIfNotExist，修正 TTL；缓存能力缺失/错误时 fail-closed | [S-09](02-security-audit.md#s-09replayip-ban缓存错误被吞且-ttl-单位可疑) | 2–3 |
| P1 | ARCH-01 | 架构 | `pkg/puller/timeslider/sliding_window.go` | **已落实**：指标错误不再覆盖业务错误，成功不重试 | [A-01](01-architecture-review.md#2-架构痛点与技术债)、[P-01](03-performance-optimization.md#1-高优先级瓶颈) | 1–2 |
| P1 | ARCH-02 | 架构 | `pkg/puller/puller/puller.go` | **已落实**：从窗口返回值单 goroutine 聚合结果 | [A-02](01-architecture-review.md#2-架构痛点与技术债)、[P-02](03-performance-optimization.md#1-高优先级瓶颈) | 1–2 |
| P1 | ARCH-03 | 架构 | `pkg/puller/service.go` | **已落实**：初始化不再在首个 vendor 提前返回 | [A-03](01-architecture-review.md#2-架构痛点与技术债) | 0.5–1 |
| P1 | ARCH-04 | 架构 | `pkg/ws/connMgr.go`、`pkg/ws/Room.go` | **已落实**：job worker 调用 bucket Room 推送（队列背压治理待做） | [A-04](01-architecture-review.md#2-架构痛点与技术债) | 2–3 |
| P1 | ARCH-05 | 架构 | `sdk/cache/memory/memory.go` | **已落实**：修复 HashGetAll panic 并实现内存 List 基本语义 | [A-05](01-architecture-review.md#2-架构痛点与技术债) | 1–3 |
| P1 | SEC-06 | 安全 | `pkg/security/rsa.go` | **已落实**：PEM nil/type 校验、默认 RSA 2048 bit、OAEP 新格式；旧格式/小 key 需显式迁移构造器 | [S-08](02-security-audit.md#s-08rsa-pem畸形输入可-panic使用-pkcs1-v1.5) | 2–4 |
| P1 | PERF-01 | 性能 | `pkg/puller/timeslider/sliding_window.go` | **部分落实**：任务生产与重试等待响应 context，成功/失败路径分离；callback 本身仍需遵守 ctx | [P-03](03-performance-optimization.md#1-高优先级瓶颈) | 2–3 |
| P1 | SEC-07 | 安全 | `pkg/tus/middleware.go` | **已落实**：TUS 配置 allowlist，空 allowlist 不回 ACAO | [S-05](02-security-audit.md#s-05tus-cors-任意-origin-反射) | 0.5–1 |
| P1 | SEC-08 | 安全 | `pkg/tus/api.go`、上传路由/PreUpload hook | **部分落实**：新增 AuthorizeUpload callback；业务需要配置 owner/tenant 校验 | [认证、越权与注入专项结论](02-security-audit.md#3-认证越权与注入专项结论) | 1–3 |
| P1 | SEC-09 | 安全 | `sdk/redisclient/client.go`、部署配置 | **已落实**：Redis client 拒绝关闭证书校验；使用自定义 CA/ServerName 配置可信证书 | [S-07](02-security-audit.md#s-07redis-tls-可选择跳过证书校验) | 0.5–1 |
| P1 | PERF-02 | 性能 | `pkg/ws/connMgr.go`、`pkg/ws/Room.go` | 为队列背压制定溢出策略；从 room map 快照后再发送，清理慢连接并记录丢弃 | [P-08](03-performance-optimization.md#1-高优先级瓶颈)、[P-09](03-performance-optimization.md#1-高优先级瓶颈) | 2–4 |
| P1 | SEC-10 | 安全 | `sdk/config/consul_kv_bridge.go` | **部分落实**：仅允许 HTTP(S)、禁自动重定向、响应体限制 4 MiB；host allowlist 仍由部署配置保证 | [S-06](02-security-audit.md#s-06consul-http-地址-ssrf-与无界响应体) | 1–2 |
| P2 | PERF-03 | 性能 | `sdk/cache/memory/memory.go` | **已落实**：HashLen/HashVals/HashGetAll 用 hash 字段索引，避免扫描全局 keys | [P-04](03-performance-optimization.md#1-高优先级瓶颈) | 1–2 |
| P2 | SEC-11 | 安全 | `pkg/ratelimit/ip/ratelimit.go`、`pkg/security/auth/verifier.go` | **部分落实**：limiter entry 增加容量/TTL 并修复 hash；代理 IP 信任链仍需部署确认 | [S-10](02-security-audit.md#s-10ip-限流状态无界增长)、[P-05](03-performance-optimization.md#1-高优先级瓶颈) | 2–3 |
| P2 | ARCH-06 | 架构 | `pkg/ws/socket.go`、`pkg/ws/connMgr.go`、`pkg/ws/merger.go` | 去除可替换全局单例，增加实例生命周期、ctx/Close/WaitGroup，修复 room worker 初始化 | [A-07](01-architecture-review.md#2-架构痛点与技术债)、[A-08](01-architecture-review.md#2-架构痛点与技术债) | 3–5 |
| P2 | PERF-04 | 性能 | `pkg/puller/scheduler/scheduler.go`、cursor schema | 评估按 vendor 受控并发补拉；确认 `pull_cursor(vendor)` 唯一索引；维持游标幂等/有序 | [数据库与 I/O](03-performance-optimization.md#3-数据库与-io) | 2–4 |
| P2 | PERF-05 | 性能 | `pkg/tus/api.go`、hooks 消费方 | Hook 通知改成有界异步策略并增加积压/失败指标 | [P-07](03-performance-optimization.md#1-高优先级瓶颈) | 1–2 |
| P2 | ARCH-07 | 架构 | `sdk/config/bootstrap.go`、`sdk/config/consul_kv_bridge.go` | **部分落实**：Consul Provider 深拷贝配置快照；Bootstrap 拆分与 watcher 健康状态待处理 | [A-09](01-architecture-review.md#2-架构痛点与技术债)、[A-10](01-architecture-review.md#2-架构痛点与技术债) | 3–5 |
| P2 | ARCH-08 | 架构 | `sdk/cache/cache.go`、Redis constructors | 明确 cache/Redis client 资源所有权，避免共享连接池被提前关闭 | [A-11](01-architecture-review.md#2-架构痛点与技术债) | 1–2 |
| P2 | PERF-06 | 性能 | `sdk/redisclient/client.go`、监控配置 | 按服务并发和 Redis 限额调优连接池，采集 pool wait/timeout 后压测 | [P-10](03-performance-optimization.md#1-高优先级瓶颈) | 1–2 |
| P2 | SCA-01 | 安全 | 根模块及 `core/pkg/sdk` Go modules、CI | 接入 govulncheck/SBOM 扫描，对可达漏洞按 advisory 修复；当前版本静态审阅不能替代 SCA | [依赖漏洞状态](02-security-audit.md#4-依赖漏洞状态) | 1–2 |
| P3 | ARCH-09 | 架构 | `README.md`、`docs/`、`utils/go.mod` | 补架构、配置、部署、安全说明；明确 utils 模块的用途或移除空壳模块 | [A-13](01-architecture-review.md#2-架构痛点与技术债) | 1–3 |
| P3 | PERF-07 | 性能 | `pkg/ws/merger.go`、`pkg/ws/statistics.go` | 按实测批量广播负载评估 merger；完善队列/延迟/丢弃指标与基准 | [P-08](03-performance-optimization.md#1-高优先级瓶颈)、[可观测性与验证建议](03-performance-optimization.md#4-可观测性与验证建议) | 2–4 |
| P3 | ARCH-10 | 架构 | `pkg/tus/api.go`、`pkg/tus/filestore/` | 梳理上传生命周期、临时文件清理与 datastore 契约，补充大文件流式验证和故障恢复文档 | [数据库与 I/O](03-performance-optimization.md#3-数据库与-io) | 2–4 |

## 执行顺序建议

1. **先止血：** SEC-01 至 SEC-03、SEC-04；限制敏感加密路径与请求体，保证解密/验签失败拒绝请求。
2. **再恢复正确性：** ARCH-01 至 ARCH-05，之后用 race 检查和缓存后端契约验证确认修复。
3. **加固边界：** SEC-05 至 SEC-10，优先确认上传授权、CORS allowlist、Consul 地址和 Redis TLS 的真实部署值。
4. **再做资源治理与性能：** PERF-01/02、SEC-11、PERF-03 至 PERF-06；以队列深度、heap、延迟分位数作验收。
5. **最后拆分与长期维护：** ARCH-06 至 ARCH-10、SCA-01、PERF-07。
