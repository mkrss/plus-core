# 安全漏洞与合规隐患排查报告

> 审计范围：当前工作区 `main` 分支静态审计。风险等级表示代码层面风险与触发条件的综合判断；没有确认部署暴露面时标为“条件风险”。未执行完整 SCA/govulncheck，因此不把依赖版本宣称为无漏洞或已受影响。

## 1. 发现摘要

### 本轮修复进展

本报告的问题描述记录审计基线；本轮代码变更后，状态如下：

- **已修复（默认安全路径）**：S-01（AES-GCM `v2:` 新格式；旧格式需显式 legacy 构造器）、S-02（RC4 操作默认禁用；迁移构造器仍保留）、S-03（签名 body 限制 1 MiB）、S-04（解密失败拒绝请求）、S-05（TUS Origin allowlist，默认不开放 CORS）、S-08（RSA-OAEP `rsa2:` 新格式、PEM 校验、默认至少 2048 bit）、S-09（先验签再原子 replay claim，内置缓存实现支持原子占位并修正 TTL 单位）。
- **部分加固**：S-06 已限制 Consul 响应体为 4 MiB 并禁用自动重定向；Consul 地址仍须由可信配置控制。上传授权 callback 已提供，但业务必须配置 owner/tenant 校验。
- **已修复**：S-07（Redis client 校验拒绝 `TLSSkipVerify` 与自定义 `InsecureSkipVerify`）。S-10 已落实有界 entry、idle TTL 和均匀 FNV 分片；还需核对反向代理来源 IP 的部署信任设置。

旧 AES/RSA/RC4 格式的兼容构造器会继续接受未认证或弱算法输入，仅限迁移。AES/RSA 新格式使用 SHA-256 对配置 key 做固定长度派生；配置值仍必须是高熵随机 secret，不能把普通口令当作 key。新请求/数据应使用默认构造器和新版密文格式；迁移完成后删除兼容构造器调用。

| ID | 风险 | 项目 |
|---|---|---|
| S-01 | 高 | 自定义 AES-like CTR 加密无认证、nonce 使用 `math/rand` 且基于时间 |
| S-02 | 高 | RC4 已过时且无认证，客户端解密短输入可 panic |
| S-03 | 高 | 签名认证请求体无大小限制，可能导致内存 DoS |
| S-04 | 高 | 请求解密 middleware 失败时 fail-open，后续 handler 仍继续 |
| S-05 | 中 | TUS CORS 反射任意 Origin，允许不受信任站点跨域读取上传资源 |
| S-06 | 中 | Consul Bridge 地址可配置任意 URL 且响应体无界；配置被低信任者控制时构成 SSRF/内存 DoS |
| S-07 | 中 | Redis `TLSSkipVerify` 可关闭证书校验，需禁止生产环境误配 |
| S-08 | 中 | RSA PEM 解析缺少 nil/类型检查；畸形 key 可导致 panic；使用 PKCS#1 v1.5 加密 |
| S-09 | 中 | 认证 replay/IP-ban 依赖缓存的错误被忽略，时长单位转换疑似错用，防护可能失效 |
| S-10 | 中 | IP 限流 map 不淘汰，公网高基数 IP 可造成内存增长并削弱抗 DoS 能力 |

未在代码库中确认：字符串拼接式 SQL 执行、shell 命令执行、明显的反序列化 gadget、明文硬编码生产密钥。SQL 游标查询使用参数占位符（`pkg/puller/cursor/mysql_repo.go:19,32`）。

## 2. 逐项分析与修复示例

### S-01：自定义 AES-like CTR 加密缺少完整性保护

- **风险等级：高（若用于敏感请求/响应则应按高危处理）**
- **涉及文件：** `pkg/security/aes.go:86-156`，nonce 生成在 100–123 行；密钥派生在 91–99 行。
- **漏洞成因：** 代码自实现 AES 轮函数和 CTR 风格流加密；nonce 使用 `math/rand` 和时间拼成（103–107 行），不具备密码学随机性/严格唯一性保证。密文无 MAC/认证标签，CTR 可被位翻转篡改；key 仅取字符串前若干字符，未使用标准 KDF。`DefaultAesKey` 为空字符串（13 行），虽然构造函数接收 key，但调用方若误用默认值会出现空密钥派生。
- **修复方案：** 淘汰兼容旧格式后切到标准库 AES-GCM；密钥应从密钥管理服务注入，或对口令用 Argon2id/scrypt 加盐派生。密文格式至少包含版本、nonce、ciphertext。示例（要求调用方提供 32 字节随机 key）：

```go
func EncryptGCM(key, plaintext []byte) ([]byte, error) {
    block, err := aes.NewCipher(key)
    if err != nil { return nil, err }
    aead, err := cipher.NewGCM(block)
    if err != nil { return nil, err }
    nonce := make([]byte, aead.NonceSize())
    if _, err := io.ReadFull(rand.Reader, nonce); err != nil { return nil, err }
    return append(nonce, aead.Seal(nil, nonce, plaintext, nil)...), nil
}
```

### S-02：RC4 弱加密与畸形密文 panic

- **风险等级：高（低成本解密/篡改风险；若处理外部输入则中危以上）**
- **涉及文件：** `pkg/security/rc4.go:13-17,34-62,104-145`。
- **漏洞成因：** RC4 已不适用于新系统，且此实现没有完整性认证；默认 key 为空（14 行）。`Rc4ClientDecrypt` 直接访问 `src[i+4]` 且后续切片 `src[20:]`（134–143 行），base64 合法但长度不足 20 字节时会 panic；`% s` 在 s 为 0 时也会 panic（136 行）。
- **修复方案：** 禁止新数据使用 RC4，改用 AES-GCM；旧数据仅在隔离迁移程序中解密。输入至少先校验最小长度，仍需恢复旧格式时：

```go
if len(src) < 20 { return "", ErrMalformedCiphertext }
for i := 0; i < 16; i++ {
    s := src[i+4]
    if s == 0 { return "", ErrMalformedCiphertext }
    key[i] = (s ^ salt) % s
}
```

该长度检查只能避免 panic，不会修复 RC4 的密码学弱点。

### S-03：认证签名读取请求体没有上限

- **风险等级：高（公网接口可被内存耗尽）**
- **涉及文件：** `pkg/security/auth/verifier.go:31-63`。
- **漏洞成因：** `io.ReadAll(r.Body)` 将任意大小请求体全部加载内存；同时忽略读取错误。并发大请求会按请求数放大内存使用，且读取失败后可能以不完整 body 继续验签。
- **修复方案：** 配置明确最大 body，使用 `http.MaxBytesReader` 或 LimitReader 并在溢出/读取错误时拒绝请求：

```go
const maxSignedBody = 1 << 20
body, err := io.ReadAll(io.LimitReader(r.Body, maxSignedBody+1))
if err != nil || len(body) > maxSignedBody { return ErrInvalidRequestBody }
r.Body = io.NopCloser(bytes.NewReader(body))
```

若使用框架提供的 MaxBytesReader，可按当前 GoFrame Response Writer 类型适配；关键要求是读取上限和读取错误必须 fail closed。

### S-04：加密请求解密失败后仍放行

- **风险等级：高（若作为 API 输入保护，属于 fail-open）**
- **涉及文件：** `sdk/middleware/crypto.go:25-45`。
- **漏洞成因：** 第 31 行无界读取请求体；第 37–40 行解密错误仅记录日志，不终止请求也不清空/拒绝原始密文，后续业务 handler 仍可能执行。该中间件本身没有错误返回值或响应状态设置，无法可靠实现拒绝。
- **修复方案：** 改为可中断请求的 middleware 契约：限流读取、解密失败立即返回 400/401 并结束链路；不得将错误密文交给业务层。

```go
plain, err := c.Cipher.Decrypt(ciphertext)
if err != nil {
    r.Response.WriteStatus(http.StatusBadRequest)
    r.Response.WriteJson(g.Map{"error": "invalid encrypted payload"})
    r.Exit()
    return
}
```

同时移除原始密文/明文日志，避免后续调试误记录敏感数据。

### S-05：TUS CORS 任意 Origin 反射

- **风险等级：中（若端点接受 cookie/凭证且有用户隔离则可升高）**
- **涉及文件：** `pkg/tus/middleware.go:29-52`。
- **漏洞成因：** 对任意非空 `Origin` 原样设置 `Access-Control-Allow-Origin`（31–32 行），未做 allowlist。该代码未设置 `Allow-Credentials`，因此不能直接断定 cookie 凭证泄露；但跨域站点仍可读取允许匿名访问的响应/上传元数据，扩展攻击面。
- **修复方案：** 配置明确的 origin allowlist，拒绝未知 origin；若需凭证，必须精确 origin 匹配并设置 `Vary: Origin`，不能用 `*`。

```go
if allowedOrigins[origin] {
    header.Set("Access-Control-Allow-Origin", origin)
    header.Add("Vary", "Origin")
} else {
    header.Del("Access-Control-Allow-Origin")
}
```

### S-06：Consul HTTP 地址 SSRF 与无界响应体

- **风险等级：中，条件风险**
- **涉及文件：** `sdk/config/consul_kv_bridge.go:36-46,95-130`。
- **漏洞成因：** `addr` 被直接用来构造 HTTP endpoint，且没有 scheme/host allowlist；如该配置能由不可信主体修改，Watcher 可访问 loopback、云元数据或内网地址。成功和错误响应均 `io.ReadAll` 无大小上限（118、123 行）。如果 addr 仅由可信运维配置固定为 Consul，这一 SSRF 触发条件不成立。
- **修复方案：** 构造时校验仅允许 HTTPS（或明确允许的受信任内网地址）；限制重定向、响应大小，验证响应状态。

```go
u, err := url.Parse(addr)
if err != nil || u.Scheme != "https" || !allowedConsulHosts[u.Host] {
    return nil, ErrInvalidConsulEndpoint
}
client := &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error {
    return http.ErrUseLastResponse
}}
limited := io.LimitReader(resp.Body, maxConsulResponse+1)
```

### S-07：Redis TLS 可选择跳过证书校验

- **风险等级：中（配置依赖）**
- **涉及文件：** `sdk/redisclient/client.go:136-147`，配置来自 `config.RedisOptions`。
- **漏洞成因：** `TLSSkipVerify` 为 true 时显式将 `InsecureSkipVerify` 置 true（144–146 行），允许中间人伪造 Redis 服务端身份。代码没有强制生产环境禁用该开关。
- **修复方案：** 生产配置校验拒绝 `TLSSkipVerify=true`；使用自定义 CA pool 和正确 ServerName。示例：

```go
if cfg.Environment == "production" && cfg.TLSSkipVerify {
    return nil, errors.New("Redis TLS certificate verification cannot be disabled in production")
}
```

### S-08：RSA PEM 畸形输入可 panic，使用 PKCS#1 v1.5

- **风险等级：中**
- **涉及文件：** `pkg/security/rsa.go:41-59,80-113`。
- **漏洞成因：** `pem.Decode` 结果未检查 nil，立即访问 `block.Bytes`（47–48、54–55 行）；公钥强制类型断言也可 panic（52 行）。加密/解密使用 PKCS#1 v1.5（86、106 行），且没有密文块长度校验，畸形配置/输入可能导致 panic 或不安全协议使用。
- **修复方案：** 解析时检查 block 与类型断言、限制 RSA 最低位数；新协议优先 RSA-OAEP 或使用混合加密（RSA-OAEP 封装随机 AES-GCM key）。

```go
block, _ := pem.Decode(pemBytes)
if block == nil { return nil, ErrInvalidPEM }
keyAny, err := x509.ParsePKIXPublicKey(block.Bytes)
if err != nil { return nil, err }
pub, ok := keyAny.(*rsa.PublicKey)
if !ok || pub.N.BitLen() < 2048 { return nil, ErrInvalidRSAKey }
```

### S-09：Replay/IP ban 缓存错误被吞且 TTL 单位可疑

- **风险等级：中**
- **涉及文件：** `pkg/security/auth/verifier.go:77-83,119-145`；配置 `pkg/security/auth/config.go:11-26`。
- **漏洞成因：** replay 检查发生在签名校验之前（77–83 行），未验证签名的请求可写入缓存 replay key；缓存读写错误全部忽略（122、126、133–138、143 行），`Get` 结果可能为 nil 后调用 `.Int()`/`.String()`。此外 `int(v.config.ReplayTTL)`、`int(v.config.BanDuration)` 传给 cache Set，而 memory backend `sdk/cache/memory/memory.go:47-53` 把 int 解释为秒；若配置字段为 `time.Duration`（通常以纳秒表示），过期值将错位。结果可能是重放防护被绕过、异常 ban TTL 或 panic。实际 TTL 语义需对照 cache 接口和配置调用方确认。
- **修复方案：** 先验证 HMAC，再用原子 `SetNX` 记录 replay key；缓存故障采取 fail-closed 或明确降级策略；统一 API 使用 `time.Duration`，不做隐式整数转换。

```go
if !v.strategy.Verify(signingString, secret, sig) { return ErrSignatureMismatch }
added, err := replayStore.SetNX(ctx, replayKey, 1, v.config.ReplayTTL)
if err != nil || !added { return ErrReplayAttack }
```

### S-10：IP 限流状态无界增长

- **风险等级：中（服务公网暴露时）**
- **涉及文件：** `pkg/ratelimit/ip/ratelimit.go:58-79,84-121`。
- **漏洞成因：** 每个新 IP 新建 limiter 并存入 map，无过期/容量上限；`hashIndex` 只取最后一个 rune（117–119 行），分片效果退化，锁竞争增加。伪造来源地址是否可控还取决于代理信任配置。
- **修复方案：** 使用带 TTL 与容量上限的 LRU/分片缓存；校验可信代理链后的客户端 IP；修正 hash 累积计算并限制配置参数。

```go
h := fnv.New32a()
_, _ = h.Write([]byte(key))
index := int(h.Sum32() % uint32(len(i.ips)))
```

## 3. 认证、越权与注入专项结论

- **IDOR/权限校验：** 本仓库提供基础能力库而非完整业务 API，无法从此仓库确认每个业务资源的 owner/tenant 检查是否存在。TUS 上传 ID 的授权需由上层路由/PreUpload hook 明确实施；`pkg/tus/api.go:155-185` 根据路径 ID 直接取上传对象，没有内建用户归属校验。
- **Token/Session：** 未发现统一 session 管理模块；HMAC verifier 负责签名校验。`pkg/security/auth/verifier.go` 的 replay/IP-ban 缺陷见 S-09。
- **SQL 注入：** 检查到的 SQL 使用参数化占位符；未确认注入点。继续审查业务应用传入的 SQL 构造。
- **XSS：** 本仓库没有前端渲染层，无法评估业务 UI；Go API 应使用 JSON content type，上传文件下载须对 MIME/Content-Disposition 做安全处理。
- **命令注入/危险反序列化：** 静态搜索业务 Go 文件未发现 `exec.Command`；JSON 反序列化使用标准 `encoding/json`，未确认任意类型反序列化 gadget。
- **硬编码秘密/日志：** `DefaultAesKey`/`DefaultRC4Key` 声明为空，不是硬编码生产密钥，但调用方配置缺失时不能静默降级。当前认证日志只打印失败原因与 traceID（`verifier.go:113-116`），未见明确打印 secret；应保持该约束。

## 4. 依赖漏洞状态

本次静态读取 `go.mod`，没有运行完整 `govulncheck`/SBOM 扫描。模块版本随时间变化，不能仅凭版本号推断安全状态。建议在 CI 对 `go.work` 中各模块运行 `govulncheck ./...` 并将结果与可达调用链一起评估。公开数据库可从 [Go Vulnerability Database](https://vuln.go.dev/) 和 [OSV](https://osv.dev/) 查询；本次搜索结果未能建立当前依赖版本与可利用漏洞的可靠匹配，不据此列出未经核实的 CVE。
