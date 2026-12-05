Project Path: plus-core

Source Tree:

```txt
plus-core
├── README.md
├── core
│   ├── app
│   │   ├── ability_plugin.go
│   │   ├── ability_plugin_test.go
│   │   ├── iRuntime.go
│   │   └── iRuntime_test.go
│   ├── boot
│   │   └── iBoot.go
│   ├── bucket
│   │   └── bucket.go
│   ├── cache
│   │   └── iCache.go
│   ├── cron
│   │   └── iCron.go
│   ├── go.mod
│   ├── locker
│   │   └── iLocker.go
│   ├── logger
│   │   └── iLogger.go
│   ├── message
│   │   └── IMessage.go
│   ├── queue
│   │   ├── client.go
│   │   ├── client_rabbitmq_options.go
│   │   ├── consumer.go
│   │   ├── consumer_rabbitmq_options.go
│   │   ├── consumer_rocketmq_options.go
│   │   ├── iQueue.go
│   │   ├── producer.go
│   │   ├── producer_rabbitmq_options.go
│   │   └── producer_rocketmq_options.go
│   ├── registry
│   │   └── iRegistry.go
│   ├── send
│   │   └── iSend.go
│   └── task
│       ├── task.go
│       ├── task_memory.go
│       ├── task_nsq.go
│       ├── task_rabbitmq.go
│       ├── task_rocketmq.go
│       └── task_service.go
├── docs
├── go.mod
├── pkg
│   ├── bucket.go
│   ├── captcha
│   │   ├── captcha.go
│   │   ├── store.go
│   │   └── store_test.go
│   ├── db.go
│   ├── export.go
│   ├── export_test.go
│   ├── file.go
│   ├── go.mod
│   ├── goauth
│   │   └── goauth.go
│   ├── int.go
│   ├── ip.go
│   ├── openid.go
│   ├── openid_test.go
│   ├── otp
│   │   └── auth.go
│   ├── puller
│   │   ├── adapter
│   │   │   ├── adapter.go
│   │   │   └── test_adapter.go
│   │   ├── config
│   │   │   ├── config.go
│   │   │   └── config.yaml
│   │   ├── cursor
│   │   │   ├── cursor_repo.go
│   │   │   ├── mysql_repo.go
│   │   │   └── mysql_repo.sql
│   │   ├── dispatcher
│   │   │   └── dispatcher.go
│   │   ├── examples
│   │   │   └── main.go
│   │   ├── logger
│   │   │   └── logx.go
│   │   ├── metrics
│   │   │   └── metric.go
│   │   ├── model
│   │   │   ├── message.go
│   │   │   └── window_task.go
│   │   ├── mq
│   │   │   ├── consumer.go
│   │   │   ├── mq_producer.go
│   │   │   └── producer.go
│   │   ├── puller
│   │   │   ├── puller.go
│   │   │   ├── puller_test.go
│   │   │   └── types.go
│   │   ├── scheduler
│   │   │   └── scheduler.go
│   │   ├── service.go
│   │   ├── test
│   │   │   └── full_integration_test.go
│   │   ├── timeslider
│   │   │   └── sliding_window.go
│   │   └── worker
│   │       └── worker.go
│   ├── ratelimit
│   │   └── ip
│   │       └── ratelimit.go
│   ├── response
│   │   └── response.go
│   ├── security
│   │   ├── aes.go
│   │   ├── aes_test.go
│   │   ├── auth
│   │   │   ├── config.go
│   │   │   ├── errors.go
│   │   │   └── verifier.go
│   │   ├── rc4.go
│   │   ├── rc4_test.go
│   │   ├── rsa.go
│   │   ├── rsa_test.go
│   │   ├── sha512.go
│   │   ├── strategy_hmac.go
│   │   ├── type.go
│   │   └── util.go
│   ├── tus
│   │   ├── api.go
│   │   ├── body_reader.go
│   │   ├── common.go
│   │   ├── composer.go
│   │   ├── config.go
│   │   ├── datastore.go
│   │   ├── errors.go
│   │   ├── filelocker
│   │   │   ├── filelocker.go
│   │   │   └── filelocker_test.go
│   │   ├── filestore
│   │   │   ├── filestore.go
│   │   │   └── filestore_test.go
│   │   ├── hooks.go
│   │   ├── http.go
│   │   ├── log.go
│   │   ├── memorylocker
│   │   │   ├── memorylocker.go
│   │   │   └── memorylocker_test.go
│   │   ├── metrics.go
│   │   ├── middleware.go
│   │   ├── response.go
│   │   ├── tus.go
│   │   └── uid
│   │       └── uid.go
│   └── ws
│       ├── Room.go
│       ├── api.go
│       ├── bucket.go
│       ├── codes.go
│       ├── config.go
│       ├── connMgr.go
│       ├── connection.go
│       ├── errors.go
│       ├── merger.go
│       ├── protocol.go
│       ├── socket.go
│       ├── statistics.go
│       └── types.go
├── sdk
│   ├── application.go
│   ├── bucket
│   │   ├── bucket_memory.go
│   │   ├── bucket_redis.go
│   │   └── bucket_redis_test.go
│   ├── cache
│   │   ├── cache.go
│   │   ├── gredis
│   │   │   └── gredis.go
│   │   ├── memory
│   │   │   ├── memory.go
│   │   │   └── memory_test.go
│   │   └── redis
│   │       └── redis.go
│   ├── config
│   │   ├── README.md
│   │   ├── bootstrap.go
│   │   ├── bootstrap_ability_registry_test.go
│   │   ├── bootstrap_apply_reload_test.go
│   │   ├── bootstrap_debounce_test.go
│   │   ├── bootstrap_reload_test.go
│   │   ├── bootstrap_test.go
│   │   ├── common.go
│   │   ├── config.go
│   │   ├── consul_kv_bridge.go
│   │   ├── consul_kv_bridge_test.go
│   │   ├── models.go
│   │   └── parsing
│   │       ├── cache.go
│   │       ├── locker.go
│   │       └── queue.go
│   ├── cron
│   │   └── crontab.go
│   ├── errors
│   │   ├── api_error.go
│   │   └── code
│   │       ├── code.go
│   │       └── code_api.go
│   ├── go.mod
│   ├── locker
│   │   ├── locker.go
│   │   └── redis
│   │       └── redis.go
│   ├── message
│   │   └── message.go
│   ├── middleware
│   │   ├── crypto.go
│   │   ├── language.go
│   │   ├── ratelimit.go
│   │   └── response.go
│   ├── queue
│   │   ├── memory
│   │   │   ├── memory.go
│   │   │   └── memory_test.go
│   │   ├── nsq
│   │   │   └── nsq.go
│   │   ├── queue.go
│   │   ├── rabbitmq
│   │   │   ├── rabbitmq.go
│   │   │   └── rabbitmq_pool.go
│   │   └── rocketmq
│   │       ├── rocketmq.go
│   │       └── rocketmq_log.go
│   ├── registry
│   │   ├── registry.go
│   │   ├── registry_arpc.go
│   │   ├── registry_bot.go
│   │   ├── registry_cache.go
│   │   ├── registry_casbin.go
│   │   ├── registry_config.go
│   │   ├── registry_crontab.go
│   │   ├── registry_grpc.go
│   │   ├── registry_grpc_conn.go
│   │   ├── registry_jwt.go
│   │   ├── registry_language.go
│   │   ├── registry_locker.go
│   │   ├── registry_memory_service.go
│   │   ├── registry_metrics.go
│   │   ├── registry_mongo.go
│   │   ├── registry_multi_send.go
│   │   ├── registry_queue.go
│   │   ├── registry_rabbitmq_service.go
│   │   ├── registry_riak.go
│   │   ├── registry_rocketmq_service.go
│   │   ├── registry_server.go
│   │   ├── registry_state.go
│   │   ├── registry_task_service.go
│   │   ├── registry_tus_uploader.go
│   │   ├── registry_verify.go
│   │   └── registry_websocket.go
│   ├── runtime
│   │   └── application.go
│   ├── send
│   │   ├── send_message.go
│   │   ├── send_multi.go
│   │   └── telegram
│   │       ├── config.go
│   │       └── telegram.go
│   └── task
│       ├── memory
│       │   └── memory.go
│       ├── nsq
│       │   └── nsq.go
│       ├── rabbitmq
│       │   └── rabbitmq.go
│       ├── rocketmq
│       │   └── rocketmq.go
│       └── task.go
└── utils
    └── go.mod

```

`README.md`:

```md
# plus-core

```
`core/app/ability_plugin.go`:

```go
package app

import (
	"sync"
)

// 能力插件注册中心
// 支持能力注册、动态发现、热卸载

type AbilityRegistry struct {
	mu      sync.RWMutex
	plugins map[string]interface{}
}

func NewAbilityRegistry() *AbilityRegistry {
	return &AbilityRegistry{plugins: make(map[string]interface{})}
}

func (a *AbilityRegistry) Register(name string, plugin interface{}) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.plugins[name] = plugin
}

func (a *AbilityRegistry) Get(name string) (interface{}, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	v, ok := a.plugins[name]
	return v, ok
}

func (a *AbilityRegistry) Remove(name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.plugins, name)
}

func (a *AbilityRegistry) List() []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	names := make([]string, 0, len(a.plugins))
	for k := range a.plugins {
		names = append(names, k)
	}
	return names
}

```
`core/app/ability_plugin_test.go`:

```go
package app

import (
	"sync"
	"testing"
)

func TestAbilityRegistry_RegisterAndGet(t *testing.T) {
	r := NewAbilityRegistry()
	r.Register("a", 1)
	if x, ok := r.Get("a"); !ok || x != 1 {
		t.Fatalf("get failed: %v", x)
	}
}

func TestAbilityRegistry_Remove(t *testing.T) {
	r := NewAbilityRegistry()
	r.Register("k", "v")
	r.Remove("k")
	if _, ok := r.Get("k"); ok {
		t.Fatal("expect removed")
	}
}

func TestAbilityRegistry_List(t *testing.T) {
	r := NewAbilityRegistry()
	for i := 0; i < 10; i++ {
		r.Register(string('a'+i), i)
	}
	names := r.List()
	if len(names) != 10 {
		t.Fatal("list length")
	}
}

func TestAbilityRegistry_Concurrent(t *testing.T) {
	r := NewAbilityRegistry()
	wg := sync.WaitGroup{}
	for i := 0; i < 100; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.Register(string('x'+(i%20)), i)
			_, _ = r.Get(string('x' + (i % 20)))
			r.List()
		}()
	}
	wg.Wait()
}

```
`core/app/iRuntime.go`:

```go
package app

import (
	"context"

	jwt "github.com/gogf/gf-jwt/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/mkrss/plus-core/core/v2/cache"
	messageLib "github.com/mkrss/plus-core/core/v2/message"
	"github.com/mkrss/plus-core/core/v2/queue"
	reg "github.com/mkrss/plus-core/core/v2/registry"
	"github.com/mkrss/plus-core/core/v2/task"
	"github.com/mkrss/plus-core/pkg/v2/security/auth"
)

// ICacher    - 缓存能力运行时接口，聚合所有cache类型自动注册/热加载。
// IQueuer    - 消息队列能力接口，统一多种MQ注册与操作。
// ITasker    - 任务调度/处理能力抽象
// ISecurity  - 认证、校验相关接口。
// ILifeCycle - 生命周期批量管理。
// IPlatformRuntime - 能力总线聚合生命周期治理，可用于企业级平台统一控制。

// ICacher 包含所有缓存能力的动态注册和获取接口。
type ICacher interface {
	// CacheRegistry 返回缓存注册中心（支持多种类型cache能力的动态按需获取与注入）。
	CacheRegistry() reg.IRegistry[cache.ICache]
}

// IQueuer 消息队列注册统一接口。
type IQueuer interface {
	// QueueRegistry 提供所有队列能力的总注册接口。
	QueueRegistry() reg.IRegistry[queue.IQueue]
}

// ITasker 任务能力（含内存、各种调度服务）统一管理抽象接口。
type ITasker interface {
	// MemoryTaskRegister 返回内存任务服务注册。
	MemoryTaskRegister() reg.IRegistry[task.MemoryService]
	// TaskRegister 通用任务调度注册。
	TaskRegister() reg.IRegistry[task.TasksService]
}

// ISecurity 聚合认证、鉴权、校验注册能力。
type ISecurity interface {
	// JwtRegister JWT鉴权注册中心。
	JwtRegister() reg.IRegistry[*jwt.GfJWTMiddleware]
	// VerifyRegistry 签名/校验器注册。
	VerifyRegistry() reg.IRegistry[*auth.Verifier]
}

// ILifeCycle 支持批量能力的启动/停/健康批量管理。
type ILifeCycle interface {
	// StartAll 启动全部注册能力
	StartAll() error
	// StopAll 停止全部模块
	StopAll() error
	// CheckHealth 健康检查，包括自愈恢复探测。
	CheckHealth() error
}

// IPlatformRuntime 总线接口+生命周期能力。
type IPlatformRuntime interface {
	IRuntime
	ILifeCycle
}

// Reloadable 能力可选接口：用于在配置变更时执行热重载
// 实现方应保证幂等与线程安全

type Reloadable interface {
	Reload(ctx context.Context) error
}

// Configurable 能力可选接口：用于在配置变更时接收新配置
// 建议与 Reload 结合，先 ApplyConfig 再 Reload 生效

type Configurable interface {
	ApplyConfig(cfg interface{}) error
}

// 企业统一能力总线（分域能力接口聚合）
//
//go:generate go doc -all
type IRuntime interface {
	ICacher
	IQueuer
	ITasker
	ISecurity
	// ... other domain interfaces ...
	// 兼容原接口，便于平滑迁移
	Lang(ctx context.Context, langKey string) string
	Config(ctx context.Context, key string) *gvar.Var
	GetQueueMessage(id, routingKey string, value map[string]interface{}) (messageLib.IMessage, error)
}

```
`core/app/iRuntime_test.go`:

```go
package app

import (
	"context"
	"testing"

	jwt "github.com/gogf/gf-jwt/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/mkrss/plus-core/core/v2/cache"
	messageLib "github.com/mkrss/plus-core/core/v2/message"
	"github.com/mkrss/plus-core/core/v2/queue"
	registry "github.com/mkrss/plus-core/core/v2/registry"
	"github.com/mkrss/plus-core/core/v2/task"
	"github.com/mkrss/plus-core/pkg/v2/security/auth"
)

type mockCacheReg struct {
	data map[string]cache.ICache
}

func (m *mockCacheReg) Register(name string, v cache.ICache) error {
	if m.data == nil {
		m.data = make(map[string]cache.ICache)
	}
	m.data[name] = v
	return nil
}
func (m *mockCacheReg) Get(name string) cache.ICache    { return m.data[name] }
func (m *mockCacheReg) GetAll() map[string]cache.ICache { return m.data }
func (m *mockCacheReg) Unregister(name string)          { delete(m.data, name) }
func (m *mockCacheReg) IsRegistered(name string) bool   { _, ok := m.data[name]; return ok }

type mockQueueReg struct {
	data map[string]queue.IQueue
}

func (m *mockQueueReg) Register(name string, v queue.IQueue) error {
	if m.data == nil {
		m.data = make(map[string]queue.IQueue)
	}
	m.data[name] = v
	return nil
}
func (m *mockQueueReg) Get(name string) queue.IQueue    { return m.data[name] }
func (m *mockQueueReg) GetAll() map[string]queue.IQueue { return m.data }
func (m *mockQueueReg) Unregister(name string)          { delete(m.data, name) }
func (m *mockQueueReg) IsRegistered(name string) bool   { _, ok := m.data[name]; return ok }

type mockTaskReg struct {
	data map[string]task.TasksService
}

func (m *mockTaskReg) Register(name string, v task.TasksService) error {
	if m.data == nil {
		m.data = make(map[string]task.TasksService)
	}
	m.data[name] = v
	return nil
}
func (m *mockTaskReg) Get(name string) task.TasksService    { return m.data[name] }
func (m *mockTaskReg) GetAll() map[string]task.TasksService { return m.data }
func (m *mockTaskReg) Unregister(name string)               { delete(m.data, name) }
func (m *mockTaskReg) IsRegistered(name string) bool        { _, ok := m.data[name]; return ok }

type mockMemoryTaskReg struct {
	data map[string]task.MemoryService
}

func (m *mockMemoryTaskReg) Register(name string, v task.MemoryService) error {
	if m.data == nil {
		m.data = make(map[string]task.MemoryService)
	}
	m.data[name] = v
	return nil
}
func (m *mockMemoryTaskReg) Get(name string) task.MemoryService    { return m.data[name] }
func (m *mockMemoryTaskReg) GetAll() map[string]task.MemoryService { return m.data }
func (m *mockMemoryTaskReg) Unregister(name string)                { delete(m.data, name) }
func (m *mockMemoryTaskReg) IsRegistered(name string) bool         { _, ok := m.data[name]; return ok }

type mockJwtReg struct {
	data map[string]*jwt.GfJWTMiddleware
}

func (m *mockJwtReg) Register(name string, v *jwt.GfJWTMiddleware) error {
	if m.data == nil {
		m.data = make(map[string]*jwt.GfJWTMiddleware)
	}
	m.data[name] = v
	return nil
}
func (m *mockJwtReg) Get(name string) *jwt.GfJWTMiddleware    { return m.data[name] }
func (m *mockJwtReg) GetAll() map[string]*jwt.GfJWTMiddleware { return m.data }
func (m *mockJwtReg) Unregister(name string)                  { delete(m.data, name) }
func (m *mockJwtReg) IsRegistered(name string) bool           { _, ok := m.data[name]; return ok }

type mockVerifierReg struct {
	data map[string]*auth.Verifier
}

func (m *mockVerifierReg) Register(name string, v *auth.Verifier) error {
	if m.data == nil {
		m.data = make(map[string]*auth.Verifier)
	}
	m.data[name] = v
	return nil
}
func (m *mockVerifierReg) Get(name string) *auth.Verifier    { return m.data[name] }
func (m *mockVerifierReg) GetAll() map[string]*auth.Verifier { return m.data }
func (m *mockVerifierReg) Unregister(name string)            { delete(m.data, name) }
func (m *mockVerifierReg) IsRegistered(name string) bool     { _, ok := m.data[name]; return ok }

// mock实现
type demoRuntime struct{}

func (d *demoRuntime) CacheRegistry() registry.IRegistry[cache.ICache] {
	return &mockCacheReg{make(map[string]cache.ICache)}
}
func (d *demoRuntime) QueueRegistry() registry.IRegistry[queue.IQueue] {
	return &mockQueueReg{make(map[string]queue.IQueue)}
}
func (d *demoRuntime) MemoryTaskRegister() registry.IRegistry[task.MemoryService] {
	return &mockMemoryTaskReg{make(map[string]task.MemoryService)}
}
func (d *demoRuntime) TaskRegister() registry.IRegistry[task.TasksService] {
	return &mockTaskReg{make(map[string]task.TasksService)}
}
func (d *demoRuntime) JwtRegister() registry.IRegistry[*jwt.GfJWTMiddleware] {
	return &mockJwtReg{make(map[string]*jwt.GfJWTMiddleware)}
}
func (d *demoRuntime) VerifyRegistry() registry.IRegistry[*auth.Verifier] {
	return &mockVerifierReg{make(map[string]*auth.Verifier)}
}
func (d *demoRuntime) Lang(ctx context.Context, lang string) string     { return "zh" }
func (d *demoRuntime) Config(ctx context.Context, key string) *gvar.Var { return nil }
func (d *demoRuntime) GetQueueMessage(id, routingKey string, v map[string]interface{}) (messageLib.IMessage, error) {
	return nil, nil
}

// 生命周期能力mock
func (d *demoRuntime) StartAll() error    { return nil }
func (d *demoRuntime) StopAll() error     { return nil }
func (d *demoRuntime) CheckHealth() error { return nil }

func TestRuntime_CompositeContract(t *testing.T) {
	var _ ICacher = &demoRuntime{}
	var _ IQueuer = &demoRuntime{}
	var _ ITasker = &demoRuntime{}
	var _ ISecurity = &demoRuntime{}
	var _ ILifeCycle = &demoRuntime{}
	var _ IRuntime = &demoRuntime{}
	var _ IPlatformRuntime = &demoRuntime{}
}

func TestPlatform_LifeCycleCall(t *testing.T) {
	d := &demoRuntime{}
	if err := d.StartAll(); err != nil {
		t.Fatal("start fail")
	}
	if err := d.CheckHealth(); err != nil {
		t.Fatal("health fail")
	}
	if err := d.StopAll(); err != nil {
		t.Fatal("stop fail")
	}
}

```
`core/boot/iBoot.go`:

```go
package boot

import (
	"context"
	"github.com/mkrss/plus-core/core/v2/app"
	"github.com/mkrss/plus-core/core/v2/queue"
)

type BootFunc func(ctx context.Context, app app.IRuntime) error

type Initialize interface {
	String() string
	Init(ctx context.Context, app app.IRuntime) error
}

type QueueInitialize interface {
	Initialize
	GetQueue(ctx context.Context) (map[string]queue.IQueue, error)
}

type IBootstrap interface {
	Before(before ...BootFunc) IBootstrap
	Process(boots ...Initialize) IBootstrap
	After(after ...BootFunc) IBootstrap
	Runner(runs ...BootFunc) IBootstrap
	Run() error
}

```
`core/bucket/bucket.go`:

```go
package bucket

import "context"

type IBucketStore interface {
	Set(ctx context.Context, key string, value string) (int64, error)
	Get(ctx context.Context, key string) (string, error)
	Len(ctx context.Context) (int64, error)
	Has(ctx context.Context, key string) (bool, error)
	Del(ctx context.Context, key string) (int64, error)
	All(ctx context.Context) (map[string]string, error)
}

type IState interface {
	Set(ctx context.Context, id int64, item map[string]any) error
	Get(ctx context.Context, id int64) (map[string]any, error)
	Del(ctx context.Context, id int64) error
	Update(ctx context.Context, id int64, key string, val any) (bool, error)
	UpdateMap(ctx context.Context, id int64, data map[string]any) (map[string]any, error)
	Total(ctx context.Context) (int64, error)
	Has(ctx context.Context, id int64) (bool, error)
	All(ctx context.Context) (map[string]string, error)
	AllKeys(ctx context.Context) ([]int64, error)
}

```
`core/cache/iCache.go`:

```go
package cache

import (
	"context"
	"github.com/gogf/gf/v2/container/gvar"
	"time"
)

type ICache interface {
	String() string
	Get(ctx context.Context, key string) (*gvar.Var, error)
	Set(ctx context.Context, key string, val interface{}, expire int) error
	Del(ctx context.Context, key string) error
	HashGet(ctx context.Context, hk, key string) (*gvar.Var, error)
	HashDel(ctx context.Context, hk, key string) error
	HashSet(ctx context.Context, key string, fields map[string]interface{}) (int64, error)
	HashVals(ctx context.Context, key string) (gvar.Vars, error)
	HashLen(ctx context.Context, key string) (int64, error)
	HashGetAll(ctx context.Context, key string) (*gvar.Var, error)
	HashMSet(ctx context.Context, key string, fields map[string]interface{}) error
	HashMGet(ctx context.Context, key string, fields ...string) (gvar.Vars, error)
	ListLPush(ctx context.Context, key string, values ...interface{}) (int64, error)
	ListRange(ctx context.Context, key string, start, stop int64) (gvar.Vars, error)
	ListRPop(ctx context.Context, key string, count ...int) (*gvar.Var, error)
	Increase(ctx context.Context, key string) (int64, error)
	Decrease(ctx context.Context, key string) (int64, error)
	Expire(ctx context.Context, key string, dur time.Duration) error
}

```
`core/cron/iCron.go`:

```go
package cron

import (
	"context"
	"github.com/gogf/gf/v2/os/gcron"
)

type Job interface {
	GetSpec() *JobSpec
	Handle(ctx context.Context)
}

type JobSpec struct {
	Name    string
	Pattern string
}

type ICron interface {
	String() string
	GetCron() *gcron.Cron
	GetRawJobs() []Job
	GetWorkers() map[string]*gcron.Entry

	Start(context.Context)
	AddJobs(...Job) ICron
	GetJobs() []*gcron.Entry
	StartJob(context.Context, string) bool
	StopJob(context.Context, string) bool
	Stop(context.Context)
}

```
`core/go.mod`:

```mod
module github.com/mkrss/plus-core/core/v2

go 1.27.3

replace github.com/mkrss/plus-core/pkg/v2 => ../pkg

require (
	github.com/go-redsync/redsync/v4 v4.18.1
	github.com/gogf/gf-jwt/v2 v2.1.0
	github.com/gogf/gf/v2 v2.10.6
	github.com/mkrss/plus-core/pkg/v2 v2.0.92
	github.com/mkrss/rabbitmq-go v1.0.18
)

require (
	github.com/BurntSushi/toml v1.6.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/clbanning/mxj/v2 v2.7.0 // indirect
	github.com/clipperhouse/displaywidth v0.11.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/emirpasic/gods/v2 v2.0.0-alpha // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/goccy/go-json v0.12.0 // indirect
	github.com/golang-jwt/jwt/v4 v4.5.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/gorilla/websocket v1.5.4-0.20240701034025-d67f41855da4 // indirect
	github.com/grokify/html-strip-tags-go v0.1.0 // indirect
	github.com/magiconair/properties v1.18.13 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mattn/go-runewidth v0.0.31 // indirect
	github.com/olekukonko/cat v0.0.0-20250911104152-50322a0618f6 // indirect
	github.com/olekukonko/errors v1.3.0 // indirect
	github.com/olekukonko/ll v0.1.9 // indirect
	github.com/olekukonko/tablewriter v1.1.5 // indirect
	github.com/rabbitmq/amqp091-go v1.17.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

```
`core/locker/iLocker.go`:

```go
package locker

import (
	"context"
	"github.com/go-redsync/redsync/v4"
)

type ILocker interface {
	String() string
	Mutex(ctx context.Context, key string, options ...redsync.Option) *redsync.Mutex
}

```
`core/logger/iLogger.go`:

```go
package logger

import (
	"context"
)

// ILogger is the interface to send logs to. It can be set using
type ILogger interface {
	Fatalf(context.Context, string, ...interface{})
	Errorf(context.Context, string, ...interface{})
	Warningf(context.Context, string, ...interface{})
	Infof(context.Context, string, ...interface{})
	Debugf(context.Context, string, ...interface{})
	Noticef(context.Context, string, ...interface{})
}

```
`core/message/IMessage.go`:

```go
package message

type IMessage interface {
	SetId(string)
	GetId() string
	SetExchange(string)
	GetExchange() string
	SetRoutingKey(string)
	GetRoutingKey() string
	SetValue(value any)
	GetValue() any
	SetErrorIncr()
	SetErrorCount(uint64)
	GetErrorCount() uint64
}

```
`core/queue/client.go`:

```go
package queue

import "github.com/mkrss/rabbitmq-go"

// ExchangeOptions are used to configure an exchange.
// If the Passive flag is set, the client will only check if the exchange exists on the server
// and that the settings match, no creation attempt will be made.
type ExchangeOptions struct {
	Name       string
	Kind       string // possible values: empty string for default exchange or direct, topic, fanout
	Durable    bool
	AutoDelete bool
	Internal   bool
	NoWait     bool
	Passive    bool // if false, a missing exchange will be created on the server
	Args       rabbitmq.Table
	Declare    bool
}

// QueueOptions are used to configure a queue.
// A passive queue is assumed by RabbitMQ to already exist, and attempting to connect
// to a non-existent queue will cause RabbitMQ to throw an exception.
type QueueOptions struct {
	Name       string
	Durable    bool
	AutoDelete bool
	Exclusive  bool
	NoWait     bool
	Passive    bool // if false, a missing queue will be created on the server
	Args       rabbitmq.Table
	Declare    bool
}

type ClientOptions struct {
	ConsumeOptions  ConsumeOptions
	QueueOptions    QueueOptions
	ExchangeOptions ExchangeOptions
	PublishOptions  PublishOptions
	// ConfirmMode puts the channel that messages are published over in
	// confirmation mode.
	// This makes sending requests more reliable at the cost
	// of some performance.
	// The server must confirm each publishing.
	// See https://www.rabbitmq.com/confirms.html#publisher-confirms
	ConfirmMode bool
	// rocketmq
	GroupName string
}

```
`core/queue/client_rabbitmq_options.go`:

```go
package queue

import "github.com/mkrss/rabbitmq-go"

// GetDefaultClientOptions describes the options that will be used when a value isn't provided
func GetDefaultClientOptions(queueName string) ClientOptions {
	return ClientOptions{
		ConsumeOptions: ConsumeOptions{
			ConsumerName:    "",
			ConsumerAutoAck: false,
			Exclusive:       false,
		},
		QueueOptions: QueueOptions{
			Name:       queueName,
			Durable:    false,
			AutoDelete: false,
			Exclusive:  false,
			NoWait:     false,
			Passive:    false,
			Declare:    true,
			Args: map[string]interface{}{
				// Ensure the queue is deleted automatically when it's unused for
				// more than the set time. This is to ensure that messages that
				// are in flight during a reconnecting don't get lost (which might
				// happen when using `DeleteWhenUnused`).
				"x-expires": 1 * 60 * 1000, // 1 minute.
			},
		},
		ExchangeOptions: ExchangeOptions{
			Name:       "",
			Durable:    false,
			AutoDelete: false,
			Internal:   false,
			NoWait:     false,
			Passive:    false,
			Declare:    false,
			Args:       rabbitmq.Table{},
		},
	}
}

// WithClientPublishOptionsMandatory makes the publishing mandatory, which means when a queue is not
// bound to the routing key, a message will be sent back on the return channel for you to handle
func WithClientPublishOptionsMandatory(options *ClientOptions) {
	options.PublishOptions.Mandatory = true
}

// WithClientPublishOptionsImmediate makes the publishing immediate, which means when a consumer is not available
// to immediately handle the new message, a message will be sent back on the return channel for you to handle
func WithClientPublishOptionsImmediate(options *ClientOptions) {
	options.PublishOptions.Immediate = true
}

// WithClientOptionsConsumerName returns a function that sets the name on the server of this consumer
// if unset a random name will be given
func WithClientOptionsConsumerName(consumerName string) func(*ClientOptions) {
	return func(options *ClientOptions) {
		options.ConsumeOptions.ConsumerName = consumerName
	}
}

// WithClientOptionsConsumerAutoAck returns a function
// that sets the auto acknowledge property on the server of this consumer
// if unset, the default will be used (false)
func WithClientOptionsConsumerAutoAck(autoAck bool) func(*ClientOptions) {
	return func(options *ClientOptions) {
		options.ConsumeOptions.ConsumerAutoAck = autoAck
	}
}

// WithClientOptionsConsumerExclusive sets the consumer to exclusive, which means
// the server will ensure that this is the sole consumer
// from this queue. When exclusive is false, the server will fairly distribute
// deliveries across multiple consumers.
func WithClientOptionsConsumerExclusive(options *ClientOptions) {
	options.ConsumeOptions.Exclusive = true
}

// WithClientOptionsQueueDurable ensures the queue is a durable queue
func WithClientOptionsQueueDurable(options *ClientOptions) {
	options.QueueOptions.Durable = true
}

// WithClientOptionsQueueAutoDelete ensures the queue is an auto-delete queue
func WithClientOptionsQueueAutoDelete(options *ClientOptions) {
	options.QueueOptions.AutoDelete = true
}

// WithClientOptionsQueueExclusive ensures the queue is an exclusive queue
func WithClientOptionsQueueExclusive(options *ClientOptions) {
	options.QueueOptions.Exclusive = true
}

// WithClientOptionsQueueArgs adds optional args to the queue
func WithClientOptionsQueueArgs(args rabbitmq.Table) func(*ClientOptions) {
	return func(options *ClientOptions) {
		options.QueueOptions.Args = args
	}
}

// WithRabbitMqClientGroupName set group name address
func WithRabbitMqClientGroupName(name string) func(*ClientOptions) {
	return func(options *ClientOptions) {
		if name == "" {
			return
		}
		options.GroupName = name
	}
}

```
`core/queue/consumer.go`:

```go
package queue

import (
	"context"
	"github.com/mkrss/plus-core/core/v2/message"
	"io"
)

type ConsumerFunc func(ctx context.Context, rw io.Writer, msg message.IMessage) error

// ConsumeOptions are used to describe how a new consumer will be created.
type ConsumeOptions struct {
	// rabbitmq
	BindingRoutingKeys []string
	BindingExchange    *BindingExchangeOptions
	Concurrency        int
	QOSPrefetch        int
	ConsumerName       string
	ConsumerAutoAck    bool
	Exclusive          bool

	// rocketmq
	GroupName         string
	MaxReconsumeTimes int32
	AutoCommit        bool
}

```
`core/queue/consumer_rabbitmq_options.go`:

```go
package queue

import "github.com/mkrss/rabbitmq-go"

// BindingExchangeOptions are used when binding to an exchange.
// it will verify the exchange is created before binding to it.
type BindingExchangeOptions struct {
	Name       string
	Kind       string // possible values: empty string for default exchange or direct, topic, fanout
	Durable    bool
	AutoDelete bool
	Internal   bool
	NoWait     bool
	Passive    bool // if false, a missing exchange will be created on the server
	Args       rabbitmq.Table
	Declare    bool
}

// GetDefaultConsumeOptions descibes the options that will be used when a value isn't provided
func GetDefaultConsumeOptions() ConsumeOptions {
	return ConsumeOptions{
		BindingExchange: &BindingExchangeOptions{
			Name: "",
			Kind: "direct",
		},
		Concurrency:     1,
		QOSPrefetch:     0,
		ConsumerName:    "",
		ConsumerAutoAck: false,
	}
}

// WithRabbitMqConsumeOptionsBindingRoutingKeys returns a function that sets the exchange name the RoutingKeys will be bound to
func WithRabbitMqConsumeOptionsBindingRoutingKeys(keys []string) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		options.BindingRoutingKeys = keys
	}
}

// getBindingExchangeOptionsOrSetDefault returns pointer to current BindingExchange options. if no BindingExchange options are set yet, it will set it with default values.
func getBindingExchangeOptionsOrSetDefault(options *ConsumeOptions) *BindingExchangeOptions {
	if options.BindingExchange == nil {
		options.BindingExchange = &BindingExchangeOptions{
			Name: "",
			Kind: "direct",
		}
	}
	return options.BindingExchange
}

// WithRabbitMqConsumeOptionsBindingExchangeName returns a function that sets the exchange name the queue will be bound to
func WithRabbitMqConsumeOptionsBindingExchangeName(name string) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		getBindingExchangeOptionsOrSetDefault(options).Name = name
	}
}

// WithRabbitMqConsumeOptionsBindingExchangeType returns a function that sets the binding exchange kind/type
func WithRabbitMqConsumeOptionsBindingExchangeType(kind string) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		getBindingExchangeOptionsOrSetDefault(options).Kind = kind
	}
}

// WithRabbitMqConsumeOptionsExchangePassive returns a function that sets the exchange is a passive exchange
func WithRabbitMqConsumeOptionsExchangePassive(passive bool) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		getBindingExchangeOptionsOrSetDefault(options).Passive = passive
	}
}

// WithRabbitMqConsumeOptionsExchangeDeclare returns a function that sets the exchange is a passive exchange
func WithRabbitMqConsumeOptionsExchangeDeclare(declare bool) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		getBindingExchangeOptionsOrSetDefault(options).Declare = declare
	}
}

// WithRabbitMqConsumeOptionsExchangeDurable returns a function that sets the exchange is a durable exchange
func WithRabbitMqConsumeOptionsExchangeDurable(durable bool) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		getBindingExchangeOptionsOrSetDefault(options).Durable = durable
	}
}

// WithRabbitMqConsumeOptionsConcurrency returns a function that sets the concurrency, which means that
// many goroutines will be spawned to run the provided handler on messages
func WithRabbitMqConsumeOptionsConcurrency(concurrency int) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		options.Concurrency = concurrency
	}
}

// WithRabbitMqConsumeOptionsQOSPrefetch returns a function that sets the prefetch count, which means that
// many messages will be fetched from the server in advance to help with throughput.
// This doesn't affect the handler, messages are still processed one at a time.
func WithRabbitMqConsumeOptionsQOSPrefetch(prefetchCount int) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		options.QOSPrefetch = prefetchCount
	}
}

// WithRabbitMqConsumeOptionsConsumerName returns a function that sets the name on the server of this consumer
// if unset a random name will be given
func WithRabbitMqConsumeOptionsConsumerName(consumerName string) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		options.ConsumerName = consumerName
	}
}

// WithRabbitMqConsumeOptionsConsumerAutoAck returns a function that sets the auto acknowledge property on the server of this consumer
// if unset the default will be used (false)
func WithRabbitMqConsumeOptionsConsumerAutoAck(autoAck bool) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		options.ConsumerAutoAck = autoAck
	}
}

```
`core/queue/consumer_rocketmq_options.go`:

```go
package queue

// WithRocketMqGroupName set group name address
func WithRocketMqGroupName(name string) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		if name == "" {
			return
		}
		options.GroupName = name
	}
}

// WithRocketMqMaxReconsumeTimes set MaxReconsumeTimes of options, if message reconsume greater than MaxReconsumeTimes, it will
// be sent to retry or dlq topic. more info reference by examples/consumer/retry.
func WithRocketMqMaxReconsumeTimes(times int32) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		options.MaxReconsumeTimes = times
	}
}

func WithRocketMqAutoCommit(auto bool) func(*ConsumeOptions) {
	return func(options *ConsumeOptions) {
		options.AutoCommit = auto
	}
}

```
`core/queue/iQueue.go`:

```go
package queue

import (
	"context"
	"github.com/mkrss/plus-core/core/v2/message"
)

type IQueue interface {
	String() string
	Publish(ctx context.Context, message message.IMessage, optionFuncs ...func(*PublishOptions)) error
	RpcRequest(ctx context.Context, key string, data []byte, optionFuncs ...func(*ClientOptions)) ([]byte, error)
	Consumer(ctx context.Context, name string, f ConsumerFunc, optionFuncs ...func(*ConsumeOptions))
	Run(ctx context.Context)
	Shutdown(ctx context.Context)
}

```
`core/queue/producer.go`:

```go
package queue

// PublishOptions are used to control how data is published
type PublishOptions struct {
	Exchange string
	// MIME content type
	ContentType string
	// address to reply to (ex: RPC)
	ReplyTo string
	// message identifier
	MessageID string
	// creating user id - ex: "guest"
	UserID string
	// creating application id
	AppID string

	Mandatory bool
	Immediate bool

	// rocketmq
	GroupName  string
	RetryTimes int
}

```
`core/queue/producer_rabbitmq_options.go`:

```go
package queue

// WithRabbitMqPublishOptionsExchange returns a function that sets the exchange to publish to
func WithRabbitMqPublishOptionsExchange(exchange string) func(*PublishOptions) {
	return func(options *PublishOptions) {
		options.Exchange = exchange
	}
}

// WithRabbitMqPublishOptionsContentType returns a function that sets the content type, i.e. "application/json"
func WithRabbitMqPublishOptionsContentType(contentType string) func(*PublishOptions) {
	return func(options *PublishOptions) {
		options.ContentType = contentType
	}
}

// WithRabbitMqPublishOptionsReplyTo returns a function that sets the reply to field
func WithRabbitMqPublishOptionsReplyTo(replyTo string) func(*PublishOptions) {
	return func(options *PublishOptions) {
		options.ReplyTo = replyTo
	}
}

// WithRabbitMqPublishOptionsMessageID returns a function that sets the message identifier
func WithRabbitMqPublishOptionsMessageID(messageID string) func(*PublishOptions) {
	return func(options *PublishOptions) {
		options.MessageID = messageID
	}
}

// WithRabbitMqPublishOptionsUserID returns a function that sets the user id i.e. "user"
func WithRabbitMqPublishOptionsUserID(userID string) func(*PublishOptions) {
	return func(options *PublishOptions) {
		options.UserID = userID
	}
}

// WithRabbitMqPublishOptionsAppID returns a function that sets the application id
func WithRabbitMqPublishOptionsAppID(appID string) func(*PublishOptions) {
	return func(options *PublishOptions) {
		options.AppID = appID
	}
}

// WithRabbitMqPublishGroupName set group name address
func WithRabbitMqPublishGroupName(name string) func(*PublishOptions) {
	return func(options *PublishOptions) {
		if name == "" {
			return
		}
		options.GroupName = name
	}
}

```
`core/queue/producer_rocketmq_options.go`:

```go
package queue

// WithRocketMqPublishGroupName set group name address
func WithRocketMqPublishGroupName(name string) func(*PublishOptions) {
	return func(options *PublishOptions) {
		if name == "" {
			return
		}
		options.GroupName = name
	}
}

// WithRocketMqPublishRetry return an Option that specifies the retry times when send failed.
func WithRocketMqPublishRetry(times int) func(*PublishOptions) {
	return func(options *PublishOptions) {
		options.RetryTimes = times
	}
}

```
`core/registry/iRegistry.go`:

```go
package registry

type IRegistry[T any] interface {
	Register(name string, v T) error
	Unregister(name string)
	IsRegistered(name string) bool
	Get(name string) T
	GetAll() map[string]T
}

```
`core/send/iSend.go`:

```go
package send

import "context"

type ISendMsg interface {
	Format(level string) string
	GetTitle(level string) string
	GetUser() string
	GetTime() string
	GetContent() string
	GetMsg() string
}

type ISender[T any] interface {
	String() string
	Info(ctx context.Context, msg T) (err error)
	Warn(ctx context.Context, msg T) (err error)
	Error(ctx context.Context, msg T) (err error)
}

```
`core/task/task.go`:

```go
package task

import (
	"context"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/mkrss/plus-core/core/v2/message"
	"github.com/mkrss/plus-core/core/v2/queue"
	"io"
)

const (
	DefaultQueue = "default"
)

// IHandler 任务MQ路由的回调接口/**/
type IHandler interface {
	Handle(ctx context.Context, rw io.Writer, msg message.IMessage) error
}

type SubTask interface {
	RoutingKey() string
	Handle(ctx context.Context, msg message.IMessage) (interface{}, error)
}

type RouteTask interface {
	MatchRoute(key string) bool
	Handle(ctx context.Context, msg message.IMessage) (interface{}, error)
}

type TasksService interface {
	IService
	AddServices(services ...IService) TasksService
}

func WrapHandler(handler SubTask) queue.ConsumerFunc {
	return queue.ConsumerFunc(
		func(ctx context.Context, rw io.Writer, msg message.IMessage) error {
			_, err := handler.Handle(ctx, msg)
			if err != nil {
				glog.Error(ctx, "task handler error", err.Error())
			}
			return err
		},
	)
}

// CallbackFunc 消费结果统一回调
type CallbackFunc func(context.Context, interface{}) error

func CallbackWrapHandler(handler SubTask, callback CallbackFunc) queue.ConsumerFunc {
	return queue.ConsumerFunc(
		func(ctx context.Context, rw io.Writer, msg message.IMessage) error {
			data, err := handler.Handle(ctx, msg)
			if err != nil {
				glog.Error(ctx, "task handler error", err.Error())
			}
			err = callback(ctx, data)
			if err != nil {
				glog.Error(ctx, "task CallbackFunc error", err.Error())
			}
			return err
		},
	)
}

```
`core/task/task_memory.go`:

```go
package task

type MemorySpec struct {
	TaskName   string
	RoutingKey string
}

type MemoryTask interface {
	GetSpec() *MemorySpec
	IHandler
}

type MemoryService interface {
	IService
	AddTasks(task ...MemoryTask) MemoryService
}

```
`core/task/task_nsq.go`:

```go
package task

import (
	"context"
)

type NsqSpec struct {
	TaskName     string
	RoutingKey   string
	Exchange     string
	ExchangeType string
	QueueName    string
	RoutingMap   map[string]SubTask
	ConsumerNum  int
	CTag         string
}

type NsqTask interface {
	GetSpec(ctx context.Context) *NsqSpec
	IHandler
}

type NsqService interface {
	IService
	AddTasks(task ...NsqTask) NsqService
}

```
`core/task/task_rabbitmq.go`:

```go
package task

import (
	"context"
)

type RabbitMqSpec struct {
	TaskName     string
	Group        string
	Vhost        string
	RoutingKeys  []string
	RoutingKey   string
	Exchange     string
	ExchangeType string
	QueueName    string
	SubTasks     []SubTask
	ConsumerNum  int
	CoroutineNum int
	Prefetch     int
	AutoAck      bool
	Passive      bool // if false, a missing exchange will be created on the server
	Declare      bool
	QueueDeclare bool
	Durable      bool
}

func (r *RabbitMqSpec) GetRoutingKeys() []string {
	r.RoutingKeys = make([]string, 0)
	if r.RoutingKey != "" {
		r.RoutingKeys = append(r.RoutingKeys, r.RoutingKey)
	}
	for _, subHandler := range r.SubTasks {
		r.RoutingKeys = append(r.RoutingKeys, subHandler.RoutingKey())
	}

	return r.RoutingKeys
}

func (r *RabbitMqSpec) Route(routingKey string) (handler SubTask, ifExist bool) {
	for _, subHandler := range r.SubTasks {
		if subHandler.RoutingKey() == routingKey {
			return subHandler, true
		}
	}
	return nil, false
}

type RabbitMqTask interface {
	GetSpec(ctx context.Context) *RabbitMqSpec
	IHandler
}

type RabbitMqService interface {
	IService
	IServiceAppend
	AddTasks(task ...RabbitMqTask) RabbitMqService
}

```
`core/task/task_rocketmq.go`:

```go
package task

import (
	"context"
)

type RocketMqSpec struct {
	TaskName          string
	GroupName         string
	TopicName         string
	SubTasks          []SubTask
	ConsumerNum       int
	MaxReconsumeTimes int32
	AutoCommit        bool
}

func (r *RocketMqSpec) Route(routingKey string) (handler SubTask, ifExist bool) {
	for _, subHandler := range r.SubTasks {
		if subHandler.RoutingKey() == routingKey {
			return subHandler, true
		}
	}
	return nil, false
}

type RocketMqTask interface {
	GetSpec(ctx context.Context) *RocketMqSpec
	IHandler
}

type RocketMqService interface {
	IService
	AddTasks(task ...RocketMqTask) RocketMqService
}

```
`core/task/task_service.go`:

```go
package task

import (
	"context"
)

type IService interface {
	String() string
	Start(ctx context.Context)
}

type IServiceAppend interface {
	AppendStart(ctx context.Context, Routers []RabbitMqTask)
}

```
`go.mod`:

```mod
module github.com/mkrss/plus-core/v2

go 1.20

```
`pkg/bucket.go`:

```go
package pkg

import "sync"

// Bucket 通用安全桶
type Bucket[T any] struct {
	Mu  sync.Locker
	Idx int
	M   map[string]T
}

func (b *Bucket[T]) Index() int {
	return b.Idx
}

func (b *Bucket[T]) Set(key string, item T) {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	b.M[key] = item
}

func (b *Bucket[T]) Del(key string) {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	delete(b.M, key)
}

func (b *Bucket[T]) Get(key string) T {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	return b.M[key]
}

func (b *Bucket[T]) Len() int {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	return len(b.M)
}

func (b *Bucket[T]) Has(key string) bool {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	if _, ok := b.M[key]; ok {
		return true
	}
	return false
}

```
`pkg/captcha/captcha.go`:

```go
package captcha

import (
	"github.com/google/uuid"
	"github.com/mojocn/base64Captcha"
	"image/color"
)

// SetStore 设置store
func SetStore(s base64Captcha.Store) {
	base64Captcha.DefaultMemStore = s
}

// configJsonBody json request body.
type configJsonBody struct {
	Id            string
	CaptchaType   string
	VerifyValue   string
	DriverAudio   *base64Captcha.DriverAudio
	DriverString  *base64Captcha.DriverString
	DriverChinese *base64Captcha.DriverChinese
	DriverMath    *base64Captcha.DriverMath
	DriverDigit   *base64Captcha.DriverDigit
}

func DriverStringFunc() (id, b64s, answer string, err error) {
	e := configJsonBody{}
	e.Id = uuid.New().String()
	e.DriverString = base64Captcha.NewDriverString(46, 140, 2, 2, 4, "234567890abcdefghjkmnpqrstuvwxyz", &color.RGBA{240, 240, 246, 246}, nil, []string{"wqy-microhei.ttc"})
	driver := e.DriverString.ConvertFonts()
	captcha := base64Captcha.NewCaptcha(driver, base64Captcha.DefaultMemStore)
	return captcha.Generate()
}

func DriverDigitFunc() (id, b64s, answer string, err error) {
	e := configJsonBody{}
	e.Id = uuid.New().String()
	e.DriverDigit = base64Captcha.NewDriverDigit(80, 240, 4, 0.7, 80)
	driver := e.DriverDigit
	captcha := base64Captcha.NewCaptcha(driver, base64Captcha.DefaultMemStore)
	return captcha.Generate()
}

// Verify 校验验证码
func Verify(id, code string, clear bool) bool {
	return base64Captcha.DefaultMemStore.Verify(id, code, clear)
}

```
`pkg/captcha/store.go`:

```go
package captcha

import (
	"context"
	"fmt"
	cacheLib "github.com/mkrss/plus-core/core/v2/cache"
	"github.com/mojocn/base64Captcha"
)

type cacheStore struct {
	cache      cacheLib.ICache
	expiration int
	prefix     string
}

// NewCacheStore returns a new standard memory store for captchas with the
// given collection threshold and expiration time (duration). The returned
// store must be registered with SetCustomStore to replace the default one.
func NewCacheStore(cache cacheLib.ICache, prefix string, expiration int) base64Captcha.Store {
	s := new(cacheStore)
	s.cache = cache
	s.prefix = prefix
	s.expiration = expiration
	return s
}

func (e *cacheStore) getPrefixKey(id string) string {
	return fmt.Sprintf("%s:%s", e.prefix, id)
}

// Set sets the digits for the captcha id.
func (e *cacheStore) Set(id string, value string) error {
	return e.cache.Set(context.Background(), e.getPrefixKey(id), value, e.expiration)
}

// Get returns stored digits for the captcha id. Clear indicates
// whether the captcha must be deleted from the store.
func (e *cacheStore) Get(id string, clear bool) string {
	v, err := e.cache.Get(context.Background(), e.getPrefixKey(id))
	if err == nil {
		if clear {
			_ = e.cache.Del(context.Background(), e.getPrefixKey(id))
		}
		return v.String()
	}
	return ""
}

// Verify captcha answer directly
func (e *cacheStore) Verify(id, answer string, clear bool) bool {
	return e.Get(id, clear) == answer
}

```
`pkg/captcha/store_test.go`:

```go
package captcha

import (
	"fmt"
	cacheLib "github.com/mkrss/plus-core/core/v2/cache"
	"github.com/mkrss/plus-core/sdk/v2/cache/memory"
	"github.com/mojocn/base64Captcha"
	"math/rand"
	"testing"
	"time"
)

var _expiration = 6000

func getStore(_ *testing.T) cacheLib.ICache {
	return memory.NewMemory()
}

func TestSetGet(t *testing.T) {
	s := NewCacheStore(getStore(t), "", _expiration)
	id := "captcha id"
	d := "random-string"
	s.Set(id, d)
	d2 := s.Get(id, false)
	if d2 != d {
		t.Errorf("saved %v, getDigits returned got %v", d, d2)
	}
}

func TestGetClear(t *testing.T) {
	s := NewCacheStore(getStore(t), "", _expiration)
	id := "captcha id"
	d := "932839jfffjkdss"
	s.Set(id, d)
	d2 := s.Get(id, true)
	if d != d2 {
		t.Errorf("saved %v, getDigitsClear returned got %v", d, d2)
	}
	d2 = s.Get(id, false)
	if d2 != "" {
		t.Errorf("getDigitClear didn't clear (%q=%v)", id, d2)
	}
}

func BenchmarkSetCollect(b *testing.B) {
	store := memory.NewMemory()
	b.StopTimer()
	d := "fdskfew9832232r"
	s := NewCacheStore(store, "", -1)
	ids := make([]string, 1000)
	for i := range ids {
		ids[i] = fmt.Sprintf("%d", rand.Int63())
	}
	b.StartTimer()
	for i := 0; i < b.N; i++ {
		for j := 0; j < 1000; j++ {
			s.Set(ids[j], d)
		}
	}
}
func TestStore_SetGoCollect(t *testing.T) {
	s := NewCacheStore(getStore(t), "", -1)
	for i := 0; i <= 100; i++ {
		s.Set(fmt.Sprint(i), fmt.Sprint(i))
	}
}

func TestStore_CollectNotExpire(t *testing.T) {
	s := NewCacheStore(getStore(t), "", 36000)
	for i := 0; i < 50; i++ {
		s.Set(fmt.Sprint(i), fmt.Sprint(i))
	}

	// let background goroutine to go
	time.Sleep(time.Second)

	if v := s.Get("0", false); v != "0" {
		fmt.Println("v:", v)
		t.Error("cache store get failed")
	}
}

func TestNewCacheStore(t *testing.T) {
	type args struct {
		store      cacheLib.ICache
		expiration int
	}
	tests := []struct {
		name string
		args args
		want base64Captcha.Store
	}{
		{"", args{getStore(t), 36000}, nil},
		{"", args{getStore(t), 180000}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewCacheStore(tt.args.store, "", tt.args.expiration); got == nil {
				t.Errorf("NewMemoryStore() = %v, want %v", got, tt.want)
			}
		})
	}
}

```
`pkg/db.go`:

```go
package pkg

import "strings"

type Mysql struct {
	Path          string `json:"path" yaml:"path"`
	Config        string `json:"config" yaml:"config"`
	Dbname        string `json:"dbname" yaml:"db-name"`
	Username      string `json:"username" yaml:"username"`
	Password      string `json:"password" yaml:"password"`
	MaxIdleConnes int    `json:"maxIdleConnes" yaml:"max-idle-connes"`
	MaxOpenConnes int    `json:"maxOpenConnes" yaml:"max-open-connes"`
	LogMode       bool   `json:"logMode" yaml:"log-mode"`
	LogZap        string `json:"logZap" yaml:"log-zap"`
}

func GetDBType(link string) string {
	a := strings.Split(link, ":")
	if len(a) > 0 {
		return a[0]
	}
	return ""
}

func Dsn(m *Mysql) string {
	return m.Username + ":" + m.Password + "@tcp(" + m.Path + ")/" + m.Dbname + "?" + m.Config
}

func GetByLink(link string) Mysql {
	var result Mysql
	a := strings.Split(link, ":")
	if len(a) == 4 {
		result.Username = a[1] // root
		b := strings.Split(a[2], "@tcp(")
		c := strings.Split(a[3], ")/")
		if len(b) == 2 || len(c) == 2 {
			result.Password = b[0]          // gdkid,,..
			result.Path = b[1] + ":" + c[0] // 127.0.0.1:13307
			result.Dbname = c[1]
		}
		result.Config = "charset=utf8mb4&parseTime=True&loc=Local"
		result.LogZap = ""
		result.LogMode = false
		result.MaxIdleConnes = 10
		result.MaxOpenConnes = 100
		return result
	}
	return result
}

```
`pkg/export.go`:

```go
package pkg

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/i18n/gi18n"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/xuri/excelize/v2"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"reflect"
	"sort"
	"strings"
	"sync/atomic"
)

const (
	DefaultTagName   = "json"
	DefaultDescTag   = "description"
	DefaultPageSize  = 5000
	DefaultSheetSize = 100000
	DefaultLimitSize = 100000
	DefaultSheetName = "Sheet"
)

type FieldFunc func(ctx context.Context) []string
type TranslateFunc func(ctx context.Context) map[string]string
type StatusFunc func(ctx context.Context) map[string]map[string]string
type HeaderFunc func(ctx context.Context, excel *excelize.File) ([]interface{}, error)
type TotalFunc func(ctx context.Context) (int, error)
type ListFunc func(ctx context.Context, page, pageSize int) ([]interface{}, error)
type RawFunc func(ctx context.Context) (any, error)
type FinishFunc func(ctx context.Context) error
type ErrorFunc func(ctx context.Context, err error) error
type LangFunc func(ctx context.Context, key string) string
type PictureFunc func(ctx context.Context, url string) string
type RawStruct struct {
	FieldList   []string
	HeaderCols  []interface{}
	StatusEnums map[string]map[string]string
	Obj         any
}

type GraphicOptions excelize.GraphicOptions

type ExportOptions struct {
	FileName       string
	PageSize       int
	SheetSize      int
	LimitSize      int
	SheetPrefix    string
	TagName        string
	DescTag        string
	PictureKeys    []string
	FieldFunc      FieldFunc
	TranslateFunc  TranslateFunc
	StatusFunc     StatusFunc
	HeaderFunc     HeaderFunc
	TotalFunc      TotalFunc
	ListFunc       ListFunc
	SummaryFunc    RawFunc
	ParamsFunc     RawFunc
	FinishFunc     FinishFunc
	ErrorFunc      ErrorFunc
	PictureFunc    PictureFunc
	i18n           *gi18n.Manager
	GraphicOptions *GraphicOptions
}

func getDefaultExportOptions() ExportOptions {
	return ExportOptions{
		FileName:    "export.xlsx",
		PageSize:    DefaultPageSize,
		SheetSize:   DefaultSheetSize,
		SheetPrefix: DefaultSheetName,
		LimitSize:   DefaultLimitSize,
	}
}
func WithExportOptionsFileName(fileName string) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.FileName = fileName
	}
}
func WithExportOptionsSheetPrefix(prefix string) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.SheetPrefix = prefix
	}
}
func WithExportOptionsDescTag(tag string) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.DescTag = tag
	}
}
func WithExportOptionsTagName(tag string) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.TagName = tag
	}
}
func WithExportOptionsPictureKeys(keys []string) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.PictureKeys = keys
	}
}

func WithExportOptionsPageSize(pageSize int) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.PageSize = pageSize
	}
}
func WithExportOptionsSheetSize(sheetSize int) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.SheetSize = sheetSize
	}
}
func WithExportOptionsLimitSize(limit int) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.LimitSize = limit
	}
}
func WithExportOptionsFieldFunc(f FieldFunc) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.FieldFunc = f
	}
}
func WithExportOptionsTranslateFunc(f TranslateFunc) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.TranslateFunc = f
	}
}
func WithExportOptionsStatusFunc(f StatusFunc) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.StatusFunc = f
	}
}
func WithExportOptionsHeaderFunc(f HeaderFunc) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.HeaderFunc = f
	}
}
func WithExportOptionsTotalFunc(f TotalFunc) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.TotalFunc = f
	}
}
func WithExportOptionsListFunc(f ListFunc) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.ListFunc = f
	}
}
func WithExportOptionsSummaryFunc(f RawFunc) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.SummaryFunc = f
	}
}
func WithExportOptionsParamsFunc(f RawFunc) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.ParamsFunc = f
	}
}
func WithExportOptionsFinishFunc(f FinishFunc) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.FinishFunc = f
	}
}
func WithExportOptionsErrorFunc(f ErrorFunc) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.ErrorFunc = f
	}
}
func WithExportOptionsI18n(i18n *gi18n.Manager) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.i18n = i18n
	}
}
func WithExportOptionsPictureFunc(f PictureFunc) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.PictureFunc = f
	}
}
func WithExportOptionsGraphicOptions(g *GraphicOptions) func(*ExportOptions) {
	return func(options *ExportOptions) {
		options.GraphicOptions = g
	}
}

type Export struct {
	ctx          context.Context
	excel        *excelize.File
	streamWriter *excelize.StreamWriter
	options      *ExportOptions
	fieldList    []string
	pictureMap   map[string]string
	statusEnums  map[string]map[string]string
	translates   map[string]string
	headerCols   []interface{}
	offset       int
	total        int
	page         int
	pageTotal    int
	sheetTotal   int
	bodyStyleId  int
	count        int32
	limit        bool
}

func NewExport(ctx context.Context, optionFuncs ...func(*ExportOptions)) *Export {
	defaultOptions := getDefaultExportOptions()
	options := &defaultOptions
	for _, optionFunc := range optionFuncs {
		optionFunc(options)
	}
	// 分表大小小于分页大小，则以分页大小为分表大小
	if options.SheetSize < options.PageSize {
		glog.Warning(ctx, fmt.Sprintf("export excel SheetSize(%d) < PageSize(%d), SheetSize will be set to PageSize", options.SheetSize, options.PageSize))
		options.SheetSize = options.PageSize
	}
	if options.TagName == "" {
		options.TagName = DefaultTagName
	}
	if options.DescTag == "" {
		options.DescTag = DefaultDescTag
	}

	return &Export{
		ctx:     ctx,
		options: options,
	}
}

func DefaultStatusFunc(ctx context.Context, l LangFunc, fieldList []string, translateMap map[string]string) (statusEnums map[string]map[string]string) {
	statusEnums = make(map[string]map[string]string)
	for _, key := range fieldList {
		value := translateMap[key]
		// 解析枚举参数
		if strings.Contains(value, ":") {
			list := strings.Split(value, ":")
			if len(list) == 2 {
				eList := strings.Split(list[1], ",")
				for _, s := range eList {
					vList := strings.Split(s, "=")
					if len(vList) == 2 {
						if statusEnums[key] == nil {
							statusEnums[key] = make(map[string]string)
						}
						statusEnums[key][vList[0]] = l(ctx, vList[1])
					}
				}
			}
		}
	}
	return statusEnums
}

func DefaultHeaderFunc(ctx context.Context, l LangFunc, excel *excelize.File, fieldList []string, translateMap map[string]string) (headerCols []interface{}, err error) {
	styleID, err := excel.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Family: "宋体", Size: 11},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		glog.Warning(ctx, "export excel header NewStyle error:", err.Error())
		return nil, err
	}
	headerCols = make([]interface{}, 0)
	for _, key := range fieldList {
		value := translateMap[key]
		if strings.Contains(value, ":") {
			list := strings.Split(value, ":")
			value = list[0]
		}
		col := excelize.Cell{Value: l(ctx, value), StyleID: styleID}
		headerCols = append(headerCols, col)
	}
	return headerCols, nil
}

func DefaultFieldFunc(obj any, tag string) []string {
	return GetTags(obj, tag)
}

func DefaultTranslateFunc(obj any, tag, desc string) map[string]string {
	return GetTagsMap(obj, tag, desc)
}

func (e *Export) before(ctx context.Context) (err error) {
	e.excel = excelize.NewFile()
	if e.options.TotalFunc != nil {
		e.total, err = e.options.TotalFunc(ctx)
		if err != nil {
			return err
		}
	}
	// 0. 计算分页
	e.pageTotal = int(math.Ceil(float64(e.total) / float64(e.options.PageSize)))
	if e.total >= e.options.LimitSize {
		e.pageTotal = int(math.Ceil(float64(e.options.LimitSize) / float64(e.options.PageSize)))
	}
	// 计算分表 = 总分页数 / (单表行数/分页大小) 30 / (100000/5000)
	e.sheetTotal = int(math.Ceil(float64(e.pageTotal) / float64(e.options.SheetSize/e.options.PageSize)))
	//if e.total >= e.options.LimitSize {
	//	e.sheetTotal = int(math.Ceil(float64(e.options.LimitSize) / float64(e.options.SheetSize)))
	//}

	return err
}

func (e *Export) processorRaw(ctx context.Context, name string, r *RawStruct) (err error) {
	if r.FieldList == nil || len(r.FieldList) == 0 || r.HeaderCols == nil || len(r.HeaderCols) == 0 {
		return nil
	}

	cell, err := excelize.CoordinatesToCellName(1, 1)
	if err != nil {
		glog.Warning(ctx, "export excel processorRaw CoordinatesToCellName error:", err.Error())
		return err
	}
	sheetName := name
	sheet, err := e.excel.NewSheet(sheetName)
	if err != nil {
		glog.Warning(ctx, "export excel processorRaw NewSheet error:", err.Error())
		return err
	}
	e.excel.SetActiveSheet(sheet)
	// 1. NewStreamWriter
	e.streamWriter, err = e.excel.NewStreamWriter(sheetName)
	if err != nil {
		glog.Warning(ctx, "export excel processorRaw NewStreamWriter error:", err.Error())
		return err
	}
	// 2. Write Header
	if err = e.streamWriter.SetRow(cell, r.HeaderCols, excelize.RowOpts{OutlineLevel: 1}); err != nil {
		glog.Warning(ctx, "export excel processorRaw SetRow error:", err.Error())
		return err
	}
	if r.Obj != nil {
		if IsSlice(r.Obj) {
			list := gconv.SliceAny(r.Obj)
			for i, item := range list {
				// 3. Write Body Data
				cell, err = excelize.CoordinatesToCellName(1, i+2)
				if err != nil {
					glog.Warning(ctx, "export excel processorRaw CoordinatesToCellName error:", err.Error())
					return err
				}
				BodyRow := make([]interface{}, 0)
				// fix: default json tag name to custom tag name
				mapObj := gconv.Map(item, gconv.MapOption{Tags: []string{e.options.TagName}, OmitEmpty: true})
				for _, v := range r.FieldList {
					col := excelize.Cell{StyleID: e.bodyStyleId, Value: mapObj[v]}
					if r.StatusEnums[v] != nil {
						col.Value = r.StatusEnums[v][gconv.String(mapObj[v])]
					}
					BodyRow = append(BodyRow, col)
				}

				if err = e.streamWriter.SetRow(cell, BodyRow); err != nil {
					glog.Warning(ctx, "export excel processorRaw body SetRow error:", err.Error())
					return err
				}
			}
		} else {
			// 3. Write Body Data
			cell, err = excelize.CoordinatesToCellName(1, 2)
			if err != nil {
				glog.Warning(ctx, "export excel processorRaw CoordinatesToCellName error:", err.Error())
				return err
			}
			BodyRow := make([]interface{}, 0)
			// fix default json tag to custom tag
			mapObj := gconv.Map(r.Obj, gconv.MapOption{Tags: []string{e.options.TagName}, OmitEmpty: true})
			for _, v := range r.FieldList {
				col := excelize.Cell{StyleID: e.bodyStyleId, Value: mapObj[v]}
				if r.StatusEnums[v] != nil {
					col.Value = r.StatusEnums[v][gconv.String(mapObj[v])]
				}
				BodyRow = append(BodyRow, col)
			}

			if err = e.streamWriter.SetRow(cell, BodyRow); err != nil {
				glog.Warning(ctx, "export excel processorRaw body SetRow error:", err.Error())
				return err
			}
		}
	}

	// 4. Flush
	if err = e.streamWriter.Flush(); err != nil {
		glog.Warning(ctx, "export excel processorRaw Flush error:", err.Error())
		return err
	}
	return nil
}

func (e *Export) preBuildHeader(ctx context.Context, obj any) (err error) {
	// 1. 字段列表
	if e.options.FieldFunc != nil {
		e.fieldList = e.options.FieldFunc(ctx)
	} else {
		e.fieldList = DefaultFieldFunc(obj, e.options.TagName)
	}
	// 2. 翻译列表
	if e.options.TranslateFunc != nil {
		e.translates = e.options.TranslateFunc(ctx)
	} else {
		e.translates = DefaultTranslateFunc(obj, e.options.TagName, e.options.DescTag)
	}
	// 3. 状态列表
	if e.options.StatusFunc != nil {
		e.statusEnums = e.options.StatusFunc(ctx)
	} else {
		e.statusEnums = DefaultStatusFunc(ctx, e.lang, e.fieldList, e.translates)
	}
	// 4. 表头构建
	if e.options.HeaderFunc != nil {
		e.headerCols, err = e.options.HeaderFunc(ctx, e.excel)
	} else {
		e.headerCols, err = DefaultHeaderFunc(ctx, e.lang, e.excel, e.fieldList, e.translates)
	}
	// 3. Set table body style
	e.bodyStyleId, err = e.excel.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Family: "Calibri", Size: 11},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		glog.Warning(ctx, "export excel body NewStyle error:", err.Error())
		return err
	}
	return nil
}
func (e *Export) preProcessor(ctx context.Context, ptr any) (r *RawStruct, err error) {
	fields, err := GetNonEmptyFields(ptr, e.options.TagName)
	if err != nil {
		return nil, err
	}
	fieldList := make([]string, 0)
	for key := range fields {
		fieldList = append(fieldList, key)
	}
	sort.Strings(fieldList)
	translateMap := GetTagsMap(ptr, e.options.TagName, e.options.DescTag)
	statusEnums := DefaultStatusFunc(ctx, e.lang, fieldList, translateMap)
	headerCols, err := DefaultHeaderFunc(ctx, e.lang, e.excel, fieldList, translateMap)
	if err != nil {
		return nil, err
	}
	raw := RawStruct{
		FieldList:   fieldList,
		StatusEnums: statusEnums,
		HeaderCols:  headerCols,
		Obj:         ptr,
	}

	return &raw, err
}

func (e *Export) processor(ctx context.Context) (err error) {
	isBuildHeader := false
	e.limit = false
	if e.pageTotal == 0 {
		e.pageTotal = 1
	}
	e.page = 0
	// excel 分表处理
	for currentSheet := 1; currentSheet <= e.sheetTotal && !e.limit; currentSheet++ {
		e.offset = 1
		isSetHeader := false
		cell, err := excelize.CoordinatesToCellName(1, e.offset)
		if err != nil {
			glog.Warning(ctx, "export excel CoordinatesToCellName error:", err.Error())
			return err
		}
		sheetName := fmt.Sprintf("%s%d", e.options.SheetPrefix, currentSheet)
		sheet, err := e.excel.NewSheet(sheetName)
		if err != nil {
			glog.Warning(ctx, "export excel NewSheet error:", err.Error())
			return err
		}
		e.excel.SetActiveSheet(sheet)
		// 1. NewStreamWriter
		e.streamWriter, err = e.excel.NewStreamWriter(sheetName)
		if err != nil {
			glog.Warning(ctx, "export excel NewStreamWriter error:", err.Error())
			return err
		}
		// 2. Get list data
		e.pictureMap = make(map[string]string)
		for currentPage := 1; currentPage*e.options.PageSize <= e.options.SheetSize && e.page < e.pageTotal && !e.limit; currentPage++ {
			e.page++
			// 分页查询
			list, err := e.options.ListFunc(ctx, e.page, e.options.PageSize)
			if err != nil {
				glog.Warning(ctx, "export excel ListFunc error:", err.Error())
				return err
			}
			if !isBuildHeader {
				// 3.根据返回结构动态构建表头
				err = e.preBuildHeader(ctx, list)
				if err != nil {
					glog.Warning(ctx, "export excel preBuildHeader error:", err.Error())
					return err
				}
				isBuildHeader = true
			}
			if !isSetHeader {
				// 4. Write Header
				if err = e.streamWriter.SetRow(cell, e.headerCols, excelize.RowOpts{OutlineLevel: 1}); err != nil {
					glog.Warning(ctx, "export excel SetRow error:", err.Error())
					return err
				}
				isSetHeader = true
			}

			// 5. Write Body Data
			err = e.exportList(ctx, list)
			if err != nil {
				glog.Warning(ctx, "export excel exportList error:", err.Error())
				return err
			}
			if e.limit {
				glog.Warning(ctx, "export excel LimitSize:", e.options.LimitSize, "current count:", e.total)
				break
			}

			glog.Info(ctx, fmt.Sprintf("export excel filename: %s, total row: %d, sheetName: %s, current page: %d, Query list len: %d, current query: %d, current offset: %d success", e.options.FileName, e.total, sheetName, e.page, len(list), currentPage, e.offset))
		}
		// 4. Set Picture
		for col, val := range e.pictureMap {
			graphicOptions := excelize.GraphicOptions{}
			if e.options.GraphicOptions != nil {
				graphicOptions = excelize.GraphicOptions(*e.options.GraphicOptions)
			}
			err = e.excel.AddPicture(sheetName, col, val, &graphicOptions)
			if err != nil {
				glog.Warning(ctx, "export excel AddPicture error:", err.Error())
				return err
			}
		}
		// 5. Flush
		if err = e.streamWriter.Flush(); err != nil {
			glog.Warning(ctx, "export excel Flush error:", err.Error())
			return err
		}
	}
	// 6. Summary
	if e.options.SummaryFunc != nil {
		// 只能是*struct,*[]slice
		summaryPtr, err := e.options.SummaryFunc(ctx)
		if err != nil {
			glog.Warning(ctx, "export excel SummaryFunc error:", err.Error())
			return err
		}
		raw, err := e.preProcessor(ctx, summaryPtr)
		if err != nil {
			glog.Warning(ctx, "export excel PreProcessor error:", err.Error())
			return err
		}
		err = e.processorRaw(ctx, "summary", raw)
		if err != nil {
			glog.Warning(ctx, "export excel processorRaw error:", err.Error())
			return err
		}
	}
	// 7. Params
	if e.options.ParamsFunc != nil {
		paramsPtr, err := e.options.ParamsFunc(ctx)
		if err != nil {
			glog.Warning(ctx, "export excel ParamsFunc error:", err.Error())
			return err
		}
		raw, err := e.preProcessor(ctx, paramsPtr)
		if err != nil {
			glog.Warning(ctx, "export excel PreProcessor error:", err.Error())
			return err
		}
		err = e.processorRaw(ctx, "params", raw)
		if err != nil {
			glog.Warning(ctx, "export excel processorRaw error:", err.Error())
			return err
		}
	}
	// Delete default Sheet1
	if e.options.SheetPrefix != "Sheet" {
		err = e.excel.DeleteSheet("Sheet1")
		if err != nil {
			glog.Warning(ctx, "export excel DeleteSheet error:", err.Error())
			return err
		}
	}
	// Set first sheet active
	e.excel.SetActiveSheet(0)
	// 8. Save
	if err = e.excel.SaveAs(e.options.FileName); err != nil {
		glog.Warning(ctx, "export excel SaveAs error:", err.Error())
		return err
	}
	// 9. Finish
	if e.options.FinishFunc != nil {
		err = e.options.FinishFunc(ctx)
		if err != nil {
			glog.Warning(ctx, "export excel FinishFunc error:", err.Error())
			return err
		}
	}
	return nil
}

func (e *Export) exportList(ctx context.Context, list []any) error {
	// 4. For loop Set table body
	for _, item := range list {
		if e.count >= int32(e.options.LimitSize) {
			e.limit = true
			return nil
		}
		e.offset++
		cell, err := excelize.CoordinatesToCellName(1, e.offset)
		if err != nil {
			glog.Warning(ctx, "export excel CoordinatesToCellName error:", err.Error())
			return err
		}
		BodyRow := make([]interface{}, 0)
		// fix: default json tag name to custom tag name
		mapObj := gconv.Map(item, gconv.MapOption{Tags: []string{e.options.TagName}, OmitEmpty: true})

		for k, v := range e.fieldList {
			col := excelize.Cell{StyleID: e.bodyStyleId, Value: mapObj[v]}
			if e.statusEnums[v] != nil {
				// 状态翻译
				col.Value = e.statusEnums[v][gconv.String(mapObj[v])]
			}
			// 图片处理
			if e.options.PictureFunc != nil && InSlice(v, e.options.PictureKeys) {
				imgPath := e.options.PictureFunc(ctx, gconv.String(mapObj[v]))
				colName, err := excelize.CoordinatesToCellName(k+1, e.offset)
				if err != nil {
					glog.Warning(ctx, "export excel CoordinatesToCellName error:", err.Error())
					return err
				}
				e.pictureMap[colName] = imgPath
				col.Value = ""
			}
			BodyRow = append(BodyRow, col)
		}

		if err = e.streamWriter.SetRow(cell, BodyRow); err != nil {
			glog.Warning(ctx, "export excel body SetRow error:", err.Error())
			return err
		}
		atomic.AddInt32(&e.count, 1)
	}
	return nil
}

func (e *Export) after(ctx context.Context) (err error) {
	// 5. Close
	if err = e.excel.Close(); err != nil {
		glog.Warning(ctx, "export excel Close error:", err.Error())
		return err
	}
	return nil
}
func (e *Export) lang(ctx context.Context, key string) string {
	if e.options.i18n != nil {
		return e.options.i18n.Translate(ctx, key)
	}
	return key
}

func (e *Export) Run() (err error) {
	err = e.before(e.ctx)
	if err != nil {
		if e.options.ErrorFunc != nil {
			return e.options.ErrorFunc(e.ctx, err)
		}
		return err
	}
	err = e.processor(e.ctx)
	if err != nil {
		if e.options.ErrorFunc != nil {
			return e.options.ErrorFunc(e.ctx, err)
		}
		return err
	}
	defer func() {
		err = e.after(e.ctx)
		if err != nil {
			if e.options.ErrorFunc != nil {
				_ = e.options.ErrorFunc(e.ctx, err)
			} else {
				glog.Warning(e.ctx, "export excel after error:", err.Error())
			}
			return
		}
	}()

	return nil
}

// IsEmpty returns true if the given value is empty
func isEmpty(value reflect.Value) bool {
	zero := reflect.Zero(value.Type())
	return reflect.DeepEqual(value.Interface(), zero.Interface())
}

// GetNonEmptyFields returns a map of non-empty fields of a struct
func GetNonEmptyFields(obj interface{}, tagName string) (map[string]any, error) {
	t := reflect.TypeOf(obj)
	v := reflect.ValueOf(obj)
	if t.Kind() != reflect.Struct && (t.Kind() == reflect.Ptr && (t.Elem().Kind() != reflect.Struct && t.Elem().Kind() != reflect.Slice)) {
		return nil, fmt.Errorf("obj must be a struct or a pointer to a struct")
	}

	nonEmptyFields := make(map[string]any)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if v.Kind() == reflect.Slice {
		if v.Len() <= 0 {
			return nil, fmt.Errorf("obj must be a slice len than 0")
		}
		// 获取切片元素的反射值
		v = v.Index(0)
		t = v.Type()
		if (v.Kind() == reflect.Ptr && v.Elem().Kind() == reflect.Struct) || (v.Kind() == reflect.Interface) {
			// 获取结构体的类型
			t = v.Elem().Type()
			v = v.Elem()
		}
		if t.Kind() != reflect.Struct && t.Kind() != reflect.Interface {
			return nil, fmt.Errorf("obj must be a slice of struct or interface")
		}
	}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get(tagName)
		if tag != "" && tag != "-" {
			value := v.Field(i)
			if value.IsValid() && value.CanInterface() && !isEmpty(value) {
				nonEmptyFields[tag] = value.Interface()
			}
		}
	}
	return nonEmptyFields, nil
}

// GetTags returns a slice of any tags of a struct
func GetTags(obj any, tagName string) []string {
	t := reflect.TypeOf(obj)
	v := reflect.ValueOf(obj)
	if t.Kind() != reflect.Struct && (t.Kind() == reflect.Ptr && (t.Elem().Kind() != reflect.Struct && t.Elem().Kind() != reflect.Slice)) {
		return nil
	}
	tags := make([]string, 0)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if v.Kind() == reflect.Slice {
		if v.Len() <= 0 {
			return nil
		}
		// 获取切片元素的反射值
		v = v.Index(0)
		t = v.Type()
		if (v.Kind() == reflect.Ptr && v.Elem().Kind() == reflect.Struct) || (v.Kind() == reflect.Interface) {
			// 获取结构体的类型
			t = v.Elem().Type()
			v = v.Elem()
		}
		if t.Kind() != reflect.Struct && t.Kind() != reflect.Interface {
			return nil
		}
	}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get(tagName)
		if tag != "" && tag != "-" {
			tags = append(tags, tag)
		}
	}

	return tags
}

// GetTagsMap returns a map of any tags of a struct
func GetTagsMap(obj any, tagName, vTagName string) map[string]string {
	t := reflect.TypeOf(obj)
	v := reflect.ValueOf(obj)
	if t.Kind() != reflect.Struct && (t.Kind() == reflect.Ptr && (t.Elem().Kind() != reflect.Struct && t.Elem().Kind() != reflect.Slice)) {
		return nil
	}

	tagsValue := make(map[string]string, 0)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if v.Kind() == reflect.Slice {
		if v.Len() <= 0 {
			return nil
		}
		// 获取切片元素的反射值
		v = v.Index(0)
		t = v.Type()
		if (v.Kind() == reflect.Ptr && v.Elem().Kind() == reflect.Struct) || (v.Kind() == reflect.Interface) {
			// 获取结构体的类型
			t = v.Elem().Type()
			v = v.Elem()
		}
		if t.Kind() != reflect.Struct && t.Kind() != reflect.Interface {
			return nil
		}
	}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get(tagName)
		if tag != "" && tag != "-" {
			value := field.Tag.Get(vTagName)
			tagsValue[tag] = value
		}
	}

	return tagsValue
}

// InSlice returns true if the needle string is found in the haystack slice
func InSlice(needle string, haystack []string) bool {
	for _, item := range haystack {
		if item == needle {
			return true
		}
	}
	return false
}

func IsSlice(obj any) bool {
	t := reflect.TypeOf(obj)
	if t == nil {
		return false
	}
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() == reflect.Slice {
		return true
	}
	return false
}

```
`pkg/export_test.go`:

```go
package pkg

import (
	"reflect"
	"testing"
)

func TestGetNonEmptyFields(t *testing.T) {
	type MyStruct struct {
		Field1 string `json:"field1" dc:"测试1"`
		Field2 int    `json:"field2" dc:"测试2"`
	}
	type args struct {
		obj     interface{}
		tagName string
	}
	tests := []struct {
		name    string
		args    args
		want    map[string]interface{}
		wantErr bool
	}{
		{name: "a struct", args: args{obj: MyStruct{Field1: "value1", Field2: 10}, tagName: "json"}, want: map[string]interface{}{"field1": "value1", "field2": 10}},
		{name: "pointer to a struct", args: args{obj: &MyStruct{Field1: "value1", Field2: 10}, tagName: "json"}, want: map[string]interface{}{"field1": "value1", "field2": 10}},
		{name: "pointer to a slice", args: args{obj: &[]MyStruct{{Field1: "value1", Field2: 10}}, tagName: "json"}, want: map[string]interface{}{"field1": "value1", "field2": 10}},
		{name: "a slice", args: args{obj: []MyStruct{{Field1: "value1", Field2: 10}}, tagName: "json"}, want: map[string]interface{}{"field1": "value1", "field2": 10}},
		{name: "a slice and pointer to a struct", args: args{obj: []*MyStruct{{Field1: "value1", Field2: 10}}, tagName: "json"}, want: map[string]interface{}{"field1": "value1", "field2": 10}},
		{name: "pointer to a slice and pointer to a struct", args: args{obj: &[]*MyStruct{{Field1: "value1", Field2: 10}}, tagName: "json"}, want: map[string]interface{}{"field1": "value1", "field2": 10}},
		{name: "pointer to a slice not struct", args: args{obj: &[]int{1, 2, 3}, tagName: "json"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetNonEmptyFields(tt.args.obj, tt.args.tagName)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetNonEmptyFields() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetNonEmptyFields() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetTagsMap(t *testing.T) {
	type MyStruct struct {
		Field1 string `json:"field1" dc:"测试1"`
		Field2 int    `json:"field2" dc:"测试2"`
	}
	type args struct {
		obj      interface{}
		tagName  string
		vTagName string
	}
	tests := []struct {
		name    string
		args    args
		want    map[string]string
		wantNil bool
	}{
		{name: "a struct", args: args{obj: MyStruct{Field1: "value1", Field2: 10}, tagName: "json", vTagName: "dc"}, want: map[string]string{"field1": "测试1", "field2": "测试2"}},
		{name: "pointer to a struct", args: args{obj: &MyStruct{Field1: "value1", Field2: 10}, tagName: "json", vTagName: "dc"}, want: map[string]string{"field1": "测试1", "field2": "测试2"}},
		{name: "pointer to a slice", args: args{obj: &[]MyStruct{{Field1: "value1", Field2: 10}}, tagName: "json", vTagName: "dc"}, want: map[string]string{"field1": "测试1", "field2": "测试2"}},
		{name: "a slice", args: args{obj: []MyStruct{{Field1: "value1", Field2: 10}}, tagName: "json", vTagName: "dc"}, want: map[string]string{"field1": "测试1", "field2": "测试2"}},
		{name: "a slice and pointer to a struct", args: args{obj: []*MyStruct{{Field1: "value1", Field2: 10}}, tagName: "json", vTagName: "dc"}, want: map[string]string{"field1": "测试1", "field2": "测试2"}},
		{name: "pointer to a slice and pointer to a struct", args: args{obj: &[]*MyStruct{{Field1: "value1", Field2: 10}}, tagName: "json", vTagName: "dc"}, want: map[string]string{"field1": "测试1", "field2": "测试2"}},
		{name: "pointer to a slice not struct", args: args{obj: &[]int{1, 2, 3}, tagName: "json", vTagName: "dc"}, want: nil, wantNil: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetTagsMap(tt.args.obj, tt.args.tagName, tt.args.vTagName)
			if (got == nil) != tt.wantNil {
				t.Errorf("GetNonEmptyFields(), wantNil %v", tt.wantNil)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetTagsMap() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsSlice(t *testing.T) {
	type MyStruct struct {
		Field1 string `json:"field1" dc:"测试1"`
		Field2 int    `json:"field2" dc:"测试2"`
	}
	type args struct {
		obj interface{}
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{name: "a struct", args: args{obj: MyStruct{Field1: "value1", Field2: 10}}, want: false},
		{name: "a slice", args: args{obj: []int{1, 2, 3}}, want: true},
		{name: "pointer to a slice", args: args{obj: &[]int{1, 2, 3}}, want: true},
		{name: "pointer to a slice", args: args{obj: &[]MyStruct{{Field1: "value1", Field2: 10}}}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsSlice(tt.args.obj); got != tt.want {
				t.Errorf("IsSlice() = %v, want %v", got, tt.want)
			}
		})
	}
}

```
`pkg/file.go`:

```go
package pkg

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

func PathCreate(dir string) error {
	return os.MkdirAll(dir, os.ModePerm)
}

// PathExist 判断目录是否存在
func PathExist(addr string) bool {
	s, err := os.Stat(addr)
	if err != nil {
		log.Println(err)
		return false
	}
	return s.IsDir()
}

func FileCreate(content bytes.Buffer, name string) {
	file, err := os.Create(name)
	if err != nil {
		log.Println(err)
	}
	_, err = file.WriteString(content.String())
	if err != nil {
		log.Println(err)
	}
	err = file.Close()
	if err != nil {
		log.Println(err)
		return
	}
}

type ReplaceHelper struct {
	Root    string //路径
	OldText string //需要替换的文本
	NewText string //新的文本
}

func (h *ReplaceHelper) DoWork() error {
	return filepath.Walk(h.Root, h.walkCallback)
}

func (h ReplaceHelper) walkCallback(path string, f os.FileInfo, err error) error {

	if err != nil {
		return err
	}
	if f == nil {
		return nil
	}
	if f.IsDir() {
		log.Println("DIR:", path)
		return nil
	}

	//文件类型需要进行过滤

	buf, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content := string(buf)
	log.Printf("h.OldText: %s \n", h.OldText)
	log.Printf("h.NewText: %s \n", h.NewText)

	//替换
	newContent := strings.Replace(content, h.OldText, h.NewText, -1)

	//重新写入
	err = os.WriteFile(path, []byte(newContent), 0)
	if err != nil {
		return err
	}

	return err
}

func FileMonitoringById(ctx context.Context, filePth string, id string, group string, hookfn func(context.Context, string, string, []byte)) {
	f, err := os.Open(filePth)
	if err != nil {
		log.Fatalln(err)
	}
	defer func(f *os.File) {
		err = f.Close()
		if err != nil {
			log.Println(err)
		}
	}(f)

	rd := bufio.NewReader(f)
	_, err = f.Seek(0, 2)
	if err != nil {
		log.Println(err)
	}
	for {
		if ctx.Err() != nil {
			break
		}
		line, err := rd.ReadBytes('\n')
		// 如果是文件末尾不返回
		if err == io.EOF {
			time.Sleep(500 * time.Millisecond)
			continue
		} else if err != nil {
			log.Fatalln(err)
		}
		go hookfn(ctx, id, group, line)
	}
}

// GetFileSize 获取文件大小
func GetFileSize(filename string) int64 {
	var result int64
	err := filepath.Walk(filename, func(path string, f os.FileInfo, err error) error {
		result = f.Size()
		return nil
	})
	if err != nil {
		return 0
	}
	return result
}

// GetCurrentPath 获取当前路径，比如：E:/abc/data/test
func GetCurrentPath() string {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
	}
	return strings.Replace(dir, "\\", "/", -1)
}

// SaveUploadedFile uploads the form file to specific dst.
func SaveUploadedFile(file *multipart.FileHeader, dst string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer func(src multipart.File) {
		_ = src.Close()
	}(src)

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func(out *os.File) {
		_ = out.Close()
	}(out)

	_, err = io.Copy(out, src)
	return err
}

func Get() []string {
	ext := []string{
		"ase",
		"art",
		"bmp",
		"blp",
		"cd5",
		"cit",
		"cpt",
		"cr2",
		"cut",
		"dds",
		"dib",
		"djvu",
		"egt",
		"exif",
		"gif",
		"gpl",
		"grf",
		"icns",
		"ico",
		"iff",
		"jng",
		"jpeg",
		"jpg",
		"jfif",
		"jp2",
		"jps",
		"lbm",
		"max",
		"miff",
		"mng",
		"msp",
		"nitf",
		"ota",
		"pbm",
		"pc1",
		"pc2",
		"pc3",
		"pcf",
		"pcx",
		"pdn",
		"pgm",
		"PI1",
		"PI2",
		"PI3",
		"pict",
		"pct",
		"pnm",
		"pns",
		"ppm",
		"psb",
		"psd",
		"pdd",
		"psp",
		"px",
		"pxm",
		"pxr",
		"qfx",
		"raw",
		"rle",
		"sct",
		"sgi",
		"rgb",
		"int",
		"bw",
		"tga",
		"tiff",
		"tif",
		"vtf",
		"xbm",
		"xcf",
		"xpm",
		"3dv",
		"amf",
		"ai",
		"awg",
		"cgm",
		"cdr",
		"cmx",
		"dxf",
		"e2d",
		"egt",
		"eps",
		"fs",
		"gbr",
		"odg",
		"svg",
		"stl",
		"vrml",
		"x3d",
		"sxd",
		"v2d",
		"vnd",
		"wmf",
		"emf",
		"art",
		"xar",
		"png",
		"webp",
		"jxr",
		"hdp",
		"wdp",
		"cur",
		"ecw",
		"iff",
		"lbm",
		"liff",
		"nrrd",
		"pam",
		"pcx",
		"pgf",
		"sgi",
		"rgb",
		"rgba",
		"bw",
		"int",
		"inta",
		"sid",
		"ras",
		"sun",
		"tga",
	}
	return ext
}

// GetSize 获取文件大小
func GetSize(f multipart.File) (int, error) {
	content, err := io.ReadAll(f)
	return len(content), err
}

// GetExt 获取文件后缀
func GetExt(fileName string) string {
	return path.Ext(fileName)
}

// CheckExist 检查文件是否存在
func CheckExist(src string) bool {
	_, err := os.Stat(src)

	return os.IsNotExist(err)
}

// CheckPermission 检查文件权限
func CheckPermission(src string) bool {
	_, err := os.Stat(src)

	return os.IsPermission(err)
}

// IsNotExistMkDir 检查文件夹是否存在
// 如果不存在则新建文件夹
func IsNotExistMkDir(src string) error {
	if exist := !CheckExist(src); exist == false {
		if err := MkDir(src); err != nil {
			return err
		}
	}

	return nil
}

// MkDir 新建文件夹
func MkDir(src string) error {
	err := os.MkdirAll(src, os.ModePerm)
	if err != nil {
		return err
	}

	return nil
}

// Open 打开文件
func Open(name string, flag int, perm os.FileMode) (*os.File, error) {
	f, err := os.OpenFile(name, flag, perm)
	if err != nil {
		return nil, err
	}

	return f, nil
}

// GetImgType 获取Img文件类型
func GetImgType(p string) (string, error) {
	file, err := os.Open(p)

	if err != nil {
		log.Println(err)
		os.Exit(1)
	}

	buff := make([]byte, 512)

	_, err = file.Read(buff)

	if err != nil {
		log.Println(err)
		os.Exit(1)
	}

	filetype := http.DetectContentType(buff)

	ext := Get()

	for i := 0; i < len(ext); i++ {
		if strings.Contains(ext[i], filetype[6:]) {
			return filetype, nil
		}
	}

	return "", errors.New("invalid image type")
}

// GetType 获取文件类型
func GetType(p string) (string, error) {
	file, err := os.Open(p)

	if err != nil {
		log.Println(err)
		os.Exit(1)
	}

	buff := make([]byte, 512)

	_, err = file.Read(buff)

	if err != nil {
		log.Println(err)
	}

	filetype := http.DetectContentType(buff)

	return filetype, nil
}

```
`pkg/go.mod`:

```mod
module github.com/mkrss/plus-core/pkg/v2

go 1.27.3

replace (
	github.com/mkrss/plus-core/core/v2 => ../core
	github.com/mkrss/plus-core/sdk/v2 => ../sdk
)

require (
	github.com/gogf/gf/v2 v2.10.6
	github.com/google/uuid v1.6.0
	github.com/gorilla/websocket v1.5.4-0.20240701034025-d67f41855da4
	github.com/mkrss/plus-core/core/v2 v2.0.82
	github.com/mkrss/plus-core/sdk/v2 v2.0.119
	github.com/mkrss/rabbitmq-go v1.0.18
	github.com/mojocn/base64Captcha v1.3.8
	github.com/skip2/go-qrcode v0.0.0-20200617195104-da1b6568686e
	github.com/stretchr/testify v1.12.1
	github.com/xuri/excelize/v2 v2.11.1
	golang.org/x/time v0.16.0
	gopkg.in/Acconut/lockfile.v1 v1.1.0
)

require (
	github.com/BurntSushi/toml v1.6.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/clbanning/mxj/v2 v2.7.0 // indirect
	github.com/clipperhouse/displaywidth v0.11.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/emirpasic/gods/v2 v2.0.0-alpha // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/goccy/go-json v0.12.0 // indirect
	github.com/golang/freetype v0.0.0-20170609003504-e2365dfdc4a0 // indirect
	github.com/grokify/html-strip-tags-go v0.1.0 // indirect
	github.com/magiconair/properties v1.18.13 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mattn/go-runewidth v0.0.31 // indirect
	github.com/olekukonko/cat v0.0.0-20250911104152-50322a0618f6 // indirect
	github.com/olekukonko/errors v1.3.0 // indirect
	github.com/olekukonko/ll v0.1.9 // indirect
	github.com/olekukonko/tablewriter v1.1.5 // indirect
	github.com/rabbitmq/amqp091-go v1.17.0 // indirect
	github.com/richardlehane/mscfb v1.0.10 // indirect
	github.com/richardlehane/msoleps v1.0.6 // indirect
	github.com/tiendc/go-deepcopy v1.7.2 // indirect
	github.com/xuri/efp v0.0.3-0.20260924042702-217b81952dec // indirect
	github.com/xuri/nfp v0.0.2-0.20250530014748-2ddeb826f9a9 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/crypto v0.60.0 // indirect
	golang.org/x/image v0.48.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

```
`pkg/goauth/goauth.go`:

```go
package goauth

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"time"
)

// Much of this code assumes int == int64, which probably is not the case.

// ComputeCode computes the response code for a 64-bit challenge 'value' using the secret 'secret'.
// To avoid breaking compatibility with the previous API, it returns an invalid code (-1) when an error occurs,
// but does not silently ignore them (it forces a mismatch so the code will be rejected).
func ComputeCode(secret string, value int64) int {

	key, err := base32.StdEncoding.DecodeString(secret)
	if err != nil {
		return -1
	}

	hash := hmac.New(sha1.New, key)
	err = binary.Write(hash, binary.BigEndian, value)
	if err != nil {
		return -1
	}
	h := hash.Sum(nil)

	offset := h[19] & 0x0f

	truncated := binary.BigEndian.Uint32(h[offset : offset+4])

	truncated &= 0x7fffffff
	code := truncated % 1000000

	return int(code)
}

// ErrInvalidCode indicate the supplied one-time code was not valid
var ErrInvalidCode = errors.New("invalid code")

// OTPConfig is a one-time-password configuration.  This object will be modified by calls to
// Authenticate and should be saved to ensure the codes are in fact only used
// once.
type OTPConfig struct {
	Secret        string // 80-bit base32 encoded string of the user's secret
	WindowSize    int    // valid range: technically 0..100 or so, but beyond 3-5 is probably bad security
	HotpCounter   int    // the current otp counter.  0 if the user uses time-based codes instead.
	DisallowReuse []int  // timestamps in the current window unavailable for re-use
	ScratchCodes  []int  // an array of 8-digit numeric codes that can be used to log in
	UTC           bool   // use UTC for the timestamp instead of local time
}

func (c *OTPConfig) checkScratchCodes(code int) bool {

	for i, v := range c.ScratchCodes {
		if code == v {
			// remove this code from the list of valid ones
			l := len(c.ScratchCodes) - 1
			c.ScratchCodes[i] = c.ScratchCodes[l] // copy last element over this element
			c.ScratchCodes = c.ScratchCodes[0:l]  // and trim the list length by 1
			return true
		}
	}

	return false
}

func (c *OTPConfig) checkHotpCode(code int) bool {

	for i := 0; i < c.WindowSize; i++ {
		if ComputeCode(c.Secret, int64(c.HotpCounter+i)) == code {
			c.HotpCounter += i + 1
			// We don't check for overflow here, which means you can only authenticate 2^63 times
			// After that, the counter is negative and the above 'if' test will fail.
			// This matches the behaviour of the PAM module.
			return true
		}
	}

	// we must always advance the counter if we tried to authenticate with it
	c.HotpCounter++
	return false
}

func (c *OTPConfig) checkTotpCode(t0, code int) bool {

	minT := t0 - (c.WindowSize / 2)
	maxT := t0 + (c.WindowSize / 2)
	for t := minT; t <= maxT; t++ {
		if ComputeCode(c.Secret, int64(t)) == code {

			if c.DisallowReuse != nil {
				for _, timeCode := range c.DisallowReuse {
					if timeCode == t {
						return false
					}
				}

				// code hasn't been used before
				c.DisallowReuse = append(c.DisallowReuse, t)

				// remove all time codes outside the valid window
				sort.Ints(c.DisallowReuse)
				min := 0
				for c.DisallowReuse[min] < minT {
					min++
				}
				// FIXME: check we don't have an off-by-one error here
				c.DisallowReuse = c.DisallowReuse[min:]
			}

			return true
		}
	}

	return false
}

// Authenticate a one-time-password against the given OTPConfig
// Returns true/false if the authentication was successful.
// Returns error if the password is incorrectly formatted (not a zero-padded 6 or non-zero-padded 8 digit number).
func (c *OTPConfig) Authenticate(password string) (bool, error) {

	var scratch bool

	switch {
	case len(password) == 6 && password[0] >= '0' && password[0] <= '9':
		break
	case len(password) == 8 && password[0] >= '1' && password[0] <= '9':
		scratch = true
		break
	default:
		return false, ErrInvalidCode
	}

	code, err := strconv.Atoi(password)

	if err != nil {
		return false, ErrInvalidCode
	}

	if scratch {
		return c.checkScratchCodes(code), nil
	}

	// we have a counter value we can use
	if c.HotpCounter > 0 {
		return c.checkHotpCode(code), nil
	}

	var t0 int
	// assume we're on Time-based OTP
	if c.UTC {
		t0 = int(time.Now().UTC().Unix() / 30)
	} else {
		t0 = int(time.Now().Unix() / 30)
	}
	return c.checkTotpCode(t0, code), nil
}

// ProvisionURI generates a URI that can be turned into a QR code to configure
// a Google Authenticator mobile app.
func (c *OTPConfig) ProvisionURI(user string) string {
	return c.ProvisionURIWithIssuer(user, "")
}

// ProvisionURIWithIssuer generates a URI that can be turned into a QR code
// to configure a Google Authenticator mobile app. It respects the recommendations
// on how to avoid conflicting accounts.
//
// See https://github.com/google/google-authenticator/wiki/Conflicting-Accounts
func (c *OTPConfig) ProvisionURIWithIssuer(user string, issuer string) string {
	auth := "totp/"
	q := make(url.Values)
	if c.HotpCounter > 0 {
		auth = "hotp/"
		q.Add("counter", strconv.Itoa(c.HotpCounter))
	}
	q.Add("secret", c.Secret)
	if issuer != "" {
		q.Add("issuer", issuer)
		auth += issuer + ":"
	}

	return "otpauth://" + auth + user + "?" + q.Encode()
}

```
`pkg/int.go`:

```go
package pkg

import "math"

func Round(f float64, n int) float64 {
	pow10_n := math.Pow10(n)
	return math.Trunc((f+0.5/pow10_n)*pow10_n) / pow10_n // TODO +0.5 是为了四舍五入，如果不希望这样去掉这个
}

```
`pkg/ip.go`:

```go
package pkg

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"net"
)

const (
	UserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.114 Safari/537.36"
)

type LocationResp struct {
	Status      string  `json:"status"` // success
	Country     string  `json:"country"`
	CountryCode string  `json:"countryCode"`
	Region      string  `json:"region"`
	RegionName  string  `json:"regionName"`
	City        string  `json:"city"`
	Zip         string  `json:"zip"`
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	Timezone    string  `json:"timezone"`
	Isp         string  `json:"isp"`
	Org         string  `json:"org"`
	As          string  `json:"as"`
	Query       string  `json:"query"`
}

// HasLocalIPAddr 检测 IP 地址字符串是否是内网地址
func HasLocalIPAddr(ip string) bool {
	return HasLocalIP(net.ParseIP(ip))
}

// HasLocalIP 检测 IP 地址是否是内网地址
// 通过直接对比ip段范围效率更高
func HasLocalIP(ip net.IP) bool {
	if ip.IsLoopback() {
		return true
	}

	ip4 := ip.To4()
	if ip4 == nil {
		return false
	}

	return ip4[0] == 10 || // 10.0.0.0/8
		(ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31) || // 172.16.0.0/12
		(ip4[0] == 169 && ip4[1] == 254) || // 169.254.0.0/16
		(ip4[0] == 192 && ip4[1] == 168) // 192.168.0.0/16
}

// GetLocation 获取外网ip地址
func GetLocation(ctx context.Context, ip string) string {
	if HasLocalIPAddr(ip) || ip == "localhost" {
		return "内部IP"
	}
	url := fmt.Sprintf("http://ip-api.com/json/%s?lang=zh-CN", ip)
	c := g.Client().SetHeader("User-Agent", UserAgent)

	var res LocationResp
	err := c.PostVar(ctx, url).Scan(&res)
	if err != nil {
		glog.Errorf(ctx, "post remote api error: %s\n", err.Error())
		return ""
	}
	glog.Debug(ctx, "rpc request ip location result:", res)
	return fmt.Sprintf("%s-%s-%s-%s", res.Country, res.City, res.RegionName, res.Isp)
}

// GetLocalHost 获取局域网ip地址
func GetLocalHost() string {
	netInterfaces, err := net.Interfaces()
	if err != nil {
		fmt.Println("net.Interfaces failed, err:", err.Error())
	}

	for i := 0; i < len(netInterfaces); i++ {
		if (netInterfaces[i].Flags & net.FlagUp) != 0 {
			addrs, _ := netInterfaces[i].Addrs()

			for _, address := range addrs {
				if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
					if ipnet.IP.To4() != nil {
						return ipnet.IP.String()
					}
				}
			}
		}

	}
	return ""
}

```
`pkg/openid.go`:

```go
package pkg

import (
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type OpenId struct {
	Key  string `json:"key"`   // 密匙
	KeyA string `json:"key_a"` // 密匙a会参与加解密
	KeyB string `json:"key_b"` // 密匙b会用来做数据完整性验证
	//KeyC   string `json:"key_c"`  // 密匙c用于变化生成的密文
	Salt   string `json:"salt"`   // salt
	Expiry int    `json:"expiry"` // 过期时间
	KeyLen int    `json:"key_len"`
}

func NewOpenId(keyA, keyB, salt string) *OpenId {
	return &OpenId{
		KeyA:   keyA,
		KeyB:   keyB,
		Salt:   salt,
		KeyLen: 4,
	}
}

func NewOpenIdWithKey(key string) *OpenId {
	keyHash := md5.Sum([]byte(key))
	keyA := fmt.Sprintf("%x", md5.Sum(keyHash[:16]))
	keyB := fmt.Sprintf("%x", md5.Sum(keyHash[16:]))
	//salt := fmt.Sprintf("%x", md5.Sum([]byte(time.Now().String())))
	salt := fmt.Sprintf("%x", keyHash)
	return &OpenId{
		Key:    key,
		KeyA:   keyA,
		KeyB:   keyB,
		Salt:   salt,
		KeyLen: 4,
	}
}

func (s *OpenId) Encode(userId int64) (string, error) {
	authcode, err := s.encode(fmt.Sprintf("%d", userId))
	if err != nil {
		return "", err
	}
	encoded := s.encodeURI(authcode)
	return strings.ReplaceAll(encoded, "%", "_"), nil
}

func (s *OpenId) encode(str string) (string, error) {
	keyC := s.substr(s.Salt, len(s.Salt)-s.KeyLen, s.KeyLen)
	cryptKey := s.KeyA + s.md5Str(s.KeyA+keyC)
	cryptKeyLen := len(cryptKey)
	expiryStr := ""
	if s.Expiry == 0 {
		expiryStr = s.sprintf(s.Expiry)
	} else {
		expiryStr = s.sprintf(s.Expiry + int(time.Now().Unix()))
	}
	str1 := expiryStr + s.substr(s.md5Str(str+s.KeyB), 0, 16) + str
	str1Len := len(str1)
	result := s.core(cryptKey, cryptKeyLen, str1, str1Len)
	return keyC + strings.ReplaceAll(base64.StdEncoding.EncodeToString([]byte(result)), "=", ""), nil
}

func (s *OpenId) Decode(OpenID string) (string, error) {
	OpenID = strings.ReplaceAll(OpenID, "_", "%")
	decoded, err := s.decodeURI(OpenID)
	if err != nil {
		return "", err
	}
	return s.decode(decoded)
}

func (s *OpenId) decode(str string) (string, error) {
	if len(str) <= s.KeyLen {
		return "", fmt.Errorf("invalid openid: %s", str)
	}
	keyC := str[:s.KeyLen]
	cryptKey := s.KeyA + s.md5Str(s.KeyA+keyC)
	cryptKeyLen := len(cryptKey)
	str1 := ""
	if len(str) <= 4 {
		return "", fmt.Errorf("invalid openid: %s", str)
	}
	base, err := s.base64Decode(str[4:])
	if err != nil {
		return "", err
	}
	str1 = string(base)
	str1Len := len(str1)
	result := s.core(cryptKey, cryptKeyLen, str1, str1Len)
	if len(result) <= 26 {
		return "", fmt.Errorf("invalid openid: %s", str)
	}
	return result[26:], nil
}

func (s *OpenId) authCode(str, operation, key string, expiry int) (string, error) {
	keyC := ""
	if operation == "DECODE" {
		keyC = str[:s.KeyLen]
	} else {
		keyC = s.substr(s.Salt, len(s.Salt)-s.KeyLen, s.KeyLen)
	}
	cryptKey := s.KeyA + s.md5Str(s.KeyA+keyC)
	cryptKeyLen := len(cryptKey)
	str1 := ""
	if operation == "DECODE" {
		base, err := s.base64Decode(str[4:])
		if err != nil {
			return "", err
		}
		str1 = string(base)
	} else {
		expiryStr := ""
		if expiry == 0 {
			expiryStr = s.sprintf(expiry)
		} else {
			expiryStr = s.sprintf(expiry + int(time.Now().Unix()))
		}
		str1 = expiryStr + s.substr(s.md5Str(str+s.KeyB), 0, 16) + str
	}
	str1Len := len(str1)
	result := s.core(cryptKey, cryptKeyLen, str1, str1Len)

	if operation == "DECODE" {
		return result[26:], nil
	} else {
		return keyC + strings.ReplaceAll(base64.StdEncoding.EncodeToString([]byte(result)), "=", ""), nil
	}
}

func (s *OpenId) core(cryptKey string, cryptKeyLen int, str1 string, str1Len int) string {
	boxs := make([]int, 256)
	for i := 0; i < 256; i++ {
		boxs[i] = i
	}
	randKeys := s.genRandKey([]byte(cryptKey), cryptKeyLen)
	randBox := s.randBoxs(0, 0, 256, boxs, randKeys)

	result := s.coreEncode(0, 0, 0, []byte(str1), str1Len, 256, randBox)
	return string(result)
}

func (s *OpenId) genRandKey(cryptKey []byte, keyLen int) []int {
	randKey := make([]int, 256)
	for i := 0; i < 256; i++ {
		randKey[i] = int(cryptKey[i%keyLen])
	}
	return randKey
}

func (s *OpenId) randBoxs(j, i, max int, boxs, randKeys []int) []int {
	if i == max {
		return boxs
	}
	boxsi := boxs[i]
	randKeysi := randKeys[i]
	jj := (j + boxsi + randKeysi) % max
	tmp := boxsi
	boxs[i] = boxs[jj]
	boxs[jj] = tmp
	return s.randBoxs(jj, i+1, max, boxs, randKeys)
}

func (s *OpenId) encodeURI(input string) string {
	encodedURI := url.QueryEscape(input)
	return encodedURI
}

func (s *OpenId) decodeURI(encodedURI string) (string, error) {
	decodedURI, err := url.QueryUnescape(encodedURI)
	if err != nil {
		return "", err
	}
	return decodedURI, nil
}

func (s *OpenId) md5Str(str string) string {
	hash := md5.Sum([]byte(str))
	return fmt.Sprintf("%x", hash)
}

func (s *OpenId) sprintf(Expiry int) string {
	return fmt.Sprintf("%010d", Expiry)
}

func (s *OpenId) substr(str string, offset int, length int) string {
	if offset < 0 || offset >= len(str) || length <= 0 {
		return ""
	}

	end := offset + length
	if end > len(str) {
		end = len(str)
	}

	return str[offset:end]
}

func (s *OpenId) coreEncode(a, j, i int, str []byte, strLen, max int, boxs []int) []byte {
	if i == strLen {
		return str
	}
	aa := (a + 1) % max
	boxa := boxs[aa]
	jj := (j + boxa) % max
	tmp := boxa
	boxs[aa] = boxs[jj]
	boxs[jj] = tmp
	boxaa := boxs[aa]
	boxj := boxs[jj]
	n := (boxaa + boxj) % max
	boxn := boxs[n]
	str[i] = str[i] ^ byte(boxn)
	return s.coreEncode(aa, jj, i+1, str, strLen, max, boxs)
}

func (s *OpenId) base64Decode(encode string) ([]byte, error) {
	l := len(encode)
	m := l % 4
	padding := strings.Repeat("=", 4-m)

	if m == 0 {
		return base64.StdEncoding.DecodeString(encode)
	}
	// Ensure the input string is a multiple of 4 by padding with '=' characters
	encoded := encode + padding

	return base64.StdEncoding.DecodeString(encoded)
}

```
`pkg/openid_test.go`:

```go
package pkg

import (
	"testing"
)

func TestOpenIdWithKeyEncode(t *testing.T) {
	var tests = []struct {
		Key    string
		userId int64
		result string
	}{
		{"8a6f2805b4515ac12058e79e66539be9", 1, "2fb9GnkjEMA4qlb7BRxz3nuRG50_2BgJ_2BbP91T6V4T"},
		{"8a6f2805b4515ac12058e79e66539be9", 2, "2fb9GnkjEMA4qlb7BUop2X7AG508icmdP9xd7FAQ"},
		{"8a6f2805b4515ac12058e79e66539be9", 3, "2fb9GnkjEMA4qlb7BRB6jiyRScFqhJ3HbN1Q7lER"},
		{"8a6f2805b4515ac12058e79e66539be9", 4, "2fb9GnkjEMA4qlb7BRx9iCmWFMpuhcrKbNJd6wIW"},
		{"8a6f2805b4515ac12058e79e66539be9", 5, "2fb9GnkjEMA4qlb7BU8tji2QT5xr15vOOthT7QMX"},
	}
	for _, test := range tests {
		open := NewOpenIdWithKey(test.Key)
		openId, err := open.Encode(test.userId)
		if err != nil {
			t.Error("open.Encode error:", err)
		}
		t.Log(openId)
		if openId != test.result {
			t.Error(`open.Encode fail`, test.Key, openId)
		}
	}
}

func TestOpenIdWithKeyDecode(t *testing.T) {
	var tests = []struct {
		Key    string
		userId string
		result string
	}{
		{"8a6f2805b4515ac12058e79e66539be9", "1", "2fb9GnkjEMA4qlb7BRxz3nuRG50_2BgJ_2BbP91T6V4T"},
		{"8a6f2805b4515ac12058e79e66539be9", "2", "2fb9GnkjEMA4qlb7BUop2X7AG508icmdP9xd7FAQ"},
		{"8a6f2805b4515ac12058e79e66539be9", "3", "2fb9GnkjEMA4qlb7BRB6jiyRScFqhJ3HbN1Q7lER"},
		{"8a6f2805b4515ac12058e79e66539be9", "4", "2fb9GnkjEMA4qlb7BRx9iCmWFMpuhcrKbNJd6wIW"},
		{"8a6f2805b4515ac12058e79e66539be9", "5", "2fb9GnkjEMA4qlb7BU8tji2QT5xr15vOOthT7QMX"},
	}
	for _, test := range tests {
		open := NewOpenIdWithKey(test.Key)
		userId, err := open.Decode(test.result)
		if err != nil {
			t.Error("open.Encode error:", err)
		}
		t.Log(userId)
		if userId != test.userId {
			t.Error(`open.Encode fail`, test.Key, userId)
		}
	}
}

func TestOpenIdEncode(t *testing.T) {
	var tests = []struct {
		KeyA   string
		KeyB   string
		Salt   string
		userId int64
		result string
	}{
		{"8a6f2805b4515ac12058e79e66539be9", "1929f008c8edbcf5756f95bf876466e7", "50f0b71156b779e16825b4e8df502727", 1, "2727fS7bOhnpJXQR9zWiSrNox3unuZJyae_2B5NwuS"},
		{"8a6f2805b4515ac12058e79e66539be9", "1929f008c8edbcf5756f95bf876466e7", "50f0b71156b779e16825b4e8df502727", 2, "2727fS7bOhnpJXQR9zT0Trhiw3ml6MByaOLlNwCR"},
		{"8a6f2805b4515ac12058e79e66539be9", "1929f008c8edbcf5756f95bf876466e7", "50f0b71156b779e16825b4e8df502727", 3, "2727fS7bOhnpJXQR9zagT7Nrk3nz75skP7_2B4NluQ"},
		{"8a6f2805b4515ac12058e79e66539be9", "1929f008c8edbcf5756f95bf876466e7", "50f0b71156b779e16825b4e8df502727", 4, "2727fS7bOhnpJXQR92D0TbJslSig5sUjarrtMQCX"},
		{"8a6f2805b4515ac12058e79e66539be9", "1929f008c8edbcf5756f95bf876466e7", "50f0b71156b779e16825b4e8df502727", 5, "2727fS7bOhnpJXQR9zb2HOU4lCT37pZ8beq5YAiW"},
	}
	for _, test := range tests {
		open := NewOpenId(test.KeyA, test.KeyB, test.Salt)
		openId, err := open.Encode(test.userId)
		if err != nil {
			t.Error("open.Encode error:", err)
		}
		t.Log(openId)
		if openId != test.result {
			t.Error(`open.Encode fail`, test.KeyA, test.KeyB, openId)
		}
	}
}

func TestOpenIdDecode(t *testing.T) {
	var tests = []struct {
		KeyA   string
		KeyB   string
		Salt   string
		userId string
		result string
	}{
		{"8a6f2805b4515ac12058e79e66539be9", "1929f008c8edbcf5756f95bf876466e7", "50f0b71156b779e16825b4e8df502727", "1", "2727fS7bOhnpJXQR9zWiSrNox3unuZJyae_2B5NwuS"},
		{"8a6f2805b4515ac12058e79e66539be9", "1929f008c8edbcf5756f95bf876466e7", "50f0b71156b779e16825b4e8df502727", "2", "2727fS7bOhnpJXQR9zT0Trhiw3ml6MByaOLlNwCR"},
		{"8a6f2805b4515ac12058e79e66539be9", "1929f008c8edbcf5756f95bf876466e7", "50f0b71156b779e16825b4e8df502727", "3", "2727fS7bOhnpJXQR9zagT7Nrk3nz75skP7_2B4NluQ"},
		{"8a6f2805b4515ac12058e79e66539be9", "1929f008c8edbcf5756f95bf876466e7", "50f0b71156b779e16825b4e8df502727", "4", "2727fS7bOhnpJXQR92D0TbJslSig5sUjarrtMQCX"},
		{"8a6f2805b4515ac12058e79e66539be9", "1929f008c8edbcf5756f95bf876466e7", "50f0b71156b779e16825b4e8df502727", "5", "2727fS7bOhnpJXQR9zb2HOU4lCT37pZ8beq5YAiW"},
	}
	for _, test := range tests {
		open := NewOpenId(test.KeyA, test.KeyB, test.Salt)
		userId, err := open.Decode(test.result)
		if err != nil {
			t.Error("open.Encode error:", err)
		}
		t.Log(userId)
		if userId != test.userId {
			t.Error(`open.Encode fail`, test.KeyA, test.KeyB, userId)
		}
	}
}

```
`pkg/otp/auth.go`:

```go
package otp

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/skip2/go-qrcode"
	"net/url"
	"strings"
	"time"
)

// Auth is a one-time-password configuration.  This object will be modified by calls to
// Authenticate and should be saved to ensure the codes are in fact only used
// once. GoogleAuthenticator
type Auth struct {
	UTC       bool // use UTC for the timestamp instead of local time
	OTPIssuer string
	Logger    glog.ILogger
}

func NewAuth(issuer string, utc bool, log glog.ILogger) *Auth {
	return &Auth{
		UTC:       utc,
		OTPIssuer: issuer,
		Logger:    log,
	}
}

func (s *Auth) ProvisionURI(user string, secret string) string {
	return s.ProvisionURIWithIssuer(user, secret, s.OTPIssuer)
}

func (s *Auth) ProvisionURIWithIssuer(user string, secret string, issuer string) string {
	auth := "totp/"
	q := make(url.Values)
	q.Add("secret", secret)
	if issuer != "" {
		q.Add("issuer", issuer)
		auth += issuer + ":"
	}

	return "otpauth://" + auth + user + "?" + q.Encode()
}

// GetSecret
// 获取秘钥
func (s *Auth) GetSecret(ctx context.Context) string {
	var buf bytes.Buffer
	err := binary.Write(&buf, binary.BigEndian, s.un())
	if err != nil {
		s.Logger.Error(ctx, "binary write errors", err.Error())
	}
	return strings.ToUpper(s.base32encode(s.hmacSha1(buf.Bytes(), nil)))
}

func (s *Auth) base32encode(src []byte) string {
	return base32.StdEncoding.EncodeToString(src)
}

func (s *Auth) base32decode(str string) ([]byte, error) {
	return base32.StdEncoding.DecodeString(str)
}

func (s *Auth) toBytes(value int64) []byte {
	var result []byte
	mask := int64(0xFF)
	shifts := [8]uint16{56, 48, 40, 32, 24, 16, 8, 0}
	for _, shift := range shifts {
		result = append(result, byte((value>>shift)&mask))
	}
	return result
}

func (s *Auth) un() int64 {
	return time.Now().UnixNano() / 1000 / 30
}

func (s *Auth) hmacSha1(key, data []byte) []byte {
	h := hmac.New(sha1.New, key)
	if total := len(data); total > 0 {
		h.Write(data)
	}
	return h.Sum(nil)
}

func (s *Auth) oneTimePassword(key []byte, data []byte) uint32 {
	hash := s.hmacSha1(key, data)
	offset := hash[len(hash)-1] & 0x0F
	hashParts := hash[offset : offset+4]
	hashParts[0] = hashParts[0] & 0x7F
	number := s.toUint32(hashParts)
	return number % 1000000
}

func (s *Auth) toUint32(bts []byte) uint32 {
	return (uint32(bts[0]) << 24) + (uint32(bts[1]) << 16) +
		(uint32(bts[2]) << 8) + uint32(bts[3])
}

// VerifyCode
// 验证动态码
func (s *Auth) VerifyCode(secret, code string) (bool, error) {
	_code, err := s.GetCode(secret)
	if err != nil {
		return false, err
	}
	return _code == code, nil
}

// GetCode
// 获取动态码
func (s *Auth) GetCode(secret string) (string, error) {
	secretUpper := strings.ToUpper(secret)
	secretKey, err := s.base32decode(secretUpper)
	if err != nil {
		return "", err
	}
	var t0 int64
	// assume we're on Time-based OTP
	if s.UTC {
		t0 = time.Now().UTC().Unix() / 30
	} else {
		t0 = time.Now().Unix() / 30
	}
	number := s.oneTimePassword(secretKey, s.toBytes(t0))
	return fmt.Sprintf("%06d", number), nil
}

func (s *Auth) GetQrcode(url string) (string, error) {
	var png []byte
	png, err := qrcode.Encode(url, qrcode.Medium, 256)
	if err != nil {
		return "", err
	}
	str := s.imageToBase64(png)
	return str, nil
}

func (s *Auth) imageToBase64(img []byte) string {
	imgBase64Str := base64.StdEncoding.EncodeToString(img)
	return s.imgBase64Str(imgBase64Str)
}

func (s *Auth) imgBase64Str(base64Str string) string {
	return fmt.Sprintf("data:image/png;base64,%s", base64Str)
}

```
`pkg/puller/adapter/adapter.go`:

```go
package adapter

import (
	"context"
	"time"
)

type VendorPullAdapter interface {
	Pull(ctx context.Context, startTime, endTime time.Time) ([]interface{}, error)
}

```
`pkg/puller/adapter/test_adapter.go`:

```go
package adapter

import (
	"context"
	"fmt"
	"time"
)

type TestAdapter struct{}

func NewTestAdapter() *TestAdapter {
	return &TestAdapter{}
}

func (a *TestAdapter) Pull(ctx context.Context, startTime, endTime time.Time) ([]interface{}, error) {
	fmt.Printf("拉取 test [%s ~ %s]\n", startTime, endTime)
	// 实际对接你 Test SDK 实现
	// return testSdk.QueryBetRecordByTime(ctx, startTime, endTime)
	return []interface{}{"demo-test-record"}, nil
}

```
`pkg/puller/config/config.go`:

```go
package config

type PullerConfig struct {
	Vendors          []string
	WindowSize       int
	Concurrency      int
	RetryCount       int
	TimeoutPerWindow int
}

type MySQLConfig struct {
	DSN string
}

type MQConfig struct {
	DSN string
}

type FullConfig struct {
	Puller PullerConfig
	MySQL  MySQLConfig
	MQ     MQConfig
}

```
`pkg/puller/config/config.yaml`:

```yaml
puller:
  vendors:
    - TEST
  windowSize: 15
  concurrency: 5
  retryCount: 3
  timeoutPerWindow: 30

mysql:
  dsn: "root:password@tcp(127.0.0.1:3306)/gaming?parseTime=true&charset=utf8mb4"

mq:
  dsn: "amqp://user:password@rabbitmq-host:5672/vhost"

```
`pkg/puller/cursor/cursor_repo.go`:

```go
package cursor

import (
	"context"
	"time"
)

// CursorRepo 可落地到 MySQL/Redis/Mongo 实现
type CursorRepo interface {
	GetLastPullTime(ctx context.Context, vendor string) (time.Time, error)
	UpdatePullTime(ctx context.Context, vendor string, pullTime time.Time) error
}

```
`pkg/puller/cursor/mysql_repo.go`:

```go
package cursor

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"time"
)

type MysqlCursorRepo struct {
	GDB gdb.DB
}

func NewMysqlCursorRepo(db gdb.DB) *MysqlCursorRepo {
	return &MysqlCursorRepo{GDB: db}
}

func (r *MysqlCursorRepo) GetLastPullTime(ctx context.Context, vendor string) (time.Time, error) {
	var pullTime time.Time
	result, err := r.GDB.Query(ctx, `SELECT pull_time FROM pull_cursor WHERE vendor = ? LIMIT 1`, vendor)
	if err != nil {
		return time.Now().UTC().Add(-48 * time.Hour), err
	}
	err = result.Structs(&pullTime)
	if err != nil {
		return time.Now().UTC().Add(-48 * time.Hour), err
	}

	return pullTime, err
}

func (r *MysqlCursorRepo) UpdatePullTime(ctx context.Context, vendor string, pullTime time.Time) error {
	_, err := r.GDB.Exec(ctx, `INSERT INTO pull_cursor (vendor, pull_time) VALUES (?, ?) ON DUPLICATE KEY UPDATE pull_time = VALUES(pull_time)`, vendor, pullTime)

	return err
}

```
`pkg/puller/cursor/mysql_repo.sql`:

```sql
CREATE TABLE pull_cursor (
                             vendor VARCHAR(20) PRIMARY KEY,
                             pull_time DATETIME NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```
`pkg/puller/dispatcher/dispatcher.go`:

```go
package dispatcher

import (
	"context"
	"errors"
	"github.com/mkrss/plus-core/pkg/v2/puller/adapter"
	"time"
)

type Dispatcher struct {
	adapters map[string]adapter.VendorPullAdapter
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{adapters: make(map[string]adapter.VendorPullAdapter)}
}

func (d *Dispatcher) Register(vendor string, adapter adapter.VendorPullAdapter) {
	d.adapters[vendor] = adapter
}

func (d *Dispatcher) GetAdapter(vendor string) (adapter.VendorPullAdapter, error) {
	if a, ok := d.adapters[vendor]; ok {
		return a, nil
	}
	return nil, errors.New("vendor adapter not found")
}

func (d *Dispatcher) Pull(ctx context.Context, vendor string, start, end time.Time) ([]interface{}, error) {
	if a, ok := d.adapters[vendor]; ok {
		return a.Pull(ctx, start, end)
	}
	return nil, errors.New("vendor adapter not registered: " + vendor)
}

```
`pkg/puller/examples/main.go`:

```go
package examples

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/mkrss/plus-core/pkg/v2/puller"
	"github.com/mkrss/plus-core/pkg/v2/puller/config"
	"github.com/mkrss/plus-core/pkg/v2/puller/mq"
	"time"
)

// StartPuller 示例：聚合平台服务中启动拉单任务
func StartPuller(ctx context.Context) error {
	var conf config.PullerConfig
	//_ = configloader.Load("puller", &conf)
	mqDsn := "amqp://user:password@rabbitmq:5672/"

	db := g.DB()
	//cursorRepo := cursor.NewMysqlCursorRepo(nil)

	mqProducer, err := mq.NewMQProducer(ctx, mqDsn)
	if err != nil {
		return err
	}

	pullerSvc := puller.NewPullerService(conf, db, mqProducer)

	for _, vendor := range conf.Vendors {
		go func(v string) {
			for {
				_ = pullerSvc.Scheduler.RunVendorPull(ctx, v)
				time.Sleep(time.Minute * 1)
			}
		}(vendor)
	}
	return nil
}

```
`pkg/puller/logger/logx.go`:

```go
package logger

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
)

func Infof(ctx context.Context, format string, v ...interface{}) {
	g.Log().Infof(ctx, format, v...)
}

func Warnf(ctx context.Context, format string, v ...interface{}) {
	g.Log().Warningf(ctx, format, v...)
}

func Errorf(ctx context.Context, format string, v ...interface{}) {
	g.Log().Errorf(ctx, format, v...)
}

```
`pkg/puller/metrics/metric.go`:

```go
package metrics

import (
	"context"
	"github.com/gogf/gf/v2/os/gmetric"
)

func RecordWindowDuration(ctx context.Context, seconds float64) {
	counter, err := gmetric.GetGlobalProvider().Meter(gmetric.MeterOption{}).Counter("puller.window.duration", gmetric.MetricOption{})
	if err != nil {
	}
	counter.Add(ctx, seconds)
	//gmetric.GetDefault().Timer("puller.window.duration").Set(seconds)
}

func RecordWindowError(ctx context.Context) {
	counter, err := gmetric.GetGlobalProvider().Meter(gmetric.MeterOption{}).Counter("puller.window.error", gmetric.MetricOption{})
	if err != nil {
	}
	counter.Inc(ctx)
	//gmetric.GetDefault().Counter("puller.window.error").Inc()
}

```
`pkg/puller/model/message.go`:

```go
package model

import "time"

type CompensateMessage struct {
	Vendor string    `json:"vendor"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

```
`pkg/puller/model/window_task.go`:

```go
package model

import "time"

type WindowTask struct {
	Vendor string
	Start  time.Time
	End    time.Time
}

```
`pkg/puller/mq/consumer.go`:

```go
package mq

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/mkrss/plus-core/pkg/v2/puller/model"
	"github.com/mkrss/rabbitmq-go"
	"log"
)

const (
	ExchangeType     = "topic"
	ExchangeName     = "puller.compensate.topic"
	DefaultQueueName = "puller.compensate.allVendor"
	RoutingKeyPrefix = "puller.compensate"
)

type MQConsumer struct {
	conn   *rabbitmq.Conn
	client *rabbitmq.Consumer
	queue  string
}

func NewMQConsumer(ctx context.Context, url, queue string, vendorKeys []string) (*MQConsumer, error) {
	conn, err := rabbitmq.NewConn(
		ctx,
		url,
		rabbitmq.WithConnectionOptionsLogging,
	)
	if err != nil {
		return nil, err
	}
	if queue == "" {
		queue = DefaultQueueName
	}
	var routingKeys []string
	for _, vendor := range vendorKeys {
		routingKey := fmt.Sprintf("%s.%s", RoutingKeyPrefix, vendor)
		routingKeys = append(routingKeys, routingKey)
	}
	consumer, err := rabbitmq.NewConsumer(
		ctx,
		conn,
		func(ctx context.Context, rw *rabbitmq.ResponseWriter, d rabbitmq.Delivery) rabbitmq.Action {
			log.Printf("consumed: %v", string(d.Body))
			// rabbitmq.Ack, rabbitmq.NackDiscard, rabbitmq.NackRequeue
			return rabbitmq.Ack
		},
		queue,
		rabbitmq.WithConsumerOptionsRoutingKeys(routingKeys),
		rabbitmq.WithConsumerOptionsExchangeName(ExchangeName),
		rabbitmq.WithConsumerOptionsExchangeKind(ExchangeType),
		rabbitmq.WithConsumerOptionsExchangeDeclare,
		rabbitmq.WithConsumerOptionsQueueDurable,
	)
	return &MQConsumer{conn: conn, client: consumer, queue: queue}, nil
}

func (c *MQConsumer) StartConsuming(ctx context.Context, handler func(ctx context.Context, msg model.CompensateMessage) error) error {
	//defer c.client.Close(ctx)
	// block main thread - wait for shutdown signal
	err := c.client.Run(ctx, func(ctx context.Context, rw *rabbitmq.ResponseWriter, d rabbitmq.Delivery) rabbitmq.Action {
		var msg model.CompensateMessage
		if err := json.Unmarshal(d.Body, &msg); err != nil {
			return rabbitmq.NackRequeue
		}
		if err := handler(ctx, msg); err != nil {
			return rabbitmq.NackRequeue
		}
		return rabbitmq.Ack
	})
	if err != nil {
		log.Fatal(err)
	}
	return err
}

func (c *MQConsumer) Close(ctx context.Context) error {
	if c.client != nil {
		c.client.Close(ctx)
	}
	if c.conn != nil {
		err := c.conn.Close(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}

```
`pkg/puller/mq/mq_producer.go`:

```go
package mq

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/mkrss/plus-core/pkg/v2/puller/model"
	"time"

	"github.com/mkrss/rabbitmq-go"
)

type MQProducer struct {
	conn     *rabbitmq.Conn
	client   *rabbitmq.Publisher
	exchange string
}

func Build() {

}

func NewMQProducer(ctx context.Context, url string) (*MQProducer, error) {
	conn, err := rabbitmq.NewConn(
		ctx,
		url,
		rabbitmq.WithConnectionOptionsLogging,
	)
	if err != nil {
		return nil, err
	}
	publisher, err := rabbitmq.NewPublisher(
		ctx,
		conn,
		rabbitmq.WithPublisherOptionsLogging,
		rabbitmq.WithPublisherOptionsExchangeName(ExchangeName),
		rabbitmq.WithPublisherOptionsExchangeDeclare,
	)
	if err != nil {
		return nil, err
	}
	return &MQProducer{conn: conn, client: publisher, exchange: ExchangeName}, nil
}

func (p *MQProducer) PushCompensateTask(ctx context.Context, vendor string, start, end time.Time) error {
	msg := model.CompensateMessage{Vendor: vendor, Start: start, End: end}
	payload, _ := json.Marshal(msg)
	routingKey := fmt.Sprintf("%s.%s", RoutingKeyPrefix, vendor)
	return p.client.Publish(payload, []string{routingKey},
		rabbitmq.WithPublishOptionsContentType("application/json"),
		rabbitmq.WithPublishOptionsMandatory,
		rabbitmq.WithPublishOptionsPersistentDelivery,
		rabbitmq.WithPublishOptionsExchange(p.exchange),
	)
	//return p.client.Publish(ctx, p.exchange, routingKey, payload)
}

func (p *MQProducer) Close(ctx context.Context) error {
	if p.client != nil {
		p.client.Close(ctx)
	}
	if p.conn != nil {
		err := p.conn.Close(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}

```
`pkg/puller/mq/producer.go`:

```go
package mq

import (
	"context"
	"fmt"
	"time"
)

type Producer interface {
	PushCompensateTask(ctx context.Context, vendor string, start, end time.Time) error
}

type DummyProducer struct{}

func (d *DummyProducer) PushCompensateTask(ctx context.Context, vendor string, start, end time.Time) error {
	fmt.Printf("[补单派发] vendor=%s window=[%s ~ %s]\n", vendor, start, end)
	// 真实场景这里写入MQ
	return nil
}

```
`pkg/puller/puller/puller.go`:

```go
package puller

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/mkrss/plus-core/pkg/v2/puller/timeslider"
	"time"
)

// PullHandler 拉单回调函数签名
type PullHandler func(ctx context.Context, vendor string, windowStart, windowEnd time.Time) ([]interface{}, error)

// ExecutePullTask 拉单框架入口
func ExecutePullTask(ctx context.Context, cfg PullTaskConfig, handler PullHandler) ([]WindowPullResult, error) {
	sliderCfg := timeslider.SlidingWindowConfig{
		WindowSize:  cfg.WindowSize,
		Concurrency: cfg.Concurrency,
		RetryPolicy: timeslider.RetryPolicy{
			MaxRetries: cfg.RetryCount,
			RetryDelay: time.Second,
		},
		TimeoutPerWindow: cfg.TimeoutPerWindow,
	}

	var allResults []WindowPullResult

	results, err := timeslider.SlidingWindow(ctx, cfg.StartTime, cfg.EndTime, sliderCfg, func(ctx context.Context, windowStart, windowEnd time.Time) ([]interface{}, error) {
		data, err := handler(ctx, cfg.Vendor, windowStart, windowEnd)
		if err != nil {
			return nil, err
		}
		allResults = append(allResults, WindowPullResult{
			Vendor:      cfg.Vendor,
			WindowStart: windowStart,
			WindowEnd:   windowEnd,
			Records:     data,
		})
		return data, nil
	})

	if err != nil {
		return allResults, fmt.Errorf("pull failed: %w", err)
	}
	glog.Debug(ctx, "results:", results)
	return allResults, nil
}

```
`pkg/puller/puller/puller_test.go`:

```go
package puller

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestExecutePullTask(t *testing.T) {
	ctx := context.Background()

	cfg := PullTaskConfig{
		Vendor:           "JILI",
		StartTime:        time.Date(2025, 6, 13, 0, 0, 0, 0, time.UTC),
		EndTime:          time.Date(2025, 6, 13, 1, 0, 0, 0, time.UTC),
		WindowSize:       15 * time.Minute,
		Concurrency:      3,
		RetryCount:       1,
		TimeoutPerWindow: 10 * time.Second,
	}

	mockHandler := func(ctx context.Context, vendor string, start, end time.Time) ([]interface{}, error) {
		fmt.Printf("Vendor: %s, Window: %s - %s\n", vendor, start.Format("15:04"), end.Format("15:04"))

		// 模拟部分窗口失败
		if start.Minute() == 30 {
			return nil, errors.New("simulate failed window")
		}
		return []interface{}{fmt.Sprintf("record-%s", start.Format("15:04"))}, nil
	}

	results, err := ExecutePullTask(ctx, cfg, mockHandler)

	// 打印输出
	for _, r := range results {
		t.Logf("Window [%s - %s] pulled %d records", r.WindowStart.Format("15:04"), r.WindowEnd.Format("15:04"), len(r.Records))
	}

	if err != nil {
		t.Logf("Partial errors captured: %v", err)
	}
}

```
`pkg/puller/puller/types.go`:

```go
package puller

import "time"

// PullTaskConfig 单一厂商拉单配置
type PullTaskConfig struct {
	Vendor           string        // 厂商名称 (如: JILI, PG, RSG)
	StartTime        time.Time     // 拉单起始时间
	EndTime          time.Time     // 拉单截止时间
	WindowSize       time.Duration // 每个分片的时间长度
	Concurrency      int           // 并发度
	RetryCount       int           // 重试次数
	TimeoutPerWindow time.Duration // 每个分片的超时
}

// WindowPullResult 单个窗口拉取任务结果
type WindowPullResult struct {
	Vendor      string
	WindowStart time.Time
	WindowEnd   time.Time
	Records     []interface{}
}

```
`pkg/puller/scheduler/scheduler.go`:

```go
package scheduler

import (
	"context"
	"time"

	"github.com/mkrss/plus-core/pkg/v2/puller/cursor"
	"github.com/mkrss/plus-core/pkg/v2/puller/dispatcher"
	"github.com/mkrss/plus-core/pkg/v2/puller/worker"
)

type Scheduler struct {
	Dispatcher *dispatcher.Dispatcher
	CursorRepo cursor.CursorRepo
	Worker     *worker.PullWorker
}

func (s *Scheduler) RunVendorPull(ctx context.Context, vendor string) error {
	lastTime, err := s.CursorRepo.GetLastPullTime(ctx, vendor)
	if err != nil {
		return err
	}

	now := time.Now().UTC().Add(-10 * time.Minute) // 留一定延迟
	windowSize := 15 * time.Minute

	for lastTime.Before(now) {
		nextEnd := lastTime.Add(windowSize)
		if nextEnd.After(now) {
			nextEnd = now
		}

		// 直接调用worker执行一次拉单窗口
		err = s.Worker.PullOneWindow(ctx, vendor, lastTime, nextEnd)
		if err != nil {
			return err
		}

		// 更新游标
		if err = s.CursorRepo.UpdatePullTime(ctx, vendor, nextEnd); err != nil {
			return err
		}

		lastTime = nextEnd
	}

	return nil
}

```
`pkg/puller/service.go`:

```go
package puller

import (
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/mkrss/plus-core/pkg/v2/puller/adapter"
	"github.com/mkrss/plus-core/pkg/v2/puller/config"
	"github.com/mkrss/plus-core/pkg/v2/puller/cursor"
	"github.com/mkrss/plus-core/pkg/v2/puller/dispatcher"
	"github.com/mkrss/plus-core/pkg/v2/puller/mq"
	"github.com/mkrss/plus-core/pkg/v2/puller/scheduler"
	"github.com/mkrss/plus-core/pkg/v2/puller/worker"
)

type PullerService struct {
	Scheduler *scheduler.Scheduler
}

func NewPullerService(cfg config.PullerConfig, db gdb.DB, mqProducer mq.Producer) *PullerService {
	disp := dispatcher.NewDispatcher()

	// 厂商动态注册
	for _, vendor := range cfg.Vendors {
		switch vendor {
		case "TEST":
			disp.Register("TEST", adapter.NewTestAdapter())
		}

		cursorRepo := cursor.NewMysqlCursorRepo(db)
		pullWorker := worker.NewPullWorker(disp, mqProducer)

		return &PullerService{
			Scheduler: &scheduler.Scheduler{
				Dispatcher: disp,
				CursorRepo: cursorRepo,
				Worker:     pullWorker,
			},
		}
	}
	return nil
}

```
`pkg/puller/test/full_integration_test.go`:

```go
package test

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/mkrss/plus-core/pkg/v2/puller"
	"github.com/mkrss/plus-core/pkg/v2/puller/config"
	"github.com/mkrss/plus-core/pkg/v2/puller/mq"
	"testing"
)

func TestFullPullFlow(t *testing.T) {
	ctx := context.Background()
	mqDsn := "amqp://user:password@rabbitmq:5672/"

	db := g.DB()

	mqProducer, err := mq.NewMQProducer(ctx, mqDsn)
	if err != nil {
		t.Fatal(err)
	}

	cfg := config.PullerConfig{
		Vendors:          []string{"TEST"},
		WindowSize:       15,
		Concurrency:      3,
		RetryCount:       1,
		TimeoutPerWindow: 20,
	}
	service := puller.NewPullerService(cfg, db, mqProducer)

	for _, vendor := range cfg.Vendors {
		if err = service.Scheduler.RunVendorPull(context.Background(), vendor); err != nil {
			fmt.Printf("Vendor %s 拉取失败: %v\n", vendor, err)
		}
	}
}

```
`pkg/puller/timeslider/sliding_window.go`:

```go
package timeslider

import (
	"context"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gtrace"

	"github.com/gogf/gf/v2/os/gmetric"
	"sync"
	"time"
)

// TimeWindowCallback 定义回调函数
type TimeWindowCallback func(ctx context.Context, windowStart, windowEnd time.Time) ([]interface{}, error)

// RetryPolicy 重试策略
type RetryPolicy struct {
	MaxRetries int           // 最大重试次数
	RetryDelay time.Duration // 每次重试间隔
}

// SlidingWindowConfig 滑动窗口配置
type SlidingWindowConfig struct {
	WindowSize       time.Duration // 每个时间窗口长度
	Concurrency      int           // 最大并发数
	RetryPolicy      RetryPolicy   // 重试策略
	TimeoutPerWindow time.Duration // 每个窗口最大处理时间
}

// DefaultSlidingWindowConfig 默认配置
func DefaultSlidingWindowConfig(windowSize time.Duration) SlidingWindowConfig {
	return SlidingWindowConfig{
		WindowSize:  windowSize,
		Concurrency: 5,
		RetryPolicy: RetryPolicy{
			MaxRetries: 2,
			RetryDelay: time.Second,
		},
		TimeoutPerWindow: 30 * time.Second,
	}
}

type taskResult struct {
	Result []interface{}
	Err    error
}

// SlidingWindow 核心滑动窗口执行器
func SlidingWindow(
	ctx context.Context,
	startTime, endTime time.Time,
	config SlidingWindowConfig,
	callback TimeWindowCallback,
) ([]interface{}, error) {

	if !startTime.Before(endTime) {
		return nil, errors.New("startTime must be before endTime")
	}
	if config.WindowSize <= 0 {
		return nil, errors.New("windowSize must be positive")
	}
	if config.Concurrency <= 0 {
		return nil, errors.New("concurrency must be positive")
	}

	taskCh := make(chan func() taskResult)
	resultCh := make(chan taskResult)

	// worker pool 启动
	var wg sync.WaitGroup
	for i := 0; i < config.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range taskCh {
				resultCh <- task()
			}
		}()
	}

	// 任务生产
	go func() {
		for windowStart := startTime; windowStart.Before(endTime); windowStart = windowStart.Add(config.WindowSize) {
			windowEnd := windowStart.Add(config.WindowSize)
			if windowEnd.After(endTime) {
				windowEnd = endTime
			}
			start, end := windowStart, windowEnd
			taskCh <- func() taskResult {
				return executeWithRetry(ctx, start, end, config, callback)
			}
		}
		close(taskCh)
	}()

	// 结果收集
	var (
		results []interface{}
		errs    []error
		doneWg  sync.WaitGroup
	)
	doneWg.Add(1)
	go func() {
		defer doneWg.Done()
		for res := range resultCh {
			if res.Err != nil {
				errs = append(errs, res.Err)
			} else {
				results = append(results, res.Result...)
			}
		}
	}()

	wg.Wait()
	close(resultCh)
	doneWg.Wait()

	if len(errs) > 0 {
		return results, combineErrors(errs)
	}
	return results, nil
}

// 执行回调并内嵌重试机制
func executeWithRetry(
	ctx context.Context,
	windowStart, windowEnd time.Time,
	config SlidingWindowConfig,
	callback TimeWindowCallback,
) taskResult {

	spanCtx, span := gtrace.NewSpan(ctx, "SlidingWindowExecute")
	defer span.End()

	for attempt := 0; attempt <= config.RetryPolicy.MaxRetries; attempt++ {
		subCtx, cancel := context.WithTimeout(spanCtx, config.TimeoutPerWindow)
		start := time.Now()

		result, err := callback(subCtx, windowStart, windowEnd)
		duration := time.Since(start)

		cancel()

		//gmetric.GetDefault().Timer("timeslider.window.duration").Set(duration.Seconds())
		//if err == nil {
		//	return taskResult{Result: result, Err: nil}
		//}
		counter, err := gmetric.GetGlobalProvider().Meter(gmetric.MeterOption{}).Counter("timeslider.window.duration", gmetric.MetricOption{})
		if err != nil {
			return taskResult{Result: result, Err: nil}
		}
		counter.Add(ctx, duration.Seconds())
		g.Log().Warningf(ctx, "SlidingWindow attempt=%d failed window[%s~%s]: %v", attempt+1, windowStart.Format(time.RFC3339), windowEnd.Format(time.RFC3339), err)
		span.RecordError(err)

		if attempt < config.RetryPolicy.MaxRetries {
			time.Sleep(config.RetryPolicy.RetryDelay)
		}
	}

	return taskResult{Result: nil, Err: fmt.Errorf("failed after retries window[%s~%s]", windowStart, windowEnd)}
}

// 聚合错误信息
func combineErrors(errs []error) error {
	if len(errs) == 1 {
		return errs[0]
	}
	errMsg := "multiple errors:"
	for _, e := range errs {
		errMsg += " [" + e.Error() + "]"
	}
	return errors.New(errMsg)
}

```
`pkg/puller/worker/worker.go`:

```go
package worker

import (
	"context"
	"github.com/mkrss/plus-core/pkg/v2/puller/dispatcher"
	"github.com/mkrss/plus-core/pkg/v2/puller/logger"
	"github.com/mkrss/plus-core/pkg/v2/puller/metrics"
	"github.com/mkrss/plus-core/pkg/v2/puller/mq"
	"time"
)

type PullWorker struct {
	Dispatcher *dispatcher.Dispatcher
	Producer   mq.Producer
}

func NewPullWorker(dispatcher *dispatcher.Dispatcher, producer mq.Producer) *PullWorker {
	return &PullWorker{Dispatcher: dispatcher, Producer: producer}
}

func (w *PullWorker) PullOneWindow(ctx context.Context, vendor string, start, end time.Time) error {
	startTime := time.Now()
	records, err := w.Dispatcher.Pull(ctx, vendor, start, end)
	cost := time.Since(startTime).Seconds()

	metrics.RecordWindowDuration(ctx, cost)

	if err != nil {
		// 可加入异常通知、告警、MQ补单等逻辑
		metrics.RecordWindowError(ctx)
		_ = w.Producer.PushCompensateTask(ctx, vendor, start, end)
		logger.Errorf(ctx, "[失败补单] vendor:%s window:[%s~%s] err:%v", vendor, start.Format("15:04"), end.Format("15:04"), err)
		return err
	}

	// 记录日志与埋点
	logger.Infof(ctx, "[成功] vendor:%s window:[%s~%s] records:%d", vendor, start.Format("15:04"), end.Format("15:04"), len(records))
	// 后续可直接派发 downstream MQ 进行入库、清洗、统计

	return nil
}

```
`pkg/ratelimit/ip/ratelimit.go`:

```go
package ip

import (
	"github.com/mkrss/plus-core/pkg/v2"
	"golang.org/x/time/rate"
	"sync"
)

// options of ip limiter.
type options struct {
	bucket int `json:"bucket"`
	// refilled at rate “r” tokens per second.
	limit rate.Limit `json:"limit"`
	// It implements a “token bucket” of size “b”
	burst int `json:"burst"`
	// exclude ip list
	exclude []string `json:"exclude"`
}

// WithSecondLimit with Limit is represented as number of events per second.
func WithSecondLimit(perSecond rate.Limit) Option {
	return func(o *options) {
		o.limit = perSecond
	}
}

// WithMaxQuota bursts of at most b tokens.
func WithMaxQuota(max int) Option {
	return func(o *options) {
		o.burst = max
	}
}

// WithExcludes bursts of at most b tokens.
func WithExcludes(ips []string) Option {
	return func(o *options) {
		o.exclude = ips
	}
}

// WithBucket max bucket num.
func WithBucket(size int) Option {
	return func(o *options) {
		o.bucket = size
	}
}

// Option is IpRateLimit option.
type Option func(*options)

// RateLimiter  ip rate limiter
type RateLimiter struct {
	ips  []*pkg.Bucket[*rate.Limiter]
	opts options
}

func NewRateLimiter(opts ...Option) *RateLimiter {
	opt := options{}
	for _, o := range opts {
		o(&opt)
	}
	if opt.bucket == 0 {
		opt.bucket = 1
	}
	buckets := make([]*pkg.Bucket[*rate.Limiter], opt.bucket)
	for i := 0; i < opt.bucket; i++ {
		buckets[i] = &pkg.Bucket[*rate.Limiter]{
			Mu:  &sync.RWMutex{},
			Idx: i,
			M:   make(map[string]*rate.Limiter),
		}
	}
	i := &RateLimiter{
		ips:  buckets,
		opts: opt,
	}

	return i
}

// Set creates a new rate limiter and adds it to the ips map,
// using the IP address as the key
func (i *RateLimiter) Set(ip string) *rate.Limiter {
	limiter := rate.NewLimiter(i.opts.limit, i.opts.burst)
	bucket := i.getBucket(ip)
	bucket.Set(ip, limiter)

	return limiter
}

// Get returns the rate limiter for the provided IP address if it exists.
// Otherwise, calls AddIP to add IP address to the map
func (i *RateLimiter) Get(ip string) *rate.Limiter {
	bucket := i.getBucket(ip)
	if !bucket.Has(ip) {
		limiter := rate.NewLimiter(i.opts.limit, i.opts.burst)
		bucket.Set(ip, limiter)
		return limiter
	}

	return bucket.Get(ip)
}

func (i *RateLimiter) GetExcludes() []string {
	return i.opts.exclude
}

// getBucket 根据用户名计算哈希值并映射到桶索引
func (i *RateLimiter) getBucket(key string) *pkg.Bucket[*rate.Limiter] {
	index := i.hashIndex(key)
	return i.ips[index]
}

func (i *RateLimiter) hashIndex(key string) int {
	hash := 0
	for _, ch := range key {
		hash = int(ch)
	}

	return hash % len(i.ips)
}

```
`pkg/response/response.go`:

```go
package response

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
)

// JsonRes 数据返回通用JSON数据结构
type JsonRes struct {
	Code      int         `json:"code" dc:"Status Code" example:"0"` // 错误码((0:成功, 1:失败, >1:错误码))
	Message   string      `json:"message" dc:"Tips" example:"ok"`    // 提示信息
	Data      interface{} `json:"data" dc:"Data" example:"{}"`       // 返回数据(业务接口定义具体数据结构)
	RequestId string      `json:"request_id,omitempty" dc:"TraceId" example:"8a6f2805b4515ac12058e79e66539be9"`
}

// Json 返回标准JSON数据。
func Json(r *ghttp.Request, code int, message string, data ...interface{}) {
	var responseData interface{}
	if len(data) > 0 {
		responseData = data[0]
	} else {
		responseData = g.Map{}
	}
	r.Response.WriteJson(JsonRes{
		RequestId: gctx.CtxId(r.GetCtx()),
		Code:      code,
		Message:   message,
		Data:      responseData,
	})
}

// JsonExit 返回标准JSON数据并退出当前HTTP执行函数。
func JsonExit(r *ghttp.Request, code int, message string, data ...interface{}) {
	Json(r, code, message, data...)
	r.Exit()
}

// JsonRedirect 返回标准JSON数据引导客户端跳转。
func JsonRedirect(r *ghttp.Request, code int, message, redirect string, data ...interface{}) {
	responseData := interface{}(nil)
	if len(data) > 0 {
		responseData = data[0]
	}
	r.Response.WriteJson(JsonRes{
		RequestId: gctx.CtxId(r.GetCtx()),
		Code:      code,
		Message:   message,
		Data:      responseData,
	})
}

// JsonRedirectExit 返回标准JSON数据引导客户端跳转，并退出当前HTTP执行函数。
func JsonRedirectExit(r *ghttp.Request, code int, message, redirect string, data ...interface{}) {
	JsonRedirect(r, code, message, redirect, data...)
	r.Exit()
}

```
`pkg/security/aes.go`:

```go
package security

import (
	"encoding/base64"
	"math"
	"math/rand"
	"net/url"
	"strconv"
	"time"
)

const (
	DefaultAesKey   = `159054a86e3bfb85b5f1991cdb07645e`
	BlockSize       = 16 // block size fixed at 16 bytes / 128 bits (Nb=4) for AES
	DefaultAesNBits = 256
	CryptoAesName   = "aes"
)

type AesCipher struct {
	key   string
	nBits int
	sBox  []int
	rCon  [][]int
}

type AesCipherConfig struct {
	Key  string `json:"key" yaml:"key"`
	Bits int    `json:"bits" yaml:"bits"`
}

type AesKeySizeError int

func (k AesKeySizeError) Error() string {
	return "aes: invalid key size " + strconv.Itoa(int(k)) + ", standard allows 128/192/256 bit keys"
}

func NewAesCipher(key string, nBits int) (*AesCipher, error) {
	switch nBits {
	default:
		return nil, AesKeySizeError(nBits)
	case 128, 192, 256:
		break
	}
	var sBox = []int{
		0x63, 0x7c, 0x77, 0x7b, 0xf2, 0x6b, 0x6f, 0xc5, 0x30, 0x01, 0x67, 0x2b, 0xfe,
		0xd7, 0xab, 0x76, 0xca, 0x82, 0xc9, 0x7d, 0xfa, 0x59, 0x47, 0xf0, 0xad, 0xd4,
		0xa2, 0xaf, 0x9c, 0xa4, 0x72, 0xc0, 0xb7, 0xfd, 0x93, 0x26, 0x36, 0x3f, 0xf7,
		0xcc, 0x34, 0xa5, 0xe5, 0xf1, 0x71, 0xd8, 0x31, 0x15, 0x04, 0xc7, 0x23, 0xc3,
		0x18, 0x96, 0x05, 0x9a, 0x07, 0x12, 0x80, 0xe2, 0xeb, 0x27, 0xb2, 0x75, 0x09,
		0x83, 0x2c, 0x1a, 0x1b, 0x6e, 0x5a, 0xa0, 0x52, 0x3b, 0xd6, 0xb3, 0x29, 0xe3,
		0x2f, 0x84, 0x53, 0xd1, 0x00, 0xed, 0x20, 0xfc, 0xb1, 0x5b, 0x6a, 0xcb, 0xbe,
		0x39, 0x4a, 0x4c, 0x58, 0xcf, 0xd0, 0xef, 0xaa, 0xfb, 0x43, 0x4d, 0x33, 0x85,
		0x45, 0xf9, 0x02, 0x7f, 0x50, 0x3c, 0x9f, 0xa8, 0x51, 0xa3, 0x40, 0x8f, 0x92,
		0x9d, 0x38, 0xf5, 0xbc, 0xb6, 0xda, 0x21, 0x10, 0xff, 0xf3, 0xd2, 0xcd, 0x0c,
		0x13, 0xec, 0x5f, 0x97, 0x44, 0x17, 0xc4, 0xa7, 0x7e, 0x3d, 0x64, 0x5d, 0x19,
		0x73, 0x60, 0x81, 0x4f, 0xdc, 0x22, 0x2a, 0x90, 0x88, 0x46, 0xee, 0xb8, 0x14,
		0xde, 0x5e, 0x0b, 0xdb, 0xe0, 0x32, 0x3a, 0x0a, 0x49, 0x06, 0x24, 0x5c, 0xc2,
		0xd3, 0xac, 0x62, 0x91, 0x95, 0xe4, 0x79, 0xe7, 0xc8, 0x37, 0x6d, 0x8d, 0xd5,
		0x4e, 0xa9, 0x6c, 0x56, 0xf4, 0xea, 0x65, 0x7a, 0xae, 0x08, 0xba, 0x78, 0x25,
		0x2e, 0x1c, 0xa6, 0xb4, 0xc6, 0xe8, 0xdd, 0x74, 0x1f, 0x4b, 0xbd, 0x8b, 0x8a,
		0x70, 0x3e, 0xb5, 0x66, 0x48, 0x03, 0xf6, 0x0e, 0x61, 0x35, 0x57, 0xb9, 0x86,
		0xc1, 0x1d, 0x9e, 0xe1, 0xf8, 0x98, 0x11, 0x69, 0xd9, 0x8e, 0x94, 0x9b, 0x1e,
		0x87, 0xe9, 0xce, 0x55, 0x28, 0xdf, 0x8c, 0xa1, 0x89, 0x0d, 0xbf, 0xe6, 0x42,
		0x68, 0x41, 0x99, 0x2d, 0x0f, 0xb0, 0x54, 0xbb, 0x16,
	}
	var rCon = [][]int{
		{0x00, 0x00, 0x00, 0x00},
		{0x01, 0x00, 0x00, 0x00},
		{0x02, 0x00, 0x00, 0x00},
		{0x04, 0x00, 0x00, 0x00},
		{0x08, 0x00, 0x00, 0x00},
		{0x10, 0x00, 0x00, 0x00},
		{0x20, 0x00, 0x00, 0x00},
		{0x40, 0x00, 0x00, 0x00},
		{0x80, 0x00, 0x00, 0x00},
		{0x1b, 0x00, 0x00, 0x00},
		{0x36, 0x00, 0x00, 0x00},
	}
	return &AesCipher{key: key, nBits: nBits, sBox: sBox, rCon: rCon}, nil
}

func (a *AesCipher) String() string {
	return CryptoAesName
}

func (a *AesCipher) Encrypt(plaintext string) (string, error) {
	var i int
	plainBytes := []byte(a.EncodeURIComponent(plaintext))
	// use AES itself to encrypt password to get cipher key (using plain password as source for key
	// expansion) - gives us well encrypted key (though hashed key might be preferred for prod'n use)
	var nBytes = a.nBits / 8 // no bytes in key (16/24/32)
	var pwBytes = make([]int, nBytes)
	for i = 0; i < nBytes; i++ {
		// use 1st 16/24/32 chars of password for key
		pwBytes[i] = int(a.charCodeAt(a.key, i))
	}
	var keys = a.cipher(pwBytes, a.keyExpansion(pwBytes)) // gives us 16-byte key
	sk := keys[0 : nBytes-16]
	keys = append(keys, sk...) // expand key to 16/24/32 bytes long
	// initialise 1st 8 bytes of counter block with nonce (NIST SP800-38A §B.2): [0-1] = millisec,
	// [2-3] = random, [4-7] = seconds, together giving full sub-millisec uniqueness up to Feb 2106
	var counterBlock = make([]int, BlockSize)
	var r = rand.New(rand.NewSource(time.Now().UnixNano()))
	var nonce = time.Now().Unix()
	var nonceMs = int(nonce % 1000)
	var nonceSec = int(math.Floor(float64(nonce / 1000)))
	var nonceRnd = int(math.Floor(r.Float64() * 0xffff))
	// for debugging: nonce = nonceMs = nonceSec = nonceRnd = 0;
	for i = 0; i < 2; i++ {
		counterBlock[i] = (nonceMs >> (i * 8)) & 0xff
	}
	for i = 0; i < 2; i++ {
		counterBlock[i+2] = (nonceRnd >> (i * 8)) & 0xff
	}
	for i = 0; i < 4; i++ {
		counterBlock[i+4] = (nonceSec >> (i * 8)) & 0xff
	}
	// and convert it to a string to go on the front of the ciphertext
	var ctrTxt = make([]byte, 0)
	for i = 0; i < 8; i++ {
		//fmt.Println("counterBlock[i]:", counterBlock[i])
		ctrTxt = append(ctrTxt, byte(counterBlock[i]))
	}
	// generate key schedule - an expansion of the key into distinct Key Rounds for each round
	var keySchedule = a.keyExpansion(keys)
	var blockCount = int(math.Ceil(float64(len(plainBytes)) / float64(BlockSize)))
	var cipherBytes = make([]byte, 0) // ciphertext as array of strings
	for b := 0; b < blockCount; b++ {
		// set counter (block #) in last 8 bytes of counter block (leaving nonce in 1st 8 bytes)
		var c int
		// done in two stages for 32-bit ops: using two words allows us to go past 2^32 blocks (68GB)
		for c = 0; c < 4; c++ {
			counterBlock[15-c] = (b >> (c * 8)) & 0xff
		}
		for c = 0; c < 4; c++ {
			counterBlock[15-c-4] = (b / 0x100000000) >> (c * 8)
		}
		var cipherCntr = a.cipher(counterBlock, keySchedule) // -- encrypt counter block --
		// block size is reduced on final block
		var blockLength int
		if b < blockCount-1 {
			blockLength = BlockSize
		} else {
			blockLength = ((len(plainBytes) - 1) % BlockSize) + 1
		}
		var cipherChar = make([]int, blockLength)
		for i = 0; i < blockLength; i++ {
			// -- xor plaintext with ciphered counter char-by-char --
			cipherChar[i] = cipherCntr[i] ^ int(plainBytes[b*BlockSize+i])
			//cipherChar[i] = String.fromCharCode(cipherChar[i])
			cipherBytes = append(cipherBytes, byte(cipherChar[i]))
		}
	}
	// use Array.join() for better performance than repeated string appends
	ciphertext := base64.StdEncoding.EncodeToString(append(ctrTxt, cipherBytes...))
	return ciphertext, nil
}
func (a *AesCipher) Decrypt(cipherText string) ([]byte, error) {
	var b int
	var i int
	cipherBytes, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return nil, err
	}
	// ignore empty
	if len(cipherBytes) <= 8 {
		return nil, nil
	}
	// use AES to encrypt password (mirroring encrypt routine)
	var nBytes = a.nBits / 8 // no bytes in key
	var pwBytes = make([]int, nBytes)
	for i = 0; i < nBytes; i++ {
		pwBytes[i] = int(a.charCodeAt(a.key, i))
	}

	t := a.keyExpansion(pwBytes)
	keys := a.cipher(pwBytes, t)
	sk := keys[0 : nBytes-16]
	keys = append(keys, sk...) // expand key to 16/24/32 bytes long
	// recover nonce from 1st 8 bytes of ciphertext
	counterBlock := make([]int, 16)
	ctrTxt := cipherBytes[0:8]
	for i = 0; i < 8; i++ {
		counterBlock[i] = int(ctrTxt[i])
	}
	keySchedule := a.keyExpansion(keys)

	// separate ciphertext into blocks (skipping past initial 8 bytes)
	var nBlocks = int(math.Ceil(float64(len(cipherBytes)-8) / float64(BlockSize)))
	var ct = make([][]byte, nBlocks)
	for b = 0; b < nBlocks; b++ {
		start := 8 + b*BlockSize
		end := 8 + b*BlockSize + BlockSize
		if end <= len(cipherBytes) {
			ct[b] = cipherBytes[start:end]
		} else {
			ct[b] = cipherBytes[start:]
		}
	}
	// plaintext will get generated block-by-block into array of block-length strings
	var plainBytes = make([]byte, 0)
	for b = 0; b < nBlocks; b++ {
		var c int
		// set counter (block #) in last 8 bytes of counter block (leaving nonce in 1st 8 bytes)
		for c = 0; c < 4; c++ {
			counterBlock[15-c] = (b >> (c * 8)) & 0xff
		}
		for c = 0; c < 4; c++ {
			counterBlock[15-c-4] = (((b + 1) / 0x100000000) >> (c * 8)) & 0xff
		}
		cipherCntr := a.cipher(counterBlock, keySchedule) // encrypt counter block
		plaintextByte := make([]int, len(ct[b]))
		for i = 0; i < len(ct[b]); i++ {
			// -- xor plaintext with ciphered counter byte-by-byte --
			plaintextByte[i] = cipherCntr[i] ^ int(ct[b][i])
			plainBytes = append(plainBytes, byte(plaintextByte[i]))
		}
	}
	return []byte(a.DecodeURIComponent(string(plainBytes))), nil
}

func (a *AesCipher) BlockSize() int { return BlockSize }

func (a *AesCipher) EncodeURIComponent(str string) string {
	return url.QueryEscape(str)
}

func (a *AesCipher) DecodeURIComponent(str string) string {
	q, err := url.QueryUnescape(str)
	if err != nil {
		return str
	}
	return q
}

func (a *AesCipher) cipher(input []int, w [][]int) []int {
	var i int
	Nb := 4                                                                    // block size (in words): no of columns in state (fixed at 4 for AES)
	Nr := len(w)/Nb - 1                                                        // no of rounds: 10/12/14 for 128/192/256-bit keys
	state := [4][4]int{{0, 0, 0, 0}, {0, 0, 0, 0}, {0, 0, 0, 0}, {0, 0, 0, 0}} // initialise 4xNb byte-array 'state' with input [§3.4]
	for i = 0; i < 4*Nb; i++ {
		state[i%4][int(math.Floor(float64(i/4)))] = input[i]
	}
	a.addRoundKey(&state, w, 0, Nb)
	for round := 1; round < Nr; round++ {
		a.subBytes(&state, Nb)
		a.shiftRows(&state, Nb)
		a.mixColumns(&state)
		a.addRoundKey(&state, w, round, Nb)
	}
	a.subBytes(&state, Nb)
	a.shiftRows(&state, Nb)
	a.addRoundKey(&state, w, Nr, Nb)
	var output = make([]int, 4*Nb) // convert state to 1-d array before returning [§3.4]
	for i = 0; i < 4*Nb; i++ {
		output[i] = state[i%4][int(math.Floor(float64(i/4)))]
	}

	return output
}

func (a *AesCipher) mixColumns(s *[4][4]int) *[4][4]int {
	for c := 0; c < 4; c++ {
		a := make([]int, 4) // 'a' is a copy of the current column from 's'
		b := make([]int, 4) // 'b' is a•{02} in GF(2^8)
		for i := 0; i < 4; i++ {
			a[i] = s[i][c]
			if s[i][c]&0x80 > 0 {
				b[i] = (s[i][c] << 1) ^ 0x011b
			} else {
				b[i] = s[i][c] << 1
			}
		}
		// a[n] ^ b[n] is a•{03} in GF(2^8)
		s[0][c] = b[0] ^ a[1] ^ b[1] ^ a[2] ^ a[3] // {02}•a0 + {03}•a1 + a2 + a3
		s[1][c] = a[0] ^ b[1] ^ a[2] ^ b[2] ^ a[3] // a0 • {02}•a1 + {03}•a2 + a3
		s[2][c] = a[0] ^ a[1] ^ b[2] ^ a[3] ^ b[3] // a0 + a1 + {02}•a2 + {03}•a3
		s[3][c] = a[0] ^ b[0] ^ a[1] ^ a[2] ^ b[3] // {03}•a0 + a1 + a2 + {02}•a3
	}
	return s
}

func (a *AesCipher) shiftRows(s *[4][4]int, Nb int) *[4][4]int {
	t := make([]int, 4)
	for r := 1; r < 4; r++ {
		var c int
		for c = 0; c < 4; c++ {
			t[c] = s[r][(c+r)%Nb] // shift into temp copy
		}
		for c = 0; c < 4; c++ {
			s[r][c] = t[c] // and copy back
		}
	} // note that this will work for Nb=4,5,6, but not 7,8 (always 4 for AES):
	return s // see asmaes.sourceforge.net/rijndael/rijndaelImplementation.pdf
}

func (a *AesCipher) subBytes(s *[4][4]int, Nb int) *[4][4]int {
	var sBox = []int{
		0x63, 0x7c, 0x77, 0x7b, 0xf2, 0x6b, 0x6f, 0xc5, 0x30, 0x01, 0x67, 0x2b, 0xfe,
		0xd7, 0xab, 0x76, 0xca, 0x82, 0xc9, 0x7d, 0xfa, 0x59, 0x47, 0xf0, 0xad, 0xd4,
		0xa2, 0xaf, 0x9c, 0xa4, 0x72, 0xc0, 0xb7, 0xfd, 0x93, 0x26, 0x36, 0x3f, 0xf7,
		0xcc, 0x34, 0xa5, 0xe5, 0xf1, 0x71, 0xd8, 0x31, 0x15, 0x04, 0xc7, 0x23, 0xc3,
		0x18, 0x96, 0x05, 0x9a, 0x07, 0x12, 0x80, 0xe2, 0xeb, 0x27, 0xb2, 0x75, 0x09,
		0x83, 0x2c, 0x1a, 0x1b, 0x6e, 0x5a, 0xa0, 0x52, 0x3b, 0xd6, 0xb3, 0x29, 0xe3,
		0x2f, 0x84, 0x53, 0xd1, 0x00, 0xed, 0x20, 0xfc, 0xb1, 0x5b, 0x6a, 0xcb, 0xbe,
		0x39, 0x4a, 0x4c, 0x58, 0xcf, 0xd0, 0xef, 0xaa, 0xfb, 0x43, 0x4d, 0x33, 0x85,
		0x45, 0xf9, 0x02, 0x7f, 0x50, 0x3c, 0x9f, 0xa8, 0x51, 0xa3, 0x40, 0x8f, 0x92,
		0x9d, 0x38, 0xf5, 0xbc, 0xb6, 0xda, 0x21, 0x10, 0xff, 0xf3, 0xd2, 0xcd, 0x0c,
		0x13, 0xec, 0x5f, 0x97, 0x44, 0x17, 0xc4, 0xa7, 0x7e, 0x3d, 0x64, 0x5d, 0x19,
		0x73, 0x60, 0x81, 0x4f, 0xdc, 0x22, 0x2a, 0x90, 0x88, 0x46, 0xee, 0xb8, 0x14,
		0xde, 0x5e, 0x0b, 0xdb, 0xe0, 0x32, 0x3a, 0x0a, 0x49, 0x06, 0x24, 0x5c, 0xc2,
		0xd3, 0xac, 0x62, 0x91, 0x95, 0xe4, 0x79, 0xe7, 0xc8, 0x37, 0x6d, 0x8d, 0xd5,
		0x4e, 0xa9, 0x6c, 0x56, 0xf4, 0xea, 0x65, 0x7a, 0xae, 0x08, 0xba, 0x78, 0x25,
		0x2e, 0x1c, 0xa6, 0xb4, 0xc6, 0xe8, 0xdd, 0x74, 0x1f, 0x4b, 0xbd, 0x8b, 0x8a,
		0x70, 0x3e, 0xb5, 0x66, 0x48, 0x03, 0xf6, 0x0e, 0x61, 0x35, 0x57, 0xb9, 0x86,
		0xc1, 0x1d, 0x9e, 0xe1, 0xf8, 0x98, 0x11, 0x69, 0xd9, 0x8e, 0x94, 0x9b, 0x1e,
		0x87, 0xe9, 0xce, 0x55, 0x28, 0xdf, 0x8c, 0xa1, 0x89, 0x0d, 0xbf, 0xe6, 0x42,
		0x68, 0x41, 0x99, 0x2d, 0x0f, 0xb0, 0x54, 0xbb, 0x16,
	}
	for r := 0; r < 4; r++ {
		for c := 0; c < Nb; c++ {
			s[r][c] = sBox[s[r][c]]
		}
	}
	return s
}

func (a *AesCipher) addRoundKey(state *[4][4]int, w [][]int, rnd int, Nb int) *[4][4]int {
	for r := 0; r < 4; r++ {
		for c := 0; c < Nb; c++ {
			state[r][c] ^= w[rnd*4+c][r]
		}
	}
	return state
}

func (a *AesCipher) keyExpansion(key []int) [][]int {
	var i int
	Nb := 4            // block size (in words): no of columns in state (fixed at 4 for AES)
	Nk := len(key) / 4 // key length (in words): 4/6/8 for 128/192/256-bit keys
	Nr := Nk + 6       // no of rounds: 10/12/14 for 128/192/256-bit keys

	w := make([][]int, Nb*(Nr+1))
	temp := make([]int, 4)

	// initialise first Nk words of expanded key with cipher key
	for i = 0; i < Nk; i++ {
		w[i] = []int{key[4*i], key[4*i+1], key[4*i+2], key[4*i+3]}
	}

	// expand the key into the remainder of the schedule
	for i = Nk; i < Nb*(Nr+1); i++ {
		var t int
		w[i] = make([]int, 4)
		for t = 0; t < 4; t++ {
			temp[t] = w[i-1][t]
		}
		// each Nk'th word has extra transformation
		if i%Nk == 0 {
			temp = a.subWord(a.rotWord(temp))
			for t = 0; t < 4; t++ {
				temp[t] ^= a.rCon[i/Nk][t]
			}

		} else if Nk > 6 && i%Nk == 4 { // 256-bit key has subWord applied every 4th word
			temp = a.subWord(temp)
		}
		// xor w[i] with w[i-1] and w[i-Nk]
		for t = 0; t < 4; t++ {
			w[i][t] = w[i-Nk][t] ^ temp[t]
		}
	}

	return w
}

func (a *AesCipher) rotWord(w []int) []int {
	tmp := w[0]
	for i := 0; i < 3; i++ {
		w[i] = w[i+1]
	}
	w[3] = tmp
	return w
}

func (a *AesCipher) subWord(w []int) []int {
	for i := 0; i < 4; i++ {
		w[i] = a.sBox[w[i]]
	}
	return w
}

func (a *AesCipher) charCodeAt(s string, n int) rune {
	i := 0
	for _, r := range s {
		if i == n {
			return r
		}
		i++
	}
	return 0
}

```
`pkg/security/aes_test.go`:

```go
package security

import (
	"fmt"
	"math/rand"
	"testing"
	"time"
)

func TestEncryptAndDecrypt(t *testing.T) {
	rand.NewSource(time.Now().UnixNano())
	nonce := time.Now().Unix()
	var tests = []struct {
		key       string
		nBits     int
		plaintext string
	}{
		{"159054a86e3bfb85b5f1991cdb07645e", 256, fmt.Sprintf("这是测试aes-ctr加密内容256.#$5.*x,time:%d", nonce)},
		{"159054a86e3bfb85b5f1991cdb07645e", 192, fmt.Sprintf("这是测试aes-ctr加密内容192.#$5.*x,time:%d", nonce)},
		{"159054a86e3bfb85b5f1991cdb07645e", 128, fmt.Sprintf("这是测试aes-ctr加密内容128.#$5.*x,time:%d", nonce)},
	}
	for _, test := range tests {
		aes, err := NewAesCipher(test.key, test.nBits)
		if err != nil {
			t.Error("NewCipher err", err)
		}
		encode, err := aes.Encrypt(test.plaintext)
		if err != nil {
			t.Error("Encrypt err", err)
		}
		//return nil
		decode, err := aes.Decrypt(encode)
		if err != nil {
			t.Error("Decrypt err", err)
		}
		if string(decode) != test.plaintext {
			t.Error(`Decrypt fail`)
		}
	}
}

func TestDecrypt(t *testing.T) {
	var tests = []struct {
		key        string
		nBits      int
		ciphertext string
		text       string
	}{
		{"159054a86e3bfb85b5f1991cdb07645e", 256, "awI/NII7GQAu0s0w4gwN/1e4htQOkgYcCxUUdbxk7x7/nvwwq6ppLgdMDulefdPWYEgr/PhLD/SzA0WeCJgi8DM=", "这是测试aes-ctr加密内容256.#$5.*x,time:1653634619"},
		{"159054a86e3bfb85b5f1991cdb07645e", 192, "awI/NII7GQDuALyik9ECUmia3dAZA0bWD1PLqn6N+IguhdcsN1yvV0IFEDmEC/iMH14u2TG96/HrBD857dURvOg=", "这是测试aes-ctr加密内容192.#$5.*x,time:1653634619"},
		{"159054a86e3bfb85b5f1991cdb07645e", 128, "awI/NII7GQBp+P+xhXyWUkdrBbSVWRgMh1Ot8pfHrNU0ig+X3bH1SEMWMDiIerhwevvw6rV0VN/Q7Jv8lRtzbHE=", "这是测试aes-ctr加密内容128.#$5.*x,time:1653634619"},
	}
	for _, test := range tests {
		aes, err := NewAesCipher(test.key, test.nBits)
		if err != nil {
			t.Error("NewCipher err", err)
		}
		decode, err := aes.Decrypt(test.ciphertext)
		if err != nil {
			t.Error("Decrypt err", err)
		}
		if string(decode) != test.text {
			t.Error(`Decrypt fail`, test.nBits, string(decode))
		}
	}
}

func BenchmarkEncrypt256(b *testing.B) {
	key := "159054a86e3bfb85b5f1991cdb07645e"
	nBits := 256
	plaintext := "这是测试aes-ctr加密内容256.#$5.*x,time:1653634619"
	aes, err := NewAesCipher(key, nBits)
	if err != nil {
		b.Error("NewCipher err", err)
	}
	for i := 0; i < b.N; i++ {
		ciphertext, err := aes.Encrypt(plaintext)
		if err != nil {
			b.Error("Encrypt err", err)
		}
		_, err = aes.Decrypt(ciphertext)
		if err != nil {
			b.Error("Decrypt err", err)
		}
	}
}

func BenchmarkEncrypt192(b *testing.B) {
	key := "159054a86e3bfb85b5f1991cdb07645e"
	nBits := 192
	plaintext := "这是测试aes-ctr加密内容256.#$5.*x,time:1653634619"
	aes, err := NewAesCipher(key, nBits)
	if err != nil {
		b.Error("NewCipher err", err)
	}
	for i := 0; i < b.N; i++ {
		ciphertext, err := aes.Encrypt(plaintext)
		if err != nil {
			b.Error("Encrypt err", err)
		}
		_, err = aes.Decrypt(ciphertext)
		if err != nil {
			b.Error("Decrypt err", err)
		}
	}
}

func BenchmarkEncrypt128(b *testing.B) {
	key := "159054a86e3bfb85b5f1991cdb07645e"
	nBits := 128
	plaintext := "这是测试aes-ctr加密内容256.#$5.*x,time:1653634619"
	aes, err := NewAesCipher(key, nBits)
	if err != nil {
		b.Error("NewCipher err", err)
	}
	for i := 0; i < b.N; i++ {
		ciphertext, err := aes.Encrypt(plaintext)
		if err != nil {
			b.Error("Encrypt err", err)
		}
		_, err = aes.Decrypt(ciphertext)
		if err != nil {
			b.Error("Decrypt err", err)
		}
	}
}

```
`pkg/security/auth/config.go`:

```go
package auth

import (
	"context"
	"github.com/mkrss/plus-core/core/v2/cache"
	"github.com/mkrss/plus-core/core/v2/logger"
	"github.com/mkrss/plus-core/pkg/v2/security"
	"time"
)

type Config struct {
	Cache             cache.ICache                                                        // API Key -> Secret 缓存实现（支持 Redis）
	Logger            logger.ILogger                                                      // 日志记录接口（支持 traceID 日志输出）
	TraceHeaderKey    string                                                              // 请求中 traceID 所用的 Header 名（例如 Trace-Id）
	APIKeyHeader      string                                                              // 获取 API Key 的 Header 名
	SignatureHeader   string                                                              // 获取签名值的 Header 名
	TimestampHeader   string                                                              // 获取时间戳的 Header 名
	CachePrefix       string                                                              // Redis 缓存前缀
	SignatureStrategy security.SignatureStrategy                                          // 签名策略（如 HMAC 或 RSA）
	GetSecretFunc     func(ctx context.Context, apiKey string) (secret string, err error) // 自定义获取 API Secret 的方法
	EnableReplayCheck bool                                                                // 是否启用防重放签名校验
	EnableIPBan       bool                                                                // 是否启用 IP 封禁机制
	ReplayTTL         time.Duration                                                       // 重放签名有效期（用于标记是否已签过）
	BanDuration       time.Duration                                                       // 达到封禁阈值后封锁时长
	BanExpire         time.Duration                                                       // IP 连续失败计数的过期时间（计数器生命周期） (5 * time.Minute).Seconds()
}

```
`pkg/security/auth/errors.go`:

```go
package auth

import (
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

var (
	ErrMissingHeader     = gerror.NewCode(gcode.New(210, "msg_missing_required_headers", nil))
	ErrInvalidTimestamp  = gerror.NewCode(gcode.New(211, "msg_invalid_or_expired_timestamp", nil))
	ErrInvalidAPIKey     = gerror.NewCode(gcode.New(212, "msg_authentication_failed", nil))
	ErrSignatureMismatch = gerror.NewCode(gcode.New(213, "msg_invalid_signature", nil))
	ErrReplayAttack      = gerror.NewCode(gcode.New(214, "msg_replay_attack_detected", nil))
	ErrIPBanned          = gerror.NewCode(gcode.New(215, "msg_client_ip_is_banned", nil))
)

```
`pkg/security/auth/verifier.go`:

```go
package auth

import (
	"bytes"
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/mkrss/plus-core/core/v2/cache"
	"github.com/mkrss/plus-core/core/v2/logger"
	"github.com/mkrss/plus-core/pkg/v2/security"
	"io"
)

type Verifier struct {
	config   *Config
	cache    cache.ICache
	logger   logger.ILogger
	traceKey string
	strategy security.SignatureStrategy
}

func NewVerifier(config *Config) *Verifier {
	return &Verifier{
		config:   config,
		cache:    config.Cache,
		logger:   config.Logger,
		traceKey: config.TraceHeaderKey,
		strategy: config.SignatureStrategy,
	}
}

func (v *Verifier) VerifyRequest(r *ghttp.Request) error {
	key := r.Header.Get(v.config.APIKeyHeader)
	sig := r.Header.Get(v.config.SignatureHeader)
	tsStr := r.Header.Get(v.config.TimestampHeader)
	traceID := r.Header.Get(v.traceKey)
	clientIP := r.RemoteAddr
	ctx := r.GetCtx()

	if v.config.EnableIPBan && v.isBanned(ctx, clientIP) {
		v.log(ctx, "ip banned", traceID)
		return ErrIPBanned
	}

	if key == "" || sig == "" || tsStr == "" {
		if v.config.EnableIPBan {
			v.trackFailure(ctx, clientIP)
		}
		v.log(ctx, "missing headers", traceID)
		return ErrMissingHeader
	}

	ts, err := security.ParseTimestamp(tsStr)
	if err != nil || !security.IsTimestampValid(ts) {
		if v.config.EnableIPBan {
			v.trackFailure(ctx, clientIP)
		}
		v.log(ctx, "invalid timestamp", traceID)
		return ErrInvalidTimestamp
	}

	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))

	secret, err := v.getSecretFromKey(ctx, key)
	if err != nil {
		if v.config.EnableIPBan {
			v.trackFailure(ctx, clientIP)
		}
		v.log(ctx, "invalid apiKey", traceID)
		return ErrInvalidAPIKey
	}

	signingString := security.BuildSigningString(r.Method, r.URL.Path, r.URL.Query(), body, ts)
	//v.Debug(ctx, "signingString:", signingString)
	//v.Debug(ctx, "secret:", secret)
	//v.Debug(ctx, "sig:", sig)
	if v.config.EnableReplayCheck && v.isReplay(ctx, sig, ts) {
		if v.config.EnableIPBan {
			v.trackFailure(ctx, clientIP)
		}
		v.log(ctx, "replay attack", traceID)
		return ErrReplayAttack
	}

	if !v.strategy.Verify(signingString, secret, sig) {
		if v.config.EnableIPBan {
			v.trackFailure(ctx, clientIP)
		}
		v.log(ctx, "signature mismatch", traceID)
		return ErrSignatureMismatch
	}

	return nil
}

func (v *Verifier) getSecretFromKey(ctx context.Context, apiKey string) (string, error) {
	secret, err := v.config.GetSecretFunc(ctx, apiKey)
	if err != nil {
		return "", err
	}
	if secret != "" {
		return secret, nil
	}
	return "", ErrInvalidAPIKey
}

func (v *Verifier) Debug(ctx context.Context, key string, val ...interface{}) {
	if v.logger != nil {
		v.logger.Debugf(ctx, "auth debug [%s] val=%s", key, val)
	}
}

func (v *Verifier) log(ctx context.Context, reason, traceID string) {
	if v.logger != nil {
		v.logger.Debugf(ctx, "auth failed [%s] traceID=%s", reason, traceID)
	}
}

func (v *Verifier) isReplay(ctx context.Context, sig string, ts int64) bool {
	key := v.config.CachePrefix + "sig:" + sig

	exists, _ := v.cache.Get(ctx, key)
	if exists.Int() == 1 {
		return true
	}
	_ = v.cache.Set(ctx, key, 1, int(v.config.ReplayTTL))
	return false
}

func (v *Verifier) trackFailure(ctx context.Context, ip string) {
	key := v.config.CachePrefix + "ban:" + ip

	failures, _ := v.cache.Increase(ctx, key)
	if failures == 1 {
		_ = v.cache.Expire(ctx, key, v.config.BanExpire)
	}
	if failures >= 5 {
		_ = v.cache.Set(ctx, key+":block", 1, int(v.config.BanDuration))
	}
}

func (v *Verifier) isBanned(ctx context.Context, ip string) bool {
	val, _ := v.cache.Get(ctx, v.config.CachePrefix+"ban:"+ip+":block")
	return val.String() == "1"
}

```
`pkg/security/rc4.go`:

```go
package security

import (
	"crypto/rc4"
	"encoding/base64"
	"encoding/hex"
	"math"
	"math/rand"
	"net/url"
	"strings"
)

const (
	DefaultRC4Key        = "159054a86e3bfb85b5f1991cdb07645e"
	salt          uint8  = 67
	subLen        int    = 76
	CryptoRC4Name string = "rc4"
)

type Rc4Cipher struct {
	Key string `json:"key" yaml:"key"`
}

type Rc4CipherConfig Rc4Cipher

func NewRc4Cipher(key string) *Rc4Cipher {
	return &Rc4Cipher{Key: key}
}

func (r *Rc4Cipher) String() string {
	return CryptoRC4Name
}

func (r *Rc4Cipher) Encrypt(plaintext string) (string, error) {
	c, err := rc4.NewCipher([]byte(r.Key))
	if err != nil {
		return "", err
	}
	src := []byte(base64.StdEncoding.EncodeToString([]byte(r.EncodeURIComponent(plaintext))))
	dst := make([]byte, len(src))
	c.XORKeyStream(dst, src)
	return base64.StdEncoding.EncodeToString(dst), nil
}

func (r *Rc4Cipher) Decrypt(ciphertext string) ([]byte, error) {
	src, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, err
	}
	c, err := rc4.NewCipher([]byte(r.Key))
	if err != nil {
		return nil, err
	}
	dst := make([]byte, len(src))
	c.XORKeyStream(dst, src)
	str, err := base64.StdEncoding.DecodeString(string(dst))
	if err != nil {
		return nil, err
	}
	code := r.DecodeURIComponent(string(str))

	return []byte(code), nil
}

func (r *Rc4Cipher) EncodeURIComponent(str string) string {
	return url.QueryEscape(str)
}

func (r *Rc4Cipher) DecodeURIComponent(str string) string {
	q, err := url.QueryUnescape(str)
	if err != nil {
		return str
	}
	return q
}

func (r *Rc4Cipher) encrypt(plaintext string) (string, error) {
	c, err := rc4.NewCipher([]byte(r.Key))
	if err != nil {
		return "", err
	}
	src := []byte(plaintext)
	dst := make([]byte, len(src))
	c.XORKeyStream(dst, src)
	return hex.EncodeToString(dst), nil
}

func (r *Rc4Cipher) decrypt(ciphertext string) ([]byte, error) {
	src, err := hex.DecodeString(ciphertext)
	if err != nil {
		return nil, err
	}
	c, err := rc4.NewCipher([]byte(r.Key))
	if err != nil {
		return nil, err
	}
	dst := make([]byte, len(src))
	c.XORKeyStream(dst, src)

	//return string(dst), nil
	return dst, nil
}

// Rc4ClientEncrypt Client RC4 Config file Encrypt
func (r *Rc4Cipher) Rc4ClientEncrypt(plaintext string) (string, error) {
	bw := make([]byte, 0)
	pad := []uint8{2, 0, 0, 0}
	bw = append(bw, pad...)
	key := make([]uint8, 16)
	for i := 0; i < 16; i++ {
		c := uint8(r.RandInt(1, 256))
		s := (c ^ salt) % c
		bw = append(bw, c)
		key[i] = s
	}
	c, err := rc4.NewCipher(key)
	if err != nil {
		return "", err
	}
	src := []byte(plaintext)
	dst := make([]byte, len(src))
	c.XORKeyStream(dst, src)
	bw = append(bw, dst...)
	return base64.StdEncoding.EncodeToString(bw), nil
}

// Rc4ClientDecrypt Client RC4 Config file Decrypt
func (r *Rc4Cipher) Rc4ClientDecrypt(ciphertext string) (string, error) {
	src, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	key := make([]uint8, 16)
	for i := 0; i < 16; i++ {
		s := src[i+4]
		key[i] = (s ^ salt) % s
	}
	c, err := rc4.NewCipher(key)
	if err != nil {
		return "", err
	}
	dst := make([]byte, len(src)-20)
	c.XORKeyStream(dst, src[20:])

	return string(dst), nil
}

// CiphertextFormat Client encrypt content format
func (r *Rc4Cipher) CiphertextFormat(ciphertext string) string {
	str := ""
	l := int(math.Ceil(float64(len(ciphertext)) / float64(subLen)))
	for i := 0; i < l; i++ {
		if (i+1)*subLen < len(ciphertext) {
			str += ciphertext[i*subLen:(i+1)*subLen] + "\n"
		} else {
			str += ciphertext[i*subLen:]
		}
	}

	return str
}

func (r *Rc4Cipher) CiphertextReplace(ciphertext string) string {
	return strings.Replace(ciphertext, "\n", "", -1)
}

func (r *Rc4Cipher) RandInt(min, max int) int {
	if min >= max || min == 0 || max == 0 {
		return max
	}
	return rand.Intn(max-min) + min
}

```
`pkg/security/rc4_test.go`:

```go
package security

import (
	"bytes"
	"fmt"
	"os"
	"testing"
	"time"
)

func BenchmarkRc4Cipher_EncryptAndDecrypt(b *testing.B) {
	nonce := time.Now().Unix()
	var tests = []struct {
		key       string
		plaintext string
	}{
		{"159054a86e3bfb85b5f1991cdb07645e", fmt.Sprintf("这是测试rc4加密内容.#$5.*x,time:%d", nonce)},
	}
	for i := 0; i < b.N; i++ {
		rc4 := NewRc4Cipher(tests[0].key)
		encrypt, err := rc4.Encrypt(tests[0].plaintext)
		if err != nil {
			b.Error("RC4 Encrypt err", err)
		}
		decrypt, err := rc4.Decrypt(encrypt)
		if err != nil {
			b.Error("RC4 Decrypt err", err)
		}
		if string(decrypt) != tests[0].plaintext {
			b.Error(`RC4 Decrypt fail`)
		}
	}
}

func TestRc4EncryptDecrypt(t *testing.T) {
	nonce := time.Now().Unix()
	var tests = []struct {
		key       string
		plaintext string
	}{
		{"159054a86e3bfb85b5f1991cdb07645e", fmt.Sprintf("这是测试rc4加密内容.#$5.*x,time:%d", nonce)},
		{"159054a86e3bfb85b5f1991cdb07645e", fmt.Sprintf("这是测试rc4加密内容.#$5.*x,time:%d", nonce)},
		{"159054a86e3bfb85b5f1991cdb07645e", fmt.Sprintf("这是测试rc4加密内容.#$5.*x,time:%d", nonce)},
	}
	for _, test := range tests {
		rc4 := NewRc4Cipher(test.key)
		encrypt, err := rc4.Encrypt(test.plaintext)
		if err != nil {
			t.Error("RC4 Encrypt err", err)
		}
		decrypt, err := rc4.Decrypt(encrypt)
		if err != nil {
			t.Error("RC4 Decrypt err", err)
		}
		if string(decrypt) != test.plaintext {
			t.Error(`RC4 Decrypt fail`)
		}
	}
}
func TestRc4Decrypt(t *testing.T) {
	plaintext := `{"nickname":"","loginIp":469982874,"loginMacCode":"c4f174bd56e5c497254c390fd9223e0549d6ed5f","loginDevice":1,"loginSrc":4,"LoginAddress":"美国 加利福尼亚 洛杉矶 0","sex":"","timestamp":1653051576,"channelId":"800001","head":""}`
	keyStr := "sBymrOdodHQ4mLcnQsehtKWolnMaR0aLmtmFlCZNZsHwVHb2ZASCYW2kdiN7OLX1"
	encrypt := "9BB9F1C0E9267EA7E1B950F865262E67102D46F088F6678F801A9AFE00A346EE9FE7991ACA3D3AF1E60EF8CE5779AC1F39DE7E7286BB9F2174AB94182CB9705A4A64EB39FFE09CD81BC22791D63E0961DDA1AE4EDBA24F05FE3DFD8F4D66A2F7D593C513FD52DB24F62863365CC72EE3EDD98C7991A4FCD5895B9995F6BA0FBE5ED498DC355AA9196A12BFD1FBB16E1F0BD7E27E6454D81227CACC0B8405C13B3A0BD07FC88BBCFC4C3D810EF9233D069227D57844BC973A891EB6A8E7F5F24BF7E97DC1060977687BF18F774999C3F7CB4B1F314DDE9C0FBD19FF2CF922445FE26745360F5264968DA8D07956"
	c := NewRc4Cipher(keyStr)
	decrypt, err := c.decrypt(encrypt)
	if err != nil {
		t.Error("RC4 Decrypt err", err)
	}
	//err = ioutil.WriteFile("test.json", []byte(decrypt), 0644)
	//if err != nil {
	//	panic(err)
	//}
	if bytes.Compare(decrypt, []byte(plaintext)) != 0 {
		t.Error(`Decrypt fail`)
	}
	//fmt.Println(decrypt)
}

func TestRc4EncryptAndDecrypt(t *testing.T) {
	keyStr := "sBymrOdodHQ4mLcnQsehtKWolnMaR0aLmtmFlCZNZsHwVHb2ZASCYW2kdiN7OLX1"
	plaintext := "{\"UserName\":\"d1a3a79eb27920febcec43\",\"Password\":\"aa123456\",\"loginIp\":\"1275925876\",\"loginMacCode\":\"a598e745b7d9666ef5a550d8aef79cd2\",\"SMSCode\":\"12344\",\"loginDevice\":\"1\",\"RegDevice\":\"1\"}"
	c := NewRc4Cipher(keyStr)
	encrypt, err := c.encrypt(plaintext)
	if err != nil {
		t.Error("RC4 Encrypt err", err)
	}
	decrypt, err := c.decrypt(encrypt)
	if err != nil {
		t.Error("Rc4Decrypt error:", err)
	}
	if bytes.Compare(decrypt, []byte(plaintext)) != 0 {
		t.Error(`Decrypt fail`)
	}
}

func BenchmarkRc4EncryptAndDecrypt(b *testing.B) {
	keyStr := "sBymrOdodHQ4mLcnQsehtKWolnMaR0aLmtmFlCZNZsHwVHb2ZASCYW2kdiN7OLX1"
	plaintext := "{\"UserName\":\"d1a3a79eb27920febcec43\",\"Password\":\"aa123456\",\"loginIp\":\"1275925876\",\"loginMacCode\":\"a598e745b7d9666ef5a550d8aef79cd2\",\"SMSCode\":\"12344\",\"loginDevice\":\"1\",\"RegDevice\":\"1\"}"
	c := NewRc4Cipher(keyStr)
	for i := 0; i < b.N; i++ {
		encrypt, err := c.encrypt(plaintext)
		if err != nil {
			b.Error("RC4 Encrypt err", err)
		}
		decrypt, err := c.decrypt(encrypt)
		if err != nil {
			b.Error("RC4 Decrypt err", err)
		}
		if bytes.Compare(decrypt, []byte(plaintext)) != 0 {
			b.Error(`Decrypt fail`)
		}
	}
}

func TestRc4ClientEncryptAndDecrypt(t *testing.T) {
	plaintext := `{
    "version": "1.0.108",
    "msg": "",
    "ip": "127.0.0.1",
    "port": "13000",
    "sourceID": "CLMwZxSK",
    "sourceIDWeb": "sTyp4RgA",
    "shieldstatus": "false",
    "OpenAnWeishi":"true",
	"checkSimulator":"false",
    "clienturl": "http://tm9527.com/?channelCode=8001",
    "downloadurl": "http://taojin.kim",
    "apkurl": "http://dsndn.oss-cn-hongkong.aliyuncs.com/dsn.apk",
    "ipaurl": "itms-services://?action=download-manifest&url=https://tmylg.oss-cn-hangzhou.aliyuncs.com/tmassets/ipa/800001.plist",
    "recharge":"",
    "RegisterWebURL" : "http://127.0.0.1:13088/Register",
    "CheckCodeAgoWebURL" : "",
    "OnQueryAccWebURL" : "",
    "SetAccPasswordWebURL" : "http://127.0.0.1:13088/ResetPwd",
    "PayWebURL" : "",
    "BindAccount" : "http://127.0.0.1:13088/BindPhone",
    "QRCodeURL" : "",
    "SendMsgOnPcWebURL" : "http://127.0.0.1:13088/SendSms",
    "CheckMsgOnPcWebURL" : "",
    "HOST" : "https://jhgg.oss-accelerate.aliyuncs.com/",
    "TgHttpUrl" : "http://127.0.0.1:13088/",
    "kefuUrl" :  "https://talk.nanfengmao1.com/kf.html",
    "NOTICE" : "http://127.0.0.1:13088/GetServiceInfo?p=C5ACFD8CB87F35F2E8F944F362323160487104AF809A21999F1899E20BA951E5C9F6870A83616ABDBB72BC9B2633FB493ED7693481E98B2576ECC61B3FEF7D1C4D69F938FCF1C9D807C470D0D9391E618EB4AD4FC7F54D45AC3DBE9B5361F8AB97C99E72AB149774A62F6F3655D67BA9BC82C719D6E2E8DD98418EFCAFEE43E62995CF9D751BE81E62537D5D4771C1C60E040EFBB7EE54C3B8601FD81DD74E8428DF41D74F330729F6B8901BE83A3A46CF7AC47243AD883DCE41FEFEA1A4A01EA2F874D5030F616B7EE588725A8782B19118546B4D97E352BA15EE31FF70515BB6605F25420161D799A7D769197A9752FF7A23DFF260EAFF9CD3823BC2279C82F702EA2B71A99B45DDBB37DE9474C0D62E61E9B20DD924CB8A4903702D981CFD666A443526F5E0902B76EC84A4FB56DD31898C3FEB8733785AA0C5BB13F8A385B130072EB1B9BCA30B559EB21ADE59BCB37EB6DE1D0E05A855AF00971858A87C7C4364D5031FBF47B1A4E856F3B4F85249133ED97FFFAF3C54D19F54E96CB8858EE158DA57C7297C6D50E4F09207CB2983D78386656927A4E2F10F482B55ED1C9C1FBED0EE2CEB3B9150AA457CD50557CD7A16433793BB4327",
	"channel": "http://127.0.0.1:13087/GetChannelId",
	"getip":"http://api.ip138.com/ipv4/?token=22593ac90f78a4001d7350148bf1350d",
	"debugMacCodes":"2d8fa5bf61e18ee38e170cfc031c63c4,"
}`
	c := NewRc4Cipher("")
	encrypt, err := c.Rc4ClientEncrypt(plaintext)
	if err != nil {
		t.Error("RC4 Client Encrypt err", err)
	}
	decrypt, err := c.Rc4ClientDecrypt(c.CiphertextReplace(c.CiphertextFormat(encrypt)))
	if err != nil {
		t.Error("RC4 Client Decrypt err", err)
	}
	if decrypt != plaintext {
		t.Error(`Client Decrypt fail`)
	}
}

func TestRc4ClientDecrypt(t *testing.T) {
	plaintext := `{
    "version": "1.0.108",
    "msg": "",
    "ip": "127.0.0.1",
    "port": "13000",
    "sourceID": "CLMwZxSK",
    "sourceIDWeb": "sTyp4RgA",
    "shieldstatus": "false",
    "OpenAnWeishi":"true",
	"checkSimulator":"false",
    "clienturl": "http://tm9527.com/?channelCode=8001",
    "downloadurl": "http://taojin.kim",
    "apkurl": "http://dsndn.oss-cn-hongkong.aliyuncs.com/dsn.apk",
    "ipaurl": "itms-services://?action=download-manifest&url=https://tmylg.oss-cn-hangzhou.aliyuncs.com/tmassets/ipa/800001.plist",
    "recharge":"",
    "RegisterWebURL" : "http://127.0.0.1:13088/Register",
    "CheckCodeAgoWebURL" : "",
    "OnQueryAccWebURL" : "",
    "SetAccPasswordWebURL" : "http://127.0.0.1:13088/ResetPwd",
    "PayWebURL" : "",
    "BindAccount" : "http://127.0.0.1:13088/BindPhone",
    "QRCodeURL" : "",
    "SendMsgOnPcWebURL" : "http://127.0.0.1:13088/SendSms",
    "CheckMsgOnPcWebURL" : "",
    "HOST" : "https://jhgg.oss-accelerate.aliyuncs.com/",
    "TgHttpUrl" : "http://127.0.0.1:13088/",
    "kefuUrl" :  "https://talk.nanfengmao1.com/kf.html",
    "NOTICE" : "http://127.0.0.1:13088/GetServiceInfo?p=C5ACFD8CB87F35F2E8F944F362323160487104AF809A21999F1899E20BA951E5C9F6870A83616ABDBB72BC9B2633FB493ED7693481E98B2576ECC61B3FEF7D1C4D69F938FCF1C9D807C470D0D9391E618EB4AD4FC7F54D45AC3DBE9B5361F8AB97C99E72AB149774A62F6F3655D67BA9BC82C719D6E2E8DD98418EFCAFEE43E62995CF9D751BE81E62537D5D4771C1C60E040EFBB7EE54C3B8601FD81DD74E8428DF41D74F330729F6B8901BE83A3A46CF7AC47243AD883DCE41FEFEA1A4A01EA2F874D5030F616B7EE588725A8782B19118546B4D97E352BA15EE31FF70515BB6605F25420161D799A7D769197A9752FF7A23DFF260EAFF9CD3823BC2279C82F702EA2B71A99B45DDBB37DE9474C0D62E61E9B20DD924CB8A4903702D981CFD666A443526F5E0902B76EC84A4FB56DD31898C3FEB8733785AA0C5BB13F8A385B130072EB1B9BCA30B559EB21ADE59BCB37EB6DE1D0E05A855AF00971858A87C7C4364D5031FBF47B1A4E856F3B4F85249133ED97FFFAF3C54D19F54E96CB8858EE158DA57C7297C6D50E4F09207CB2983D78386656927A4E2F10F482B55ED1C9C1FBED0EE2CEB3B9150AA457CD50557CD7A16433793BB4327",
	"channel": "http://127.0.0.1:13087/GetChannelId",
	"getip":"http://api.ip138.com/ipv4/?token=22593ac90f78a4001d7350148bf1350d",
	"debugMacCodes":"2d8fa5bf61e18ee38e170cfc031c63c4,"
}`
	ciphertext := `AgAAAE/GwEdd2Qm9k1cTqtHVyhXcKqExG1m9mTyNbZF6weFo7jhNcyMx4ZiQ63RWWoJiCHF/FX4T
cDbCzgzwnmaEIF+DAyYS+viWd9XwRP88QpSOOym4yMkk2lQkoBADHXQsrlNd3qMgArybjtoipXpF
0qhjQ/9Yssj9j1Y5o9NQLokJrkqBUA4XXsQFeJmZgs9rMDdCbdY+MWKdlh0eK1eUI7CMGUW6LTI2
wArrwRy1DrcC+a+dwdq00u8bvJCbYOnNr4v7jgOdgpr8sAIsqwDrqc/vBZXRr+EsM3EIqWjPbbo0
BCThuwh5Fwfyy3nkG1EgEB7YaZjdClW6v1HCLMD5kS+LE3EIYK+kH+RvkgkuyZ42kMX3wRGoSoE2
Y1s3k0rdjiP1cmhNQROsda/qOLEpiltKvc/QDili6xH/TqeAb2QwjBert2B/LPKHQgZtgtVeg7Wr
Hs1C4D5TdPTKMnZqYgQ2J1CqWZytW1J1pi7IbtIUm4AAK5zBZs0RktjluNfLDJCrpFYWVuE2Uhn+
VZ/NMH/WarcHDUao5fnD4ucTk364uas/8TnhedbXj5qiTwyAVTiVQ9SDuK6A6zKFmffnTZ0tATuP
lQOaier4rkTehgxNvHI9RAk0okC0IUlkyfusyArzatm0Y3gymuX3LotFuAsA9NZADyiweDi3hfDX
0auma8lT/s0shfZwBfosYcNqc/bvnUn/w6/X0IWbp7Z5pHhNDx1hjVCQcv4M5kqCJMkJey/+DB5Y
tZJv9W257ibmkLV5MMVpCyd3YKhlAxqGCkEAYguQFBx3Sm1YQw+QeuHgGsHIzL7zhNxKSk7E1sGR
yKrjb1+IX3gHFP+cppzEHM24AfBl+tqWvWTnKW/wiipn1pch17i+SJWbn3URhwhMpu8Gq3r8hBG4
bMZNJLe9KGLwnpOUHQjWlRRXFaVY4D9eVdI3+/9M7nQOiJCTGlL3zIh1tscKt4IrKRneRGyPGd+5
1piOF9r6ZJ5QQUqxBa8T1Xsi7znOgnll5g97h/msT37e2KM05pLqZEbG5bJzcXlKL5qhmCT6RkdL
8pl+4HGb/CRUtBy+pJHkcW8WfsmtMT+5tbWKAcQpAYGL1Xl0SdY8cQ+BvmahIGq1HsRk6N9qhyP8
6Q9mhI4ZhONAHV/MqTpvOQHzIIq4g2y0els8DtfgQCQ6twiGDv1zZrSwEwaIk5NShIx3h5+T4DdP
q3v1TcVvDSocko5YeMYFRHdiNXgeHnjdSr7gKgXf0duUMyx47KSy1HPcfJodrgX1/g+s8NzfNLff
81MGt6vxNXmodvjGBq1DoFBx3Mo2T8xE37OfY7+dd4Q0E+RliIu0syG792LfYDzDMhY+R+Vp+a0D
n2FvvG+iO61+C7AhTNM//f0fDO5h12AITuA5uih5SMRVNTrHU9x12h63fBW1J24m5mnpKoHWZbbw
rDrtG/9wnywV4urRMofSS9tSkW5iSDg0et4ZRSRLbBOUM8mIDRu6OJsI3KNlnPYY9ab/4tu+oOHE
CQ4slgXKFboIYs5wAv0lVeS6tIcXN7coOpy7X6BLucpGkx0I/2wyQjMscM24eBLyF5IhI/X8jjlr
3TJCraK13hC3ghzpEU9/QG1NnFobBVX0u5ckTGEg35Bvw+ovQJyHuEHEMHocMAaiWkJB28b6Fr1F
HjEqXBFyRhYzxXpsw1gk+efXJElEcwsk9UVejdWP8Q0tpD9sQSu4zecG8bLG25uZUs7isQV54/EI
Z9KiLUuu7kCgfusdB0/gWGCp/iAYOhjW4C4OwMv+nDmbwYr+1bgEkRsXiMdtYHywjH7XW8xbprm1
pna2O/Yl2zhUOwlFzSDI82+CumO/Oxe1Xa62Mf0eTKeqUj115arAn9S0STPSjXv44hJTSwNRzTno
S/2Q30aUBA1qiKj+IOXbixBcqpQ11lVG5xjpWv71CZ3zoqqfIgExmRsP2H6W0hl3kT9txppqtoLT
WxDIYsw/UTVMq55qztjrdV670W2bsvHHJqd9rltTz3qEORvOXotKBUusjkfP7A02RwVuz2YKh0OV
IcN3q+2lzrMScCka/LjPp88IIFPN05tVOVR+jrTfwCvGk5eMxtj7SncKpfn4o2cIdQNCBKoNjd9r
1lmhZf4aKexPZ7bo+5g4prlLkmz+4mns5YXI2xzu7KHEagLB3iqUVGnDo4UXu9nKnbkpG6bATQ49
smbtLgnE3JoOLv1egbEMfBaZHOLJc38Ds8NrN6pU0dpjEaLMrz2ECKH2JhvkKGXGsJarY6ulSZDz
eeJJZ6r/Yo2iepDBRYG7PFCi7erPJPFNrmteC761GIFTIvBaTWXn+etjP9caWcU9WWMRzm0nbOWG
S4Uqp8ZI8Ht58IlFKDx9Qy4DiWtSz01rW6oNWywPzdjG5tL7tykIPxN4P4yfMzPj4pF/aar0Gxnk
ncCF5nUlMZUXWxPl8D9r4b+aX0jKEqpf2p6ft/EprnAkwdBeLQwrOTS4F8iPXMfEW8JSLLCFQeNU
DrOUcd+Fd91/+josIJA1dDcISo2SLsxCGtOgH4G+jQBXEuPfBf+x6nHPeYC965zk2LfPHNk1PMsP
4guYvSXqv9TVUh2r+rNi05iw4nL4WF1w2mcGlFaHTZg9Uhj9scNX09v6wR0kU3VrtVmsbfZFlFFq
0ghCz+yD9AzXbHF3obWEfwto1UmXUWiq9yBdTvmtk7L+fcDKj43T1VO2Pasc0AogMDmxXGagzbTT
kU+uLae4PWZtUcYMW3kZOpF3ZWeOQYs3KvQzk5PfQ4KP7OKLB/Us8BAH02IFWfATGVyeSnptH6Tv
nX0LhIUu5hxw2dIafzOCkMJOraxkf+ja2/cL4UstesX4QiUVGTw4vhSS5mvFp1vG9BQTZZIxoQR6
RFeUIM/buOQXvr8piwDgy6WRG+u/iAXlUgJWgcnTShgq/Q3ztD8BOJjCetlrQdkzI/uSlRv2ZMiy
7l5ogVMK8IywtL3Ks5tAs1LCOMVUseFnZOJ+jg==`
	c := NewRc4Cipher("")
	decrypt, err := c.Rc4ClientDecrypt(c.CiphertextReplace(ciphertext))
	if err != nil {
		t.Error("RC4 Client Decrypt err", err)
	}
	err = os.WriteFile("test.json", []byte(decrypt), 0644)
	if err != nil {
		panic(err)
	}
	//fmt.Println([]byte(plaintext))
	if decrypt != plaintext {
		t.Error(`Client Client Decrypt fail`)
	}
}

```
`pkg/security/rsa.go`:

```go
package security

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"net/url"
)

const (
	CryptoRSAName   = "rsa"
	RsaPublicKeyTpl = `-----BEGIN PUBLIC KEY-----
%s
-----END PUBLIC KEY-----`
	RsaPrivateKeyTpl = `-----BEGIN RSA PRIVATE KEY-----
%s
-----END RSA PRIVATE KEY-----`
)

type RsaCipher struct {
	PubKey     string
	PriKey     string
	PublicKey  *rsa.PublicKey
	PrivateKey *rsa.PrivateKey
}

type RsaCipherConfig struct {
	PublicKey  string `yaml:"publicKey" json:"publicKey"`
	PrivateKey string `yaml:"privateKey" json:"privateKey"`
}

type RsaCiphersConfig struct {
	Client RsaCipherConfig `yaml:"client" json:"client"`
	Server RsaCipherConfig `yaml:"server" json:"server"`
}

func NewRsaCipher(pubKey, priKey string) (*RsaCipher, error) {
	c := &RsaCipher{
		PubKey: fmt.Sprintf(RsaPublicKeyTpl, pubKey),
		PriKey: fmt.Sprintf(RsaPrivateKeyTpl, priKey),
	}
	// PublicKey
	block, _ := pem.Decode([]byte(c.PubKey))
	publicKeyInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	c.PublicKey = publicKeyInterface.(*rsa.PublicKey)
	// PrivateKey
	block, _ = pem.Decode([]byte(c.PriKey))
	c.PrivateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (a *RsaCipher) String() string {
	return CryptoRSAName
}

func split(buf []byte, lim int) [][]byte {
	//glog.Debug(context.Background(), "长度:", len(buf))
	var chunk []byte
	chunks := make([][]byte, 0, len(buf)/lim+1)
	for len(buf) >= lim {
		chunk, buf = buf[:lim], buf[lim:]
		chunks = append(chunks, chunk)
	}
	if len(buf) > 0 {
		chunks = append(chunks, buf[:])
	}
	return chunks
}

func (a *RsaCipher) Encrypt(plainText string) (cryptText string, err error) {
	//maxEncryptBlockLen := publicKey.N.BitLen()/8 - 11
	maxEncryptBlockLen := ((a.PublicKey.N.BitLen() + 7) >> 3) - 11
	chunks := split([]byte(a.EncodeURIComponent(plainText)), maxEncryptBlockLen)
	buffer := bytes.NewBufferString("")
	for _, chunk := range chunks {
		byteCode, err := rsa.EncryptPKCS1v15(rand.Reader, a.PublicKey, chunk)
		if err != nil {
			return "", err
		}
		buffer.Write(byteCode)
	}

	return base64.StdEncoding.EncodeToString(buffer.Bytes()), nil
}

func (a *RsaCipher) Decrypt(cryptText string) (plainText []byte, err error) {
	//maxDecryptBlockLen := privateKey.N.BitLen() / 8
	maxDecryptBlockLen := (a.PrivateKey.N.BitLen() + 7) >> 3
	decodeString, err := base64.StdEncoding.DecodeString(cryptText)
	if err != nil {
		return []byte{}, err
	}
	chunks := split(decodeString, maxDecryptBlockLen)
	buffer := bytes.NewBufferString("")
	for _, chunk := range chunks {
		decrypted, err := rsa.DecryptPKCS1v15(rand.Reader, a.PrivateKey, chunk)
		if err != nil {
			return []byte{}, err
		}
		buffer.Write(decrypted)
	}
	str := a.DecodeURIComponent(string(buffer.Bytes()))
	return []byte(str), err
}

func (a *RsaCipher) EncodeURIComponent(str string) string {
	r := url.QueryEscape(str)
	//r = strings.Replace(r, "+", "%20", -1)
	return r
}

func (a *RsaCipher) DecodeURIComponent(str string) string {
	r, err := url.QueryUnescape(str)
	if err != nil {
		return str
	}
	return r
}

```
`pkg/security/rsa_test.go`:

```go
package security

import (
	"fmt"
	"testing"
	"time"
)

const (
	ServerRsaPublicKey  = `MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQDmzvnyyKiUcTkMpJIzW7e+svMqa8KEu8zoq8iPbb3SUtDbZjEgbq+yUGUhxRi84HWD72dmBZfQM6xbewf3sirb5nMwYcQcVRqSd7pqPIYbslLNFIE+l97p//egzEH0TdJSlEKA85JY8SKemznmc6OLXBjlGC6GZlh1Hc/PnXsgvQIDAQAB`
	ServerRsaPrivateKey = `MIICXQIBAAKBgQDmzvnyyKiUcTkMpJIzW7e+svMqa8KEu8zoq8iPbb3SUtDbZjEgbq+yUGUhxRi84HWD72dmBZfQM6xbewf3sirb5nMwYcQcVRqSd7pqPIYbslLNFIE+l97p//egzEH0TdJSlEKA85JY8SKemznmc6OLXBjlGC6GZlh1Hc/PnXsgvQIDAQABAoGAKm8pMwLDQ69hTrq/CmQ1bwEVhdoUBDVG4gwbLot9l7qUHZI3PAA9myn+veuvtaIK2Pvd5brng2bMrHD9MQP3rubUUzmtzvWZSHk039MgVQp4WKnrKWqKNxquNAvxxzRP+MOxYKmT83CJUN681kQHVjVuMPlaELfQm1ALofFNiUECQQD3/+MSl0nrsIjxe/1IMGUeo+NbL+OVFPNJAFExEVHJ75aD5XWgk4DtykMT4C/K1aJTeJTPOBw7OSecWso45FhxAkEA7kEdzUXWOj3dMZGgZHMdah3hidBslpESrWt4x2hnZ8BglVJOomGDNSb+O94Z0ezGygZ61JKuit+qowciT5ZTDQJBAOQxiTBfEv6Str909k7JcRIrfRU30HIqD93ZM9wxco+cLGP67Cwv7Y9f8C7Gt1MtFis2Jb8ygw+ffKorBC4rNpECQQDQ5ulxjhVbddjXWJ+w07przA1wX/6GOmeNBRmehm18bBKDeuqVuDhqR2lNJt2u0hQvGWVjs8U04Q5l6aBs9hqVAkBKgLlxPL9liwspWwSvwXH42iV1Qfuq0HxEkme8qMMhY6JATT3+fwHdfIQ/ZLOtUJnDW0Y0Z/ScroYAwuBK20TF`
	ClientRsaPublicKey  = `MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQDIswTRdjsY315O3o3XlLaI2FCLUsy8YlZ164pEtXzMxv756+FIX1ffGBJ1c4JXp4gar2INAmvAYEJi0ELQo4ilJl/y4n1IWH5T8DwH8qlZeOzxL7CwmtkbE28RlIepMAfPpTjWw3XrK+IP0g1y+F6di/Cy5QAL+iWDLh+GTQERpQIDAQAB`
	ClientRsaPrivateKey = `MIICXAIBAAKBgQDIswTRdjsY315O3o3XlLaI2FCLUsy8YlZ164pEtXzMxv756+FIX1ffGBJ1c4JXp4gar2INAmvAYEJi0ELQo4ilJl/y4n1IWH5T8DwH8qlZeOzxL7CwmtkbE28RlIepMAfPpTjWw3XrK+IP0g1y+F6di/Cy5QAL+iWDLh+GTQERpQIDAQABAoGABEf9VFKHVDJ/moMY135unmCu5ynvAB3A5mcN3gVZEi00hzRG6/pMr4+d5S9/mksSli8jkk946POktuLmafjzEzke+Vz1f64c7E83tXw1dK1/iLN6s8OdHn/aIR8Ij9ddfKscbA4+pXZSG0VUL4Lex0nkuaSfWfNRtrYXwgMbloECQQDrQMKEZ08b8XPBKPNofLinQmWI0IZfwQwhqTbjyqiuskwr79avDkrmQwdCTR0I/kkLEWcrNArbg68TJ5tceIcxAkEA2mYmfcppYFTDl3Ln37ObhFnv0LxpiDVWLtHDCcrCQhkUBy+EK1llfzMRdGIPDtHVqYWnCdIgIIZa6ooG+zo8tQJAeSOQxoM4Hkh39cgzhuNqZl5vUEMoXphWueKbrDLIJ6USSjGnV99BPE7Zpw90WxQt4rAkcv/Kc3zcoz1q5/P8kQJAWAv4lpvksa5akBMGAfyRxODROtDKptwB26w7OhZhDG650U/JtAQ9U/ONpOLneS0FO2ujdOUeiJ5Bxu5QdDX9RQJBALkJaLlC74EvcP5G89qN/eMSnuPF7ngVtLdhs/lyAj89pPAbMC3Gv/yAKYjgI6dZ6g3x9Y8UGd1eUxZgRlmfVVI=`
)

func TestRsaEncryptAndDecrypt(t *testing.T) {
	c, err := NewRsaCipher(ServerRsaPublicKey, ClientRsaPrivateKey)
	if err != nil {
		t.Error("Client NewRsaCiphers err", err)
	}
	s, err := NewRsaCipher(ClientRsaPublicKey, ServerRsaPrivateKey)
	if err != nil {
		t.Error("Server NewRsaCiphers err", err)
	}
	nonce := time.Now().Unix()
	var tests = []struct {
		plaintext string
	}{
		{fmt.Sprintf("这是测试RSA加密内容.#$5.*x,time:%d", nonce)},
	}
	for _, test := range tests {
		// client test
		encrypt, err := c.Encrypt(test.plaintext)
		if err != nil {
			t.Error("Client RSA ClientCipher Encrypt err", err)
		}
		decrypt, err := s.Decrypt(encrypt)
		if err != nil {
			t.Error("Server RSA ClientCipher Decrypt err", err)
		}
		if string(decrypt) != test.plaintext {
			t.Error(`RSA ClientCipher Decrypt fail`)
		}
		// server test
		encrypt, err = s.Encrypt(test.plaintext)
		if err != nil {
			t.Error("Server RSA ServerCipher Encrypt err", err)
		}
		decrypt, err = c.Decrypt(encrypt)
		if err != nil {
			t.Error("Client RSA ServerCipher Decrypt err", err)
		}
		if string(decrypt) != test.plaintext {
			t.Error(`RSA ServerCipher Decrypt fail`)
		}
	}
}

func BenchmarkRsaEncryptAndDecrypt(b *testing.B) {
	plaintext := "这是测试RSA加密内容256.#$5.*x,time:1653634619"
	c, err := NewRsaCipher(ServerRsaPublicKey, ServerRsaPrivateKey)
	if err != nil {
		b.Error("RSA NewRsaCipher err", err)
	}
	for i := 0; i < b.N; i++ {
		ciphertext, err := c.Encrypt(plaintext)
		if err != nil {
			b.Error("RSA Encrypt err", err)
		}
		decrypt, err := c.Decrypt(ciphertext)
		if err != nil {
			b.Error("RSA Decrypt err", err)
		}
		if string(decrypt) != plaintext {
			b.Error(`RSA Decrypt fail`)
		}
	}
}

```
`pkg/security/sha512.go`:

```go
package security

import (
	"crypto/rand"
	"crypto/sha512"
	"encoding/base64"
)

// saltSize
// Define salt size
const saltSize = 16

type Encrypt struct {
	Password string
	Salt     string
}

func EncryptPassword(password string) *Encrypt {
	saltByte := generateRandomSalt(saltSize)
	return &Encrypt{Password: hashPassword(password, saltByte), Salt: base64.URLEncoding.EncodeToString(saltByte)}
}

// generateRandomSalt
// Generate 16 bytes randomly and securely using the
// Cryptographically secure pseudorandom number generator (CSPRNG)
// in the crypto.rand package
func generateRandomSalt(saltSize int) []byte {
	var salt = make([]byte, saltSize)

	_, err := rand.Read(salt[:])

	if err != nil {
		panic(err)
	}

	return salt
}

// hashPassword
// Combine password and salt then hash them using the SHA-512
// hashing algorithm and then return the hashed password
// as a base64 encoded string
func hashPassword(password string, salt []byte) string {
	// Convert password string to byte slice
	var passwordBytes = []byte(password)

	// Create sha-512 hasher
	var sha512Hasher = sha512.New()

	// Append salt to password
	passwordBytes = append(passwordBytes, salt...)

	// Write password bytes to the hasher
	sha512Hasher.Write(passwordBytes)

	// Get the SHA-512 hashed password
	var hashedPasswordBytes = sha512Hasher.Sum(nil)

	// Convert the hashed password to a base64 encoded string
	var base64EncodedPasswordHash = base64.URLEncoding.EncodeToString(hashedPasswordBytes)

	return base64EncodedPasswordHash
}

// ComparePassword
// Check if two passwords compare
func ComparePassword(hashedPassword, currPassword string, saltStr string) bool {
	salt, err := base64.URLEncoding.DecodeString(saltStr)
	if err != nil {
		return false
	}
	var currPasswordHash = hashPassword(currPassword, salt)

	return hashedPassword == currPasswordHash
}

```
`pkg/security/strategy_hmac.go`:

```go
package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

type HMACStrategy struct{}

func (s HMACStrategy) Generate(signingString, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(signingString))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func (s HMACStrategy) Verify(signingString, secret, givenSig string) bool {
	expected := s.Generate(signingString, secret)
	return hmac.Equal([]byte(expected), []byte(givenSig))
}

```
`pkg/security/type.go`:

```go
package security

import "net/http"

type Crypto interface {
	String() string
	Encrypt(plaintext string) (string, error)
	Decrypt(cipherText string) ([]byte, error)
}

type Verify interface {
	VerifyRequest(r *http.Request) error
}

// SignatureStrategy 抽象签名算法策略接口（支持 HMAC、RSA 等）
type SignatureStrategy interface {
	Generate(signingString, secret string) string
	Verify(signingString, secret, givenSig string) bool
}

```
`pkg/security/util.go`:

```go
package security

import (
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

func BuildSigningString(method, path string, query url.Values, body []byte, timestamp int64) string {
	sortedQuery := buildSortedQueryString(query)
	return strings.Join([]string{
		strings.ToUpper(method),
		path,
		sortedQuery,
		string(body),
		FormatTimestamp(timestamp),
	}, "\n")
}

func FormatTimestamp(ts int64) string {
	return strconv.FormatInt(ts, 10)
}

func ParseTimestamp(ts string) (int64, error) {
	return strconv.ParseInt(ts, 10, 64)
}

func IsTimestampValid(ts int64) bool {
	now := time.Now().Unix()
	return ts >= now-300 && ts <= now+300
}

func buildSortedQueryString(params url.Values) string {
	var keys []string
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		for _, v := range params[k] {
			if i > 0 || b.Len() > 0 {
				b.WriteByte('&')
			}
			b.WriteString(url.QueryEscape(k))
			b.WriteByte('=')
			b.WriteString(url.QueryEscape(v))
		}
	}
	return b.String()
}

```
`pkg/tus/api.go`:

```go
package tus

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"io"
	"net/http"
	"strconv"
)

// PostFile creates a new file upload using the datastore after validating the
// length and parsing the metadata.
func (u *Uploader) PostFile(r *ghttp.Request) {
	ctx := r.GetCtx()

	// Check for the presence of application/offset+octet-stream.
	// If another content
	// type is defined, it will be ignored and treated as none was set because
	// some HTTP clients may enforce a default value for this header.
	containsChunk := r.Header.Get("Content-Type") == "application/offset+octet-stream"

	// Only use the proper Upload-Concat header if the data store
	// even supports the concatenation extension.
	var concatHeader string
	if u.composer.UsesConcater {
		concatHeader = r.Header.Get("Upload-Concat")
	}

	// Parse Upload-Concat header
	isPartial, isFinal, partialUploadIDs, err := parseConcat(concatHeader)
	if err != nil {
		u.sendError(r, err)
		return
	}

	// If the upload is a final upload created by concatenation multiple partial
	// uploads, the size is sum of all sizes of these files (no need for
	// Upload-Length header)
	var size int64
	var sizeIsDeferred bool
	var partialUploads []Upload
	if isFinal {
		// A final upload must not contain a chunk within the creation request
		if containsChunk {
			u.sendError(r, ErrModifyFinal)
			return
		}

		partialUploads, size, err = u.sizeOfUploads(ctx, partialUploadIDs)
		if err != nil {
			u.sendError(r, err)
			return
		}
	} else {
		uploadLengthHeader := r.Header.Get("Upload-Length")
		uploadDeferLengthHeader := r.Header.Get("Upload-Defer-Length")
		size, sizeIsDeferred, err = u.validateNewUploadLengthHeaders(uploadLengthHeader, uploadDeferLengthHeader)
		if err != nil {
			u.sendError(r, err)
			return
		}
	}

	// Test whether the size is still allowed
	if u.config.MaxSize > 0 && size > u.config.MaxSize {
		u.sendError(r, ErrMaxSizeExceeded)
		return
	}

	// Parse metadata
	meta := ParseMetadataHeader(r.Header.Get("Upload-Metadata"))

	info := FileInfo{
		Size:           size,
		SizeIsDeferred: sizeIsDeferred,
		MetaData:       meta,
		IsPartial:      isPartial,
		IsFinal:        isFinal,
		PartialUploads: partialUploadIDs,
	}

	if u.config.PreUploadCreateCallback != nil {
		if err := u.config.PreUploadCreateCallback(newHookEvent(info, r)); err != nil {
			u.sendError(r, err)
			return
		}
	}

	upload, err := u.composer.Core.NewUpload(ctx, info)
	if err != nil {
		u.sendError(r, err)
		return
	}

	info, err = upload.GetInfo(ctx)
	if err != nil {
		u.sendError(r, err)
		return
	}

	id := info.ID

	// Add the Location header directly after creating the new resource to even
	// include it in cases of failure when an error is returned
	url := u.absFileURL(r, id)
	r.Response.Header().Set("Location", url)

	u.Metrics.incUploadsCreated()
	u.log(ctx, "UploadCreated", "id", id, "size", i64toa(size), "url", url)

	if u.config.NotifyCreatedUploads {
		u.CreatedUploads <- newHookEvent(info, r)
	}

	if isFinal {
		concatableUpload := u.composer.Concater.AsConcatableUpload(upload)
		if err := concatableUpload.ConcatUploads(ctx, partialUploads); err != nil {
			u.sendError(r, err)
			return
		}
		info.Offset = size

		if u.config.NotifyCompleteUploads {
			u.CompleteUploads <- newHookEvent(info, r)
		}
	}

	if containsChunk {
		if u.composer.UsesLocker {
			lock, err := u.lockUpload(id)
			if err != nil {
				u.sendError(r, err)
				return
			}

			defer lock.Unlock()
		}

		if err := u.writeChunk(ctx, upload, info, r); err != nil {
			u.sendError(r, err)
			return
		}
	} else if !sizeIsDeferred && size == 0 {
		// Directly finish the upload if the upload is empty (i.e. has a size of 0).
		// This statement is in an else-if block to avoid causing duplicate calls
		// to finishUploadIfComplete if an upload is empty and contains a chunk.
		if err := u.finishUploadIfComplete(ctx, upload, info, r); err != nil {
			u.sendError(r, err)
			return
		}
	}

	u.sendResp(r, http.StatusCreated)
}

// HeadFile returns the length and offset for the HEAD request
func (u *Uploader) HeadFile(r *ghttp.Request) {
	ctx := r.GetCtx()

	id, err := extractIDFromPath(r.URL.Path)
	if err != nil {
		u.sendError(r, err)
		return
	}

	if u.composer.UsesLocker {
		lock, err := u.lockUpload(id)
		if err != nil {
			u.sendError(r, err)
			return
		}

		defer lock.Unlock()
	}

	upload, err := u.composer.Core.GetUpload(ctx, id)
	if err != nil {
		u.sendError(r, err)
		return
	}

	info, err := upload.GetInfo(ctx)
	if err != nil {
		u.sendError(r, err)
		return
	}

	// Add Upload-Concat header if possible
	if info.IsPartial {
		r.Response.Header().Set("Upload-Concat", "partial")
	}

	if info.IsFinal {
		v := "final;"
		for _, uploadID := range info.PartialUploads {
			v += u.absFileURL(r, uploadID) + " "
		}
		// Remove trailing space
		v = v[:len(v)-1]

		r.Response.Header().Set("Upload-Concat", v)
	}

	if len(info.MetaData) != 0 {
		r.Response.Header().Set("Upload-Metadata", SerializeMetadataHeader(info.MetaData))
	}

	if info.SizeIsDeferred {
		r.Response.Header().Set("Upload-Defer-Length", UploadLengthDeferred)
	} else {
		r.Response.Header().Set("Upload-Length", strconv.FormatInt(info.Size, 10))
		r.Response.Header().Set("Content-Length", strconv.FormatInt(info.Size, 10))
	}

	r.Response.Header().Set("Cache-Control", "no-store")
	r.Response.Header().Set("Upload-Offset", strconv.FormatInt(info.Offset, 10))
	u.sendResp(r, http.StatusOK)
}

// PatchFile adds a chunk to an upload. This operation is only allowed
// if enough space in the upload is left.
func (u *Uploader) PatchFile(r *ghttp.Request) {
	ctx := r.GetCtx()

	// Check for presence of application/offset+octet-stream
	if r.Header.Get("Content-Type") != "application/offset+octet-stream" {
		u.sendError(r, ErrInvalidContentType)
		return
	}

	// Check for presence of a valid Upload-Offset Header
	offset, err := strconv.ParseInt(r.Header.Get("Upload-Offset"), 10, 64)
	if err != nil || offset < 0 {
		u.sendError(r, ErrInvalidOffset)
		return
	}

	id, err := extractIDFromPath(r.URL.Path)
	if err != nil {
		u.sendError(r, err)
		return
	}

	if u.composer.UsesLocker {
		lock, err := u.lockUpload(id)
		if err != nil {
			u.sendError(r, err)
			return
		}

		defer lock.Unlock()
	}

	upload, err := u.composer.Core.GetUpload(ctx, id)
	if err != nil {
		u.sendError(r, err)
		return
	}

	info, err := upload.GetInfo(ctx)
	if err != nil {
		u.sendError(r, err)
		return
	}

	// Modifying a final upload is not allowed
	if info.IsFinal {
		u.sendError(r, ErrModifyFinal)
		return
	}

	if offset != info.Offset {
		u.sendError(r, ErrMismatchOffset)
		return
	}

	// Do not proxy the call to the data store if the upload is already completed
	if !info.SizeIsDeferred && info.Offset == info.Size {
		r.Response.Header().Set("Upload-Offset", strconv.FormatInt(offset, 10))
		u.sendResp(r, http.StatusNoContent)
		return
	}

	if r.Header.Get("Upload-Length") != "" {
		if !u.composer.UsesLengthDeferrer {
			u.sendError(r, ErrNotImplemented)
			return
		}
		if !info.SizeIsDeferred {
			u.sendError(r, ErrInvalidUploadLength)
			return
		}
		uploadLength, err := strconv.ParseInt(r.Header.Get("Upload-Length"), 10, 64)
		if err != nil || uploadLength < 0 || uploadLength < info.Offset || (u.config.MaxSize > 0 && uploadLength > u.config.MaxSize) {
			u.sendError(r, ErrInvalidUploadLength)
			return
		}

		lengthDeclarableUpload := u.composer.LengthDeferrer.AsLengthDeclarableUpload(upload)
		if err := lengthDeclarableUpload.DeclareLength(ctx, uploadLength); err != nil {
			u.sendError(r, err)
			return
		}

		info.Size = uploadLength
		info.SizeIsDeferred = false

	}

	if err := u.writeChunk(ctx, upload, info, r); err != nil {
		u.sendError(r, err)
		return
	}

	u.sendResp(r, http.StatusNoContent)
}

// GetFile handles requests to download a file using a GET request. This is not
// part of the specification.
func (u *Uploader) GetFile(r *ghttp.Request) {
	ctx := r.GetCtx()

	id, err := extractIDFromPath(r.URL.Path)
	if err != nil {
		u.sendError(r, err)
		return
	}

	if u.composer.UsesLocker {
		lock, err := u.lockUpload(id)
		if err != nil {
			u.sendError(r, err)
			return
		}

		defer lock.Unlock()
	}

	upload, err := u.composer.Core.GetUpload(ctx, id)
	if err != nil {
		u.sendError(r, err)
		return
	}

	info, err := upload.GetInfo(ctx)
	if err != nil {
		u.sendError(r, err)
		return
	}

	// Set headers before sending responses
	r.Response.Header().Set("Content-Length", strconv.FormatInt(info.Offset, 10))

	contentType, contentDisposition := filterContentType(info)
	r.Response.Header().Set("Content-Type", contentType)
	r.Response.Header().Set("Content-Disposition", contentDisposition)

	// If no data has been uploaded yet, respond with an empty "204 No Content" status.
	if info.Offset == 0 {
		u.sendResp(r, http.StatusNoContent)
		return
	}

	src, err := upload.GetReader(ctx)
	if err != nil {
		u.sendError(r, err)
		return
	}

	u.sendResp(r, http.StatusOK)
	_, _ = io.Copy(r.Response.ResponseWriter, src)

	// Try to close the reader if the io.Closer interface is implemented
	if closer, ok := src.(io.Closer); ok {
		_ = closer.Close()
	}
}

// DelFile terminates an upload permanently.
func (u *Uploader) DelFile(r *ghttp.Request) {
	ctx := r.GetCtx()

	// Abort the request handling if the required interface is not implemented
	if !u.composer.UsesTerminater {
		u.sendError(r, ErrNotImplemented)
		return
	}

	id, err := extractIDFromPath(r.URL.Path)
	if err != nil {
		u.sendError(r, err)
		return
	}

	if u.composer.UsesLocker {
		lock, err := u.lockUpload(id)
		if err != nil {
			u.sendError(r, err)
			return
		}

		defer lock.Unlock()
	}

	upload, err := u.composer.Core.GetUpload(ctx, id)
	if err != nil {
		u.sendError(r, err)
		return
	}

	var info FileInfo
	if u.config.NotifyTerminatedUploads {
		info, err = upload.GetInfo(ctx)
		if err != nil {
			u.sendError(r, err)
			return
		}
	}

	err = u.terminateUpload(ctx, upload, info, r)
	if err != nil {
		u.sendError(r, err)
		return
	}

	u.sendResp(r, http.StatusNoContent)
}

```
`pkg/tus/body_reader.go`:

```go
package tus

import (
	"io"
	"sync/atomic"
)

// bodyReader is an io.Reader, which is intended to wrap the request
// body reader. If an error occurr during reading the request body, it
// will not return this error to the reading entity, but instead store
// the error and close the io.Reader, so that the error can be checked
// afterward. This is helpful, so that the stores do not have to handle
// the error but this can instead be done in the handler.
// In addition, the bodyReader keeps track of how many bytes were read.
type bodyReader struct {
	reader       io.Reader
	err          error
	bytesCounter int64
}

func newBodyReader(r io.Reader) *bodyReader {
	return &bodyReader{
		reader: r,
	}
}

func (r *bodyReader) Read(b []byte) (int, error) {
	if r.err != nil {
		return 0, io.EOF
	}

	n, err := r.reader.Read(b)
	atomic.AddInt64(&r.bytesCounter, int64(n))
	r.err = err

	if err == io.EOF {
		return n, io.EOF
	} else {
		return n, nil
	}
}

func (r bodyReader) hasError() error {
	if r.err == io.EOF {
		return nil
	}

	return r.err
}

func (r *bodyReader) bytesRead() int64 {
	return atomic.LoadInt64(&r.bytesCounter)
}

```
`pkg/tus/common.go`:

```go
package tus

import (
	"encoding/base64"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"regexp"
	"strconv"
	"strings"
)

const UploadLengthDeferred = "1"

var (
	reExtractFileID  = regexp.MustCompile(`([^/]+)\/?$`)
	reForwardedHost  = regexp.MustCompile(`host=([^;]+)`)
	reForwardedProto = regexp.MustCompile(`proto=(https?)`)
	reMimeType       = regexp.MustCompile(`^[a-z]+\/[a-z0-9\-\+\.]+$`)
)

// mimeInlineBrowserWhitelist is a map containing MIME types which should be
// allowed to be rendered by browser inline, instead of being forced to be
// downloaded. For example, HTML or SVG files are not allowed, since they may
// contain malicious JavaScript. In a similiar fashion PDF is not on this list
// as their parsers commonly contain vulnerabilities which can be exploited.
// The values of this map does not convey any meaning and are therefore just
// empty structs.
var mimeInlineBrowserWhitelist = map[string]struct{}{
	"text/plain": {},

	"image/png":  {},
	"image/jpeg": {},
	"image/gif":  {},
	"image/bmp":  {},
	"image/webp": {},

	"audio/wave":      {},
	"audio/wav":       {},
	"audio/x-wav":     {},
	"audio/x-pn-wav":  {},
	"audio/webm":      {},
	"video/webm":      {},
	"audio/ogg":       {},
	"video/ogg":       {},
	"application/ogg": {},
}

// ParseMetadataHeader parses the Upload-Metadata header as defined in the
// File Creation extension.
// e.g. Upload-Metadata: name bHVucmpzLnBuZw==,type aW1hZ2UvcG5n
func ParseMetadataHeader(header string) map[string]string {
	meta := make(map[string]string)

	for _, element := range strings.Split(header, ",") {
		element := strings.TrimSpace(element)

		parts := strings.Split(element, " ")

		if len(parts) > 2 {
			continue
		}

		key := parts[0]
		if key == "" {
			continue
		}

		value := ""
		if len(parts) == 2 {
			// Ignore current element if the value is no valid base64
			dec, err := base64.StdEncoding.DecodeString(parts[1])
			if err != nil {
				continue
			}

			value = string(dec)
		}

		meta[key] = value
	}

	return meta
}

// SerializeMetadataHeader serializes a map of strings into the Upload-Metadata
// header format used in the response for HEAD requests.
// e.g. Upload-Metadata: name bHVucmpzLnBuZw==,type aW1hZ2UvcG5n
func SerializeMetadataHeader(meta map[string]string) string {
	header := ""
	for key, value := range meta {
		valueBase64 := base64.StdEncoding.EncodeToString([]byte(value))
		header += key + " " + valueBase64 + ","
	}

	// Remove trailing comma
	if len(header) > 0 {
		header = header[:len(header)-1]
	}

	return header
}

// Parse the Upload-Concat header, e.g.
// Upload-Concat: partial
// Upload-Concat: final;http://tus.io/files/a /files/b/
func parseConcat(header string) (isPartial bool, isFinal bool, partialUploads []string, err error) {
	if len(header) == 0 {
		return
	}

	if header == "partial" {
		isPartial = true
		return
	}

	l := len("final;")
	if strings.HasPrefix(header, "final;") && len(header) > l {
		isFinal = true

		list := strings.Split(header[l:], " ")
		for _, value := range list {
			value := strings.TrimSpace(value)
			if value == "" {
				continue
			}

			id, extractErr := extractIDFromPath(value)
			if extractErr != nil {
				err = extractErr
				return
			}

			partialUploads = append(partialUploads, id)
		}
	}

	// If no valid partial upload ids are extracted this is not a final upload.
	if len(partialUploads) == 0 {
		isFinal = false
		err = ErrInvalidConcat
	}

	return
}

// extractIDFromPath pulls the last segment from the url provided
func extractIDFromPath(url string) (string, error) {
	result := reExtractFileID.FindStringSubmatch(url)
	if len(result) != 2 {
		return "", ErrNotFound
	}
	return result[1], nil
}

func i64toa(num int64) string {
	return strconv.FormatInt(num, 10)
}

// getRequestId returns the value of the X-Request-ID header, if available,
// and also takes care of truncating the input.
func getRequestId(r *ghttp.Request) string {
	reqId := r.Header.Get("X-Request-ID")
	if reqId == "" {
		return gctx.CtxId(r.GetCtx())
	}

	// Limit the length of the request ID to 36 characters, which is enough
	// to fit a UUID.
	if len(reqId) > 36 {
		reqId = reqId[:36]
	}

	return reqId
}

// getHostAndProtocol extracts the host and used protocol (either HTTP or HTTPS)
// from the given request. If `allowForwarded` is set, the X-Forwarded-Host,
// X-Forwarded-Proto and Forwarded headers will also be checked to
// support proxies.
func getHostAndProtocol(r *ghttp.Request, allowForwarded bool) (host, proto string) {
	if r.TLS != nil {
		proto = "https"
	} else {
		proto = "http"
	}

	host = r.Host

	if !allowForwarded {
		return
	}

	if h := r.Header.Get("X-Forwarded-Host"); h != "" {
		host = h
	}

	if h := r.Header.Get("X-Forwarded-Proto"); h == "http" || h == "https" {
		proto = h
	}

	if h := r.Header.Get("Forwarded"); h != "" {
		if r := reForwardedHost.FindStringSubmatch(h); len(r) == 2 {
			host = r[1]
		}

		if r := reForwardedProto.FindStringSubmatch(h); len(r) == 2 {
			proto = r[1]
		}
	}

	return
}

// filterContentType returns the values for the Content-Type and
// Content-Disposition headers for a given upload. These values should be used
// in responses for GET requests to ensure that only non-malicious file types
// are shown directly in the browser. It will extract the file name and type
// from the "fileame" and "filetype".
// See https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Content-Disposition
func filterContentType(info FileInfo) (contentType string, contentDisposition string) {
	filetype := info.MetaData["filetype"]

	if reMimeType.MatchString(filetype) {
		// If the filetype from metadata is well formed, we forward use this
		// for the Content-Type header. However, only whitelisted mime types
		// will be allowed to be shown inline in the browser
		contentType = filetype
		if _, isWhitelisted := mimeInlineBrowserWhitelist[filetype]; isWhitelisted {
			contentDisposition = "inline"
		} else {
			contentDisposition = "attachment"
		}
	} else {
		// If the filetype from the metadata is not well formed, we use a
		// default type and force the browser to download the content.
		contentType = "application/octet-stream"
		contentDisposition = "attachment"
	}

	// Add a filename to Content-Disposition if one is available in the metadata
	if filename, ok := info.MetaData["filename"]; ok {
		contentDisposition += ";filename=" + strconv.Quote(filename)
	}

	return contentType, contentDisposition
}

```
`pkg/tus/composer.go`:

```go
package tus

// StoreComposer represents a composable data store. It consists of the core
// data store and optional extensions. Please consult the package's overview
// for a more detailed introduction in how to use this structure.
type StoreComposer struct {
	Core DataStore

	UsesTerminater     bool
	Terminater         TerminaterDataStore
	UsesLocker         bool
	Locker             Locker
	UsesConcater       bool
	Concater           ConcaterDataStore
	UsesLengthDeferrer bool
	LengthDeferrer     LengthDeferrerDataStore
}

// NewStoreComposer creates a new and empty store composer.
func NewStoreComposer() *StoreComposer {
	return &StoreComposer{}
}

// Capabilities returns a string representing the provided extensions in a
// human-readable format meant for debugging.
func (store *StoreComposer) Capabilities() string {
	str := "Core: "

	if store.Core != nil {
		str += "✓"
	} else {
		str += "✗"
	}

	str += ` Terminater: `
	if store.UsesTerminater {
		str += "✓"
	} else {
		str += "✗"
	}
	str += ` Locker: `
	if store.UsesLocker {
		str += "✓"
	} else {
		str += "✗"
	}
	str += ` Concater: `
	if store.UsesConcater {
		str += "✓"
	} else {
		str += "✗"
	}
	str += ` LengthDeferrer: `
	if store.UsesLengthDeferrer {
		str += "✓"
	} else {
		str += "✗"
	}

	return str
}

// UseCore will set the used core data store. If the argument is nil, the
// property will be unset.
func (store *StoreComposer) UseCore(core DataStore) {
	store.Core = core
}

func (store *StoreComposer) UseTerminater(ext TerminaterDataStore) {
	store.UsesTerminater = ext != nil
	store.Terminater = ext
}

func (store *StoreComposer) UseLocker(ext Locker) {
	store.UsesLocker = ext != nil
	store.Locker = ext
}

func (store *StoreComposer) UseConcater(ext ConcaterDataStore) {
	store.UsesConcater = ext != nil
	store.Concater = ext
}

func (store *StoreComposer) UseLengthDeferrer(ext LengthDeferrerDataStore) {
	store.UsesLengthDeferrer = ext != nil
	store.LengthDeferrer = ext
}

```
`pkg/tus/config.go`:

```go
package tus

import (
	"errors"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/mkrss/plus-core/core/v2/logger"
	"net/url"
	"os"
)

// Config provides a way to configure the Handler depending on your needs.
type Config struct {
	// StoreComposer points to the store composer from which the core data store
	// and optional dependencies should be taken. May only be nil if DataStore is
	// set.
	// TODO: Remove pointer?
	StoreComposer *StoreComposer `yaml:"-" json:"-"`
	// MaxSize defines how many bytes may be stored in one single upload. If its
	// value is 0 or smaller, no limit will be enforced.
	MaxSize int64 `yaml:"maxSize" json:"max_size"`
	// BasePath defines the URL path used for handling uploads, e.g. "/files/".
	// If no trailing slash is presented, it will be added. You may specify an
	// absolute URL containing a scheme, e.g. "http://tus.io"
	BasePath string `yaml:"basePath" json:"base_path"`
	IsAbs    bool   `yaml:"isAbs" json:"is_abs"`
	// DisableDownload indicates whether the server will refuse downloads of the
	// uploaded file, by not mounting the GET handler.
	DisableDownload bool `yaml:"disableDownload" json:"disable_download"`
	// DisableTermination indicates whether the server will refuse termination
	// requests of the uploaded file, by not mounting the DELETE handler.
	DisableTermination bool `yaml:"disableTermination" json:"disable_termination"`
	// NotifyCompleteUploads indicates whether sending notifications about
	// completed uploads using the CompleteUploads channel should be enabled.
	NotifyCompleteUploads bool `yaml:"notifyCompleteUploads" json:"notify_complete_uploads"`
	// NotifyTerminatedUploads indicates whether sending notifications about
	// terminated uploads using the TerminatedUploads channel should be enabled.
	NotifyTerminatedUploads bool `yaml:"notifyTerminatedUploads" json:"notify_terminated_uploads"`
	// NotifyUploadProgress indicates whether sending notifications about
	// the upload progress using the UploadProgress channel should be enabled.
	NotifyUploadProgress bool `yaml:"notifyUploadProgress" json:"notify_upload_progress"`
	// NotifyCreatedUploads indicates whether sending notifications about
	// the upload having been created using the CreatedUploads channel should be enabled.
	NotifyCreatedUploads bool `yaml:"notifyCreatedUploads" json:"notify_created_uploads"`
	// Logger is the logger to use internally, mostly for printing requests.
	Logger logger.ILogger `yaml:"-" json:"-"`
	// Respect the X-Forwarded-Host, X-Forwarded-Proto and Forwarded headers
	// potentially set by proxies when generating an absolute URL in the
	// response to POST requests.
	RespectForwardedHeaders bool `yaml:"respectForwardedHeaders" json:"respect_forwarded_headers"`
	// PreUploadCreateCallback will be invoked before a new upload is created, if the
	// property is supplied. If the callback returns nil, the upload will be created.
	// Otherwise, the HTTP request will be aborted. This can be used to implement
	// validation of upload metadata, etc.
	PreUploadCreateCallback func(hook HookEvent) error `yaml:"-" json:"-"`
	// PreFinishResponseCallback will be invoked after an upload is completed but before
	// a response is returned to the client. Error responses from the callback will be passed
	// back to the client. This can be used to implement post-processing validation.
	PreFinishResponseCallback func(hook HookEvent) error `yaml:"-" json:"-"`

	Path string `yaml:"path" json:"path"`
	// log
	LogPath   string `yaml:"logPath" json:"log_path"`
	LogFile   string `yaml:"logFile" json:"log_file"`
	LogLevel  string `yaml:"logLevel" json:"log_level"`
	LogStdout bool   `yaml:"logStdout" json:"log_stdout"`
}

func (config *Config) validate() error {
	if config.Logger == nil {
		log := glog.NewWithWriter(os.Stdout)
		log.SetFlags(glog.F_TIME_STD | glog.F_FILE_LONG)
		config.Logger = log
	}

	base := config.BasePath
	uri, err := url.Parse(base)
	if err != nil {
		return err
	}

	// Ensure a base path ends with slash to remove logic from absFileURL
	if base != "" && string(base[len(base)-1]) != "/" {
		base += "/"
	}

	// Ensure a base path begins with slash if not absolute (starts with scheme)
	if !uri.IsAbs() && len(base) > 0 && string(base[0]) != "/" {
		base = "/" + base
	}
	config.BasePath = base
	config.IsAbs = uri.IsAbs()

	if config.StoreComposer == nil {
		return errors.New("tus: StoreComposer must no be nil")
	}

	if config.StoreComposer.Core == nil {
		return errors.New("tus: StoreComposer in Config needs to contain a non-nil core")
	}

	return nil
}

```
`pkg/tus/datastore.go`:

```go
package tus

import (
	"context"
	"io"
)

type MetaData map[string]string

type FileInfo struct {
	ID string
	// Total file size in bytes specified in the NewUpload call
	Size int64
	// Indicates whether the total file size is deferred until later
	SizeIsDeferred bool
	// Offset in bytes (zero-based)
	Offset   int64
	MetaData MetaData
	// Indicates that this is a partial upload which will later be used to form
	// a final upload by concatenation. Partial uploads should not be processed
	// when they are finished since they are only incomplete chunks of files.
	IsPartial bool
	// Indicates that this is a final upload
	IsFinal bool
	// If the upload is a final one (see IsFinal) this will be a non-empty
	// ordered slice containing the ids of the uploads of which the final upload
	// will consist after concatenation.
	PartialUploads []string
	// Storage contains information about where the data storage saves the upload,
	// for example a file path. The available values vary depending on what data
	// store is used. This map may also be nil.
	Storage map[string]string

	// stopUpload is the cancel function for the upload's context.Context. When
	// invoked it will interrupt the writes to DataStore#WriteChunk.
	stopUpload context.CancelFunc
}

// StopUpload interrupts an running upload from the server-side. This means that
// the current request body is closed, so that the data store does not get any
// more data. Furthermore, a response is sent to notify the client of the
// interrupting and the upload is terminated (if supported by the data store),
// so the upload cannot be resumed anymore.
func (f FileInfo) StopUpload() {
	if f.stopUpload != nil {
		f.stopUpload()
	}
}

type Upload interface {
	// WriteChunk Write the chunk read from src into the file specified by the id at the
	// given offset. The handler will take care of validating the offset and
	// limiting the size of the src to not overflow the file's size. It may
	// return an os.ErrNotExist which will be interpreted as a 404 Not Found.
	// It will also lock resources while they are written to ensure only one
	// write happens per time.
	// The function call must return the number of bytes written.
	WriteChunk(ctx context.Context, offset int64, src io.Reader) (int64, error)
	// GetInfo Read the fileinformation used to validate the offset and respond to HEAD
	// requests. It may return an os.ErrNotExist which will be interpreted as a
	// 404 Not Found.
	GetInfo(ctx context.Context) (FileInfo, error)
	// GetReader returns a reader which allows iterating of the content of an
	// upload specified by its ID. It should attempt to provide a reader even if
	// the upload has not been finished yet but it's not required.
	// If the returned reader also implements the io.Closer interface, the
	// Close() method will be invoked once everything has been read.
	// If the given upload could not be found, the error tus.ErrNotFound should
	// be returned.
	GetReader(ctx context.Context) (io.Reader, error)
	// FinishUpload FinisherDataStore is the interface which can be implemented by DataStores
	// which need to do additional operations once an entire upload has been
	// completed. These tasks may include but are not limited to freeing unused
	// resources or notifying other services. For example, S3Store uses this
	// interface for removing a temporary object.
	// FinishUpload executes additional operations for the finished upload which
	// is specified by its ID.
	FinishUpload(ctx context.Context) error
}

type DataStore interface {
	// NewUpload Create a new upload using the size as the file's length. The method must
	// return an unique id which is used to identify the upload. If no backend
	// (e.g. Riak) specifes the id you may want to use the uid package to
	// generate one. The properties Size and MetaData will be filled.
	NewUpload(ctx context.Context, info FileInfo) (upload Upload, err error)

	GetUpload(ctx context.Context, id string) (upload Upload, err error)
}

type TerminatableUpload interface {
	// Terminate an upload so any further requests to the resource, both reading
	// and writing, must return os.ErrNotExist or similar.
	Terminate(ctx context.Context) error
}

// TerminaterDataStore is the interface which must be implemented by DataStores
// if they want to receive DELETE requests using the Handler. If this interface
// is not implemented, no request handler for this method is attached.
type TerminaterDataStore interface {
	AsTerminatableUpload(upload Upload) TerminatableUpload
}

// ConcaterDataStore is the interface required to be implemented if the
// Concatenation extension should be enabled. Only in this case, the handler
// will parse and respect the Upload-Concat header.
type ConcaterDataStore interface {
	AsConcatableUpload(upload Upload) ConcatableUpload
}

type ConcatableUpload interface {
	// ConcatUploads concatenates the content from the provided partial uploads
	// and writes the result in the destination upload.
	// The caller (usually the handler) must and will ensure that this
	// destination upload has been created before with enough space to hold all
	// partial uploads. The order, in which the partial uploads are supplied,
	// must be respected during concatenation.
	ConcatUploads(ctx context.Context, partialUploads []Upload) error
}

// LengthDeferrerDataStore is the interface that must be implemented if the
// creation-defer-length extension should be enabled. The extension enables a
// client to upload files when their total size is not yet known. Instead, the
// client must send the total size as soon as it becomes known.
type LengthDeferrerDataStore interface {
	AsLengthDeclarableUpload(upload Upload) LengthDeclarableUpload
}

type LengthDeclarableUpload interface {
	DeclareLength(ctx context.Context, length int64) error
}

// Locker is the interface required for custom lock persisting mechanisms.
// Common ways to store this information is in memory, on disk or using an
// external service, such as Redis.
// When multiple processes are attempting to access an upload, whether it be
// by reading or writing, a synchronization mechanism is required to prevent
// data corruption, especially to ensure correct offset values and the proper
// order of chunks inside a single upload.
type Locker interface {
	// NewLock creates a new unlocked lock object for the given upload ID.
	NewLock(id string) (Lock, error)
}

// Lock is the interface for a lock as returned from a Locker.
type Lock interface {
	// Lock attempts to obtain an exclusive lock for the upload specified
	// by its id.
	// If this operation fails because the resource is already locked, the
	// tus.ErrFileLocked must be returned. If no error is returned, the attempt
	// is considered to be successful and the upload to be locked until UnlockUpload
	// is invoked for the same upload.
	Lock() error
	// Unlock releases an existing lock for the given upload.
	Unlock() error
}

```
`pkg/tus/errors.go`:

```go
package tus

import (
	"errors"
	"net/http"
)

var (
	ErrUnsupportedVersion               = NewHTTPError(errors.New("unsupported version"), http.StatusPreconditionFailed)
	ErrMaxSizeExceeded                  = NewHTTPError(errors.New("maximum size exceeded"), http.StatusRequestEntityTooLarge)
	ErrInvalidContentType               = NewHTTPError(errors.New("missing or invalid Content-Type header"), http.StatusBadRequest)
	ErrInvalidUploadLength              = NewHTTPError(errors.New("missing or invalid Upload-Length header"), http.StatusBadRequest)
	ErrInvalidOffset                    = NewHTTPError(errors.New("missing or invalid Upload-Offset header"), http.StatusBadRequest)
	ErrNotFound                         = NewHTTPError(errors.New("upload not found"), http.StatusNotFound)
	ErrFileLocked                       = NewHTTPError(errors.New("file currently locked"), 423) // Locked (WebDAV) (RFC 4918)
	ErrMismatchOffset                   = NewHTTPError(errors.New("mismatched offset"), http.StatusConflict)
	ErrSizeExceeded                     = NewHTTPError(errors.New("resource's size exceeded"), http.StatusRequestEntityTooLarge)
	ErrNotImplemented                   = NewHTTPError(errors.New("feature not implemented"), http.StatusNotImplemented)
	ErrUploadNotFinished                = NewHTTPError(errors.New("one of the partial uploads is not finished"), http.StatusBadRequest)
	ErrInvalidConcat                    = NewHTTPError(errors.New("invalid Upload-Concat header"), http.StatusBadRequest)
	ErrModifyFinal                      = NewHTTPError(errors.New("modifying a final upload is not allowed"), http.StatusForbidden)
	ErrUploadLengthAndUploadDeferLength = NewHTTPError(errors.New("provided both Upload-Length and Upload-Defer-Length"), http.StatusBadRequest)
	ErrInvalidUploadDeferLength         = NewHTTPError(errors.New("invalid Upload-Defer-Length header"), http.StatusBadRequest)
	ErrUploadStoppedByServer            = NewHTTPError(errors.New("upload has been stopped by server"), http.StatusBadRequest)

	errReadTimeout     = errors.New("read tcp: i/o timeout")
	errConnectionReset = errors.New("read tcp: connection reset by peer")
)

// HTTPError represents an error with an additional status code attached
// which may be used when this error is sent in an HTTP response.
// See the net/http package for standardized status codes.
type HTTPError interface {
	error
	StatusCode() int
	Body() []byte
}

type httpError struct {
	error
	statusCode int
}

func (err httpError) StatusCode() int {
	return err.statusCode
}

func (err httpError) Body() []byte {
	return []byte(err.Error())
}

// NewHTTPError adds the given status code to the provided error and returns
// the new error instance. The status code may be used in corresponding HTTP
// responses. See the net/http package for standardized status codes.
func NewHTTPError(err error, statusCode int) HTTPError {
	return httpError{err, statusCode}
}

```
`pkg/tus/filelocker/filelocker.go`:

```go
// Package filelocker provide an upload locker based on the local file system.
//
// It provides an exclusive upload locking mechanism using lock files
// which are stored on disk. Each of them stores the PID of the process which
// acquired the lock. This allows locks to be automatically freed when a process
// is unable to release it on its own because the process is not alive anymore.
// For more information, consult the documentation for handler.LockerDataStore
// interface, which is implemented by FileLocker.
package filelocker

import (
	"github.com/mkrss/plus-core/pkg/v2/tus"
	"gopkg.in/Acconut/lockfile.v1"
	"os"
	"path/filepath"
)

var defaultFilePerm = os.FileMode(0664)

// FileLocker See the tus.DataStore interface for documentation about the different
// methods.
type FileLocker struct {
	// Relative or absolute path to store files in. FileStore does not check
	// whether the path exists, use os.MkdirAll in this case on your own.
	Path string
}

// New creates a new file based storage backend. The directory specified will
// be used as the only storage entry. This method does not check
// whether the path exists, use os.MkdirAll to ensure.
// In addition, a locking mechanism is provided.
func New(path string) FileLocker {
	return FileLocker{path}
}

// UseIn adds this locker to the passed composer.
func (locker FileLocker) UseIn(composer *tus.StoreComposer) {
	composer.UseLocker(locker)
}

func (locker FileLocker) NewLock(id string) (tus.Lock, error) {
	path, err := filepath.Abs(filepath.Join(locker.Path, id+".lock"))
	if err != nil {
		return nil, err
	}

	// We use Lockfile directly instead of lockfile.New to bypass the unnecessary
	// check whether the provided path is absolute since we just resolved it
	// on our own.
	return &fileUploadLock{
		file: lockfile.Lockfile(path),
	}, nil
}

type fileUploadLock struct {
	file lockfile.Lockfile
}

func (lock fileUploadLock) Lock() error {
	err := lock.file.TryLock()
	if err == lockfile.ErrBusy {
		return tus.ErrFileLocked
	}

	return err
}

func (lock fileUploadLock) Unlock() error {
	err := lock.file.Unlock()

	// A "no such file or directory" will be returned if no lockfile was found.
	// Since this means that the file has never been locked, we drop the error
	// and continue as if nothing happened.
	if os.IsNotExist(err) {
		err = nil
	}

	return err
}

```
`pkg/tus/filelocker/filelocker_test.go`:

```go
package filelocker

import (
	"github.com/mkrss/plus-core/pkg/v2/tus"
	"github.com/stretchr/testify/assert"
	"os"
	"testing"
)

var _ tus.Locker = &FileLocker{}

func TestFileLocker(t *testing.T) {
	a := assert.New(t)

	dir, err := os.MkdirTemp("", "tus-file-locker")
	a.NoError(err)

	locker := FileLocker{dir}

	lock1, err := locker.NewLock("one")
	a.NoError(err)

	a.NoError(lock1.Lock())
	a.Equal(tus.ErrFileLocked, lock1.Lock())

	lock2, err := locker.NewLock("one")
	a.NoError(err)
	a.Equal(tus.ErrFileLocked, lock2.Lock())

	a.NoError(lock1.Unlock())
}

```
`pkg/tus/filestore/filestore.go`:

```go
// Package filestore provide a storage backend based on the local file system.
//
// FileStore is a storage backend used as a tus.DataStore in tus.NewTus.
// It stores the uploads in a directory specified in two different files: The
// `[id].info` files are used to store the fileinfo in JSON format. The
// `[id]` files without an extension contain the raw binary data uploaded.
// No cleanup is performed, so you may want to run a cronjob to ensure your disk
// is not filled up with old and finished uploads.
package filestore

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/mkrss/plus-core/pkg/v2/tus"
	"github.com/mkrss/plus-core/pkg/v2/tus/uid"
	"io"
	"os"
	"path/filepath"
)

var defaultFilePerm = os.FileMode(0664)

// FileStore See the tus.DataStore interface for documentation about the different
// methods.
type FileStore struct {
	// Relative or absolute path to store files in. FileStore does not check
	// whether the path exists, use os.MkdirAll in this case on your own.
	Path string
}

// New creates a new file based storage backend. The directory specified will
// be used as the only storage entry. This method does not check
// whether the path exists, use os.MkdirAll to ensure.
// In addition, a locking mechanism is provided.
func New(path string) FileStore {
	return FileStore{path}
}

// UseIn sets this store as the core data store in the past composer and adds
// all possible extension to it.
func (store FileStore) UseIn(composer *tus.StoreComposer) {
	composer.UseCore(store)
	composer.UseTerminater(store)
	composer.UseConcater(store)
	composer.UseLengthDeferrer(store)
}

func (store FileStore) NewUpload(ctx context.Context, info tus.FileInfo) (tus.Upload, error) {
	id := uid.Uid()
	binPath := store.binPath(id)
	info.ID = id
	info.Storage = map[string]string{
		"Type": "filestore",
		"Path": binPath,
	}

	// Create binary file with no content
	file, err := os.OpenFile(binPath, os.O_CREATE|os.O_WRONLY, defaultFilePerm)
	if err != nil {
		if os.IsNotExist(err) {
			err = fmt.Errorf("upload directory does not exist: %s", store.Path)
		}
		return nil, err
	}
	err = file.Close()
	if err != nil {
		return nil, err
	}

	upload := &fileUpload{
		info:     info,
		infoPath: store.infoPath(id),
		binPath:  store.binPath(id),
	}

	// writeInfo creates the file by itself if necessary
	err = upload.writeInfo()
	if err != nil {
		return nil, err
	}

	return upload, nil
}

func (store FileStore) GetUpload(ctx context.Context, id string) (tus.Upload, error) {
	info := tus.FileInfo{}
	data, err := os.ReadFile(store.infoPath(id))
	if err != nil {
		if os.IsNotExist(err) {
			// Interpret os.ErrNotExist as 404 Not Found
			err = tus.ErrNotFound
		}
		return nil, err
	}
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, err
	}

	binPath := store.binPath(id)
	infoPath := store.infoPath(id)
	stat, err := os.Stat(binPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Interpret os.ErrNotExist as 404 Not Found
			err = tus.ErrNotFound
		}
		return nil, err
	}

	info.Offset = stat.Size()

	return &fileUpload{
		info:     info,
		binPath:  binPath,
		infoPath: infoPath,
	}, nil
}

func (store FileStore) AsTerminatableUpload(upload tus.Upload) tus.TerminatableUpload {
	return upload.(*fileUpload)
}

func (store FileStore) AsLengthDeclarableUpload(upload tus.Upload) tus.LengthDeclarableUpload {
	return upload.(*fileUpload)
}

func (store FileStore) AsConcatableUpload(upload tus.Upload) tus.ConcatableUpload {
	return upload.(*fileUpload)
}

// binPath returns the path to the file storing the binary data.
func (store FileStore) binPath(id string) string {
	return filepath.Join(store.Path, id)
}

// infoPath returns the path to the .info file storing the file's info.
func (store FileStore) infoPath(id string) string {
	return filepath.Join(store.Path, id+".info")
}

type fileUpload struct {
	// info stores the current information about the upload
	info tus.FileInfo
	// infoPath is the path to the .info file
	infoPath string
	// binPath is the path to the binary file (which has no extension)
	binPath string
}

func (upload *fileUpload) GetInfo(ctx context.Context) (tus.FileInfo, error) {
	return upload.info, nil
}

func (upload *fileUpload) WriteChunk(ctx context.Context, offset int64, src io.Reader) (int64, error) {
	file, err := os.OpenFile(upload.binPath, os.O_WRONLY|os.O_APPEND, defaultFilePerm)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	n, err := io.Copy(file, src)

	upload.info.Offset += n
	return n, err
}

func (upload *fileUpload) GetReader(ctx context.Context) (io.Reader, error) {
	return os.Open(upload.binPath)
}

func (upload *fileUpload) Terminate(ctx context.Context) error {
	if err := os.Remove(upload.infoPath); err != nil {
		return err
	}
	if err := os.Remove(upload.binPath); err != nil {
		return err
	}
	return nil
}

func (upload *fileUpload) ConcatUploads(ctx context.Context, uploads []tus.Upload) (err error) {
	file, err := os.OpenFile(upload.binPath, os.O_WRONLY|os.O_APPEND, defaultFilePerm)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, partialUpload := range uploads {
		fileUpload := partialUpload.(*fileUpload)

		src, err := os.Open(fileUpload.binPath)
		if err != nil {
			return err
		}

		if _, err := io.Copy(file, src); err != nil {
			return err
		}
	}

	return
}

func (upload *fileUpload) DeclareLength(ctx context.Context, length int64) error {
	upload.info.Size = length
	upload.info.SizeIsDeferred = false
	return upload.writeInfo()
}

// writeInfo updates the entire information. Everything will be overwritten.
func (upload *fileUpload) writeInfo() error {
	data, err := json.Marshal(upload.info)
	if err != nil {
		return err
	}
	return os.WriteFile(upload.infoPath, data, defaultFilePerm)
}

func (upload *fileUpload) FinishUpload(ctx context.Context) error {
	return nil
}

```
`pkg/tus/filestore/filestore_test.go`:

```go
package filestore

import (
	"context"
	"github.com/mkrss/plus-core/pkg/v2/tus"
	"github.com/stretchr/testify/assert"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Test interface implementation of Filestore
var _ tus.DataStore = FileStore{}
var _ tus.TerminaterDataStore = FileStore{}
var _ tus.ConcaterDataStore = FileStore{}
var _ tus.LengthDeferrerDataStore = FileStore{}

func TestFilestore(t *testing.T) {
	a := assert.New(t)

	tmp, err := os.MkdirTemp("", "tus-filestore-")
	a.NoError(err)

	store := FileStore{tmp}
	ctx := context.Background()

	// Create new upload
	upload, err := store.NewUpload(ctx, tus.FileInfo{
		Size: 42,
		MetaData: map[string]string{
			"hello": "world",
		},
	})
	a.NoError(err)
	a.NotEqual(nil, upload)

	// Check info without writing
	info, err := upload.GetInfo(ctx)
	a.NoError(err)
	a.EqualValues(42, info.Size)
	a.EqualValues(0, info.Offset)
	a.Equal(tus.MetaData{"hello": "world"}, info.MetaData)
	a.Equal(2, len(info.Storage))
	a.Equal("filestore", info.Storage["Type"])
	a.Equal(filepath.Join(tmp, info.ID), info.Storage["Path"])

	// Write data to upload
	bytesWritten, err := upload.WriteChunk(ctx, 0, strings.NewReader("hello world"))
	a.NoError(err)
	a.EqualValues(len("hello world"), bytesWritten)

	// Check new offset
	info, err = upload.GetInfo(ctx)
	a.NoError(err)
	a.EqualValues(42, info.Size)
	a.EqualValues(11, info.Offset)

	// Read content
	reader, err := upload.GetReader(ctx)
	a.NoError(err)

	content, err := io.ReadAll(reader)
	a.NoError(err)
	a.Equal("hello world", string(content))
	reader.(io.Closer).Close()

	// Terminate upload
	a.NoError(store.AsTerminatableUpload(upload).Terminate(ctx))

	// Test if upload is deleted
	upload, err = store.GetUpload(ctx, info.ID)
	a.Equal(nil, upload)
	a.Equal(tus.ErrNotFound, err)
}

func TestMissingPath(t *testing.T) {
	a := assert.New(t)

	store := FileStore{"./path-that-does-not-exist"}
	ctx := context.Background()

	upload, err := store.NewUpload(ctx, tus.FileInfo{})
	a.Error(err)
	a.Equal("upload directory does not exist: ./path-that-does-not-exist", err.Error())
	a.Equal(nil, upload)
}

func TestNotFound(t *testing.T) {
	a := assert.New(t)

	store := FileStore{"./path"}
	ctx := context.Background()

	upload, err := store.GetUpload(ctx, "upload-that-does-not-exist")
	a.Error(err)
	a.Equal(tus.ErrNotFound, err)
	a.Equal(nil, upload)
}

func TestConcatUploads(t *testing.T) {
	a := assert.New(t)

	tmp, err := os.MkdirTemp("", "tus-filestore-concat-")
	a.NoError(err)

	store := FileStore{tmp}
	ctx := context.Background()

	// Create new upload to hold concatenated upload
	finUpload, err := store.NewUpload(ctx, tus.FileInfo{Size: 9})
	a.NoError(err)
	a.NotEqual(nil, finUpload)

	finInfo, err := finUpload.GetInfo(ctx)
	a.NoError(err)
	finId := finInfo.ID

	// Create three uploads for concatenating
	partialUploads := make([]tus.Upload, 3)
	contents := []string{
		"abc",
		"def",
		"ghi",
	}
	for i := 0; i < 3; i++ {
		upload, err := store.NewUpload(ctx, tus.FileInfo{Size: 3})
		a.NoError(err)

		n, err := upload.WriteChunk(ctx, 0, strings.NewReader(contents[i]))
		a.NoError(err)
		a.EqualValues(3, n)

		partialUploads[i] = upload
	}

	err = store.AsConcatableUpload(finUpload).ConcatUploads(ctx, partialUploads)
	a.NoError(err)

	// Check offset
	finUpload, err = store.GetUpload(ctx, finId)
	a.NoError(err)

	info, err := finUpload.GetInfo(ctx)
	a.NoError(err)
	a.EqualValues(9, info.Size)
	a.EqualValues(9, info.Offset)

	// Read content
	reader, err := finUpload.GetReader(ctx)
	a.NoError(err)

	content, err := io.ReadAll(reader)
	a.NoError(err)
	a.Equal("abcdefghi", string(content))
	reader.(io.Closer).Close()
}

func TestDeclareLength(t *testing.T) {
	a := assert.New(t)

	tmp, err := os.MkdirTemp("", "tus-filestore-declare-length-")
	a.NoError(err)

	store := FileStore{tmp}
	ctx := context.Background()

	upload, err := store.NewUpload(ctx, tus.FileInfo{
		Size:           0,
		SizeIsDeferred: true,
	})
	a.NoError(err)
	a.NotEqual(nil, upload)

	info, err := upload.GetInfo(ctx)
	a.NoError(err)
	a.EqualValues(0, info.Size)
	a.Equal(true, info.SizeIsDeferred)

	err = store.AsLengthDeclarableUpload(upload).DeclareLength(ctx, 100)
	a.NoError(err)

	updatedInfo, err := upload.GetInfo(ctx)
	a.NoError(err)
	a.EqualValues(100, updatedInfo.Size)
	a.Equal(false, updatedInfo.SizeIsDeferred)
}

```
`pkg/tus/hooks.go`:

```go
package tus

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

// HookEvent represents an event from tus which can be handled by the application.
type HookEvent struct {
	// Upload contains information about the upload that caused this hook
	// to be fired.
	Upload FileInfo
	// HTTPRequest contains details about the HTTP request that reached
	// tus.
	HTTPRequest HTTPRequest
}

func newHookEvent(info FileInfo, r *ghttp.Request) HookEvent {
	return HookEvent{
		Upload: info,
		HTTPRequest: HTTPRequest{
			Method:     r.Method,
			URI:        r.RequestURI,
			RemoteAddr: r.RemoteAddr,
			Header:     r.Header,
		},
	}
}

```
`pkg/tus/http.go`:

```go
package tus

import "net/http"

// HTTPRequest contains basic details of an incoming HTTP request.
type HTTPRequest struct {
	// Method is the HTTP method, e.g. POST or PATCH
	Method string
	// URI is the full HTTP request URI, e.g. /files/fooo
	URI string
	// RemoteAddr contains the network address that sent the request
	RemoteAddr string
	// Header contains all HTTP headers as present in the HTTP request.
	Header http.Header
}

```
`pkg/tus/log.go`:

```go
package tus

import (
	"context"
	"github.com/mkrss/plus-core/core/v2/logger"
)

func (u *Uploader) log(ctx context.Context, eventName string, details ...string) {
	LogEvent(ctx, u.logger, eventName, details...)
}

func LogEvent(ctx context.Context, log logger.ILogger, eventName string, details ...string) {
	result := make([]byte, 0, 100)

	result = append(result, `event="`...)
	result = append(result, eventName...)
	result = append(result, `" `...)

	for i := 0; i < len(details); i += 2 {
		result = append(result, details[i]...)
		result = append(result, `="`...)
		result = append(result, details[i+1]...)
		result = append(result, `" `...)
	}

	result = append(result, "\n"...)
	log.Infof(ctx, string(result))
}

```
`pkg/tus/memorylocker/memorylocker.go`:

```go
// Package memorylocker provides an in-memory locking mechanism.
//
// When multiple processes are attempting to access an upload, whether it be
// by reading or writing, a synchronization mechanism is required to prevent
// data corruption, especially to ensure correct offset values and the proper
// order of chunks inside a single upload.
//
// MemoryLocker persists locks using memory and therefore allowing a simple and
// cheap mechanism. Locks will only exist as long as this object is kept in
// reference and will be erased if the program exits.
package memorylocker

import (
	"github.com/mkrss/plus-core/pkg/v2/tus"
	"sync"
)

// MemoryLocker persists locks using memory and therefore allowing a simple and
// cheap mechanism. Locks will only exist as long as this object is kept in
// reference and will be erased if the program exits.
type MemoryLocker struct {
	locks map[string]struct{}
	mutex sync.Mutex
}

// New creates a new in-memory locker.
func New() *MemoryLocker {
	return &MemoryLocker{
		locks: make(map[string]struct{}),
	}
}

// UseIn adds this locker to the passed composer.
func (locker *MemoryLocker) UseIn(composer *tus.StoreComposer) {
	composer.UseLocker(locker)
}

func (locker *MemoryLocker) NewLock(id string) (tus.Lock, error) {
	return memoryLock{locker, id}, nil
}

type memoryLock struct {
	locker *MemoryLocker
	id     string
}

// Lock tries to obtain the exclusive lock.
func (lock memoryLock) Lock() error {
	lock.locker.mutex.Lock()
	defer lock.locker.mutex.Unlock()

	// Ensure file is not locked
	if _, ok := lock.locker.locks[lock.id]; ok {
		return tus.ErrFileLocked
	}

	lock.locker.locks[lock.id] = struct{}{}

	return nil
}

// Unlock releases a lock. If no such lock exists, no error will be returned.
func (lock memoryLock) Unlock() error {
	lock.locker.mutex.Lock()

	// Deleting a non-existing key does not end in unexpected errors or panic
	// since this operation results in a no-op
	delete(lock.locker.locks, lock.id)

	lock.locker.mutex.Unlock()
	return nil
}

```
`pkg/tus/memorylocker/memorylocker_test.go`:

```go
package memorylocker

import (
	"github.com/mkrss/plus-core/pkg/v2/tus"
	"github.com/stretchr/testify/assert"
	"testing"
)

var _ tus.Locker = &MemoryLocker{}

func TestMemoryLocker(t *testing.T) {
	a := assert.New(t)

	locker := New()

	lock1, err := locker.NewLock("one")
	a.NoError(err)

	a.NoError(lock1.Lock())
	a.Equal(tus.ErrFileLocked, lock1.Lock())

	lock2, err := locker.NewLock("one")
	a.NoError(err)
	a.Equal(tus.ErrFileLocked, lock2.Lock())

	a.NoError(lock1.Unlock())
	a.NoError(lock1.Unlock())
}

```
`pkg/tus/metrics.go`:

```go
package tus

import (
	"errors"
	"sync"
	"sync/atomic"
)

// Metrics provides numbers about the usage of the tus handler. Since these may
// be accessed from multiple goroutines, it is necessary to read and modify them
// atomically using the functions exposed in the sync/atomic package, such as
// atomic.LoadUint64. In addition, the maps must not be modified to prevent data
// races.
type Metrics struct {
	// RequestTotal counts the number of incoming requests per method
	RequestsTotal map[string]*uint64
	// ErrorsTotal counts the number of returned errors by their message
	ErrorsTotal       *ErrorsTotalMap
	BytesReceived     *uint64
	UploadsFinished   *uint64
	UploadsCreated    *uint64
	UploadsTerminated *uint64
}

// incRequestsTotal increases the counter for this request method atomically by
// one. The method must be one of GET, HEAD, POST, PATCH, DELETE.
func (m Metrics) incRequestsTotal(method string) {
	if ptr, ok := m.RequestsTotal[method]; ok {
		atomic.AddUint64(ptr, 1)
	}
}

// incErrorsTotal increases the counter for this error atomically by one.
func (m Metrics) incErrorsTotal(err HTTPError) {
	ptr := m.ErrorsTotal.retrievePointerFor(err)
	atomic.AddUint64(ptr, 1)
}

// incBytesReceived increases the number of received bytes atomically be the
// specified number.
func (m Metrics) incBytesReceived(delta uint64) {
	atomic.AddUint64(m.BytesReceived, delta)
}

// incUploadsFinished increases the counter for finished uploads atomically by one.
func (m Metrics) incUploadsFinished() {
	atomic.AddUint64(m.UploadsFinished, 1)
}

// incUploadsCreated increases the counter for completed uploads atomically by one.
func (m Metrics) incUploadsCreated() {
	atomic.AddUint64(m.UploadsCreated, 1)
}

// incUploadsTerminated increases the counter for completed uploads atomically by one.
func (m Metrics) incUploadsTerminated() {
	atomic.AddUint64(m.UploadsTerminated, 1)
}

func newMetrics() Metrics {
	return Metrics{
		RequestsTotal: map[string]*uint64{
			"GET":     new(uint64),
			"HEAD":    new(uint64),
			"POST":    new(uint64),
			"PATCH":   new(uint64),
			"DELETE":  new(uint64),
			"OPTIONS": new(uint64),
		},
		ErrorsTotal:       newErrorsTotalMap(),
		BytesReceived:     new(uint64),
		UploadsFinished:   new(uint64),
		UploadsCreated:    new(uint64),
		UploadsTerminated: new(uint64),
	}
}

// ErrorsTotalMap stores the counters for the different HTTP errors.
type ErrorsTotalMap struct {
	lock    sync.RWMutex
	counter map[simpleHTTPError]*uint64
}

type simpleHTTPError struct {
	Message    string
	StatusCode int
}

func simplifyHTTPError(err HTTPError) simpleHTTPError {
	return simpleHTTPError{
		Message:    err.Error(),
		StatusCode: err.StatusCode(),
	}
}

func newErrorsTotalMap() *ErrorsTotalMap {
	m := make(map[simpleHTTPError]*uint64, 20)
	return &ErrorsTotalMap{
		counter: m,
	}
}

// retrievePointerFor returns (after creating it if necessary) the pointer to
// the counter for the error.
func (e *ErrorsTotalMap) retrievePointerFor(err HTTPError) *uint64 {
	serr := simplifyHTTPError(err)
	e.lock.RLock()
	ptr, ok := e.counter[serr]
	e.lock.RUnlock()
	if ok {
		return ptr
	}

	// For pointer creation, a write-lock is required
	e.lock.Lock()
	// We ensure that the pointer wasn't created in the meantime
	if ptr, ok = e.counter[serr]; !ok {
		ptr = new(uint64)
		e.counter[serr] = ptr
	}
	e.lock.Unlock()

	return ptr
}

// Load retrieves the map of the counter pointers atomically
func (e *ErrorsTotalMap) Load() map[HTTPError]*uint64 {
	m := make(map[HTTPError]*uint64, len(e.counter))
	e.lock.RLock()
	for err, ptr := range e.counter {
		httpErr := NewHTTPError(errors.New(err.Message), err.StatusCode)
		m[httpErr] = ptr
	}
	e.lock.RUnlock()

	return m
}

```
`pkg/tus/middleware.go`:

```go
package tus

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"net/http"
	"strconv"
)

// Middleware checks various aspects of the request and ensures that it
// conforms with the spec.
// Also handles method overriding for clients which
// cannot make PATCH AND DELETE requests.
// If you are using the tus handlers
// directly, you will need to wrap at least the POST and PATCH endpoints in
// this middleware.
func (u *Uploader) Middleware(r *ghttp.Request) {
	ctx := r.GetCtx()
	// Allow overriding the HTTP method. The reason for this is
	// that some libraries/environments are to not support PATCH and
	// DELETE requests, e.g., Flash in a browser and parts of Java
	if newMethod := r.Header.Get("X-HTTP-Method-Override"); newMethod != "" {
		r.Method = newMethod
	}

	u.log(ctx, "RequestIncoming", "method", r.Method, "path", r.URL.Path, "requestId", getRequestId(r))

	u.Metrics.incRequestsTotal(r.Method)

	header := r.Response.Header()

	if origin := r.Header.Get("Origin"); origin != "" {
		header.Set("Access-Control-Allow-Origin", origin)

		if r.Method == "OPTIONS" {
			allowedMethods := "POST, HEAD, PATCH, OPTIONS"
			if !u.config.DisableDownload {
				allowedMethods += ", GET"
			}

			if !u.config.DisableTermination {
				allowedMethods += ", DELETE"
			}

			// Preflight request
			header.Add("Access-Control-Allow-Methods", allowedMethods)
			header.Add("Access-Control-Allow-Headers", "Authorization, Origin, X-Requested-With, X-Request-ID, X-HTTP-Method-Override, Content-Type, Upload-Length, Upload-Offset, Tus-Resumable, Upload-Metadata, Upload-Defer-Length, Upload-Concat")
			header.Set("Access-Control-Max-Age", "86400")

		} else {
			// Actual request
			header.Add("Access-Control-Expose-Headers", "Upload-Offset, Location, Upload-Length, Tus-Version, Tus-Resumable, Tus-Max-Size, Tus-Extension, Upload-Metadata, Upload-Defer-Length, Upload-Concat")
		}
	}

	// Set current version used by the server
	header.Set("Tus-Resumable", "1.0.0")

	// Add nosniff to all responses https://golang.org/src/net/http/server.go#L1429
	header.Set("X-Content-Type-Options", "nosniff")

	// Set appropriated headers in case of OPTIONS method allowing protocol
	// discovery and end with an 204 No Content
	if r.Method == "OPTIONS" {
		if u.config.MaxSize > 0 {
			header.Set("Tus-Max-Size", strconv.FormatInt(u.config.MaxSize, 10))
		}

		header.Set("Tus-Version", "1.0.0")
		header.Set("Tus-Extension", u.extensions)

		// Although the 204 No Content status code is a better fit in this case,
		// since we do not have a response body included, we cannot use it here
		// as some browsers only accept 200 OK as successful response to a
		// preflight request. If we send them the 204 No Content the response
		// will be ignored or interpreted as a rejection.
		// For example, the Presto engine, which is used in older versions of
		// Opera, Opera Mobile and Opera Mini, handles CORS this way.
		u.sendResp(r, http.StatusOK)
		return
	}

	// Test if the version sent by the client is supported
	// GET and HEAD methods are not checked since a browser may visit this URL and does
	// not include this header. GET requests are not part of the specification.
	if r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("Tus-Resumable") != "1.0.0" {
		u.sendError(r, ErrUnsupportedVersion)
		return
	}

	// Proceed with routing the request
	r.Middleware.Next()
}

```
`pkg/tus/response.go`:

```go
package tus

import (
	"errors"
	"github.com/gogf/gf/v2/net/ghttp"
	"net"
	"net/http"
	"strconv"
	"strings"
)

// Send the error in the response body. The status code will be looked up in
// ErrStatusCodes. If none is found, 500 Internal Errors will be used.
func (u *Uploader) sendError(r *ghttp.Request, err error) {
	// Errors for read timeouts contain too much information which is not
	// necessary for us and makes grouping for the metrics harder. The error
	// message looks like: read tcp 127.0.0.1:1080->127.0.0.1:53673: i/o timeout
	// Therefore, we use a common error message for all of them.
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		err = errReadTimeout
	}

	// Errors for connection resets also contain TCP details, we don't need, e.g:
	// read tcp 127.0.0.1:1080->127.0.0.1:10023: read: connection reset by peer
	// Therefore, we also trim those down.
	if strings.HasSuffix(err.Error(), "read: connection reset by peer") {
		err = errConnectionReset
	}

	// TODO: Decide if we should handle this in here, in body_reader or not at all.
	// If the HTTP PATCH request gets interrupted in the middle (e.g. because
	// the user wants to pause the upload), Go's net/http returns an io.ErrUnexpectedEOF.
	// However, for the u it's not important whether the stream has ended
	// on purpose or accidentally.
	//if err == io.ErrUnexpectedEOF {
	//	err = nil
	//}

	// TODO: Decide if we want to ignore connection reset errors all together.
	// In some cases, the HTTP connection gets reset by the other peer. This is not
	// necessarily the tus client but can also be a proxy in front of tus, e.g. HAProxy 2
	// is known to reset the connection to tus, when the tus client closes the connection.
	// To avoid error out in this case and loosing the uploaded data, we can ignore
	// the error here without causing harm.
	//if strings.Contains(err.Error(), "read: connection reset by peer") {
	//	err = nil
	//}

	var statusErr HTTPError
	ok := errors.As(err, &statusErr)
	if !ok {
		statusErr = NewHTTPError(err, http.StatusInternalServerError)
	}

	reason := append(statusErr.Body(), '\n')
	if r.Method == "HEAD" {
		reason = nil
	}
	r.Response.Header().Set("Content-Type", "text/plain; charset=utf-8")
	r.Response.Header().Set("Content-Length", strconv.Itoa(len(reason)))
	r.Response.WriteStatus(statusErr.StatusCode(), reason)

	u.log(r.GetCtx(), "ResponseOutgoing", "status", strconv.Itoa(statusErr.StatusCode()), "method", r.Method, "path", r.URL.Path, "error", err.Error(), "requestId", getRequestId(r))

	u.Metrics.incErrorsTotal(statusErr)
}

// sendResp writes the header to w with the specified status code.
func (u *Uploader) sendResp(r *ghttp.Request, status int, content ...interface{}) {
	r.Response.WriteStatus(status, content)
	u.log(r.GetCtx(), "ResponseOutgoing", "status", strconv.Itoa(status), "method", r.Method, "path", r.URL.Path, "requestId", getRequestId(r))
}

```
`pkg/tus/tus.go`:

```go
package tus

import (
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/mkrss/plus-core/core/v2/logger"
	"io"
	"math"
	"strconv"
	"time"
)

func NewTus(config Config) (*Uploader, error) {
	if err := config.validate(); err != nil {
		return nil, err
	}
	// Only promote extesions using the Tus-Extension header which are implemented
	extensions := "creation,creation-with-upload"
	if config.StoreComposer.UsesTerminater {
		extensions += ",termination"
	}
	if config.StoreComposer.UsesConcater {
		extensions += ",concatenation"
	}
	if config.StoreComposer.UsesLengthDeferrer {
		extensions += ",creation-defer-length"
	}

	t := &Uploader{
		config:            config,
		composer:          config.StoreComposer,
		basePath:          config.BasePath,
		isBasePathAbs:     config.IsAbs,
		CompleteUploads:   make(chan HookEvent),
		TerminatedUploads: make(chan HookEvent),
		UploadProgress:    make(chan HookEvent),
		CreatedUploads:    make(chan HookEvent),
		logger:            config.Logger,
		extensions:        extensions,
		Metrics:           newMetrics(),
	}
	return t, nil
}

type Uploader struct {
	config        Config
	composer      *StoreComposer
	isBasePathAbs bool
	basePath      string
	logger        logger.ILogger
	extensions    string

	// CompleteUploads is used to send notifications whenever an upload is
	// completed by a user. The HookEvent will contain information about this
	// upload after it is completed. Sending to this channel will only
	// happen if the NotifyCompleteUploads field is set to true in the Config
	// structure. Notifications will also be sent for completions using the
	// Concatenation extension.
	CompleteUploads chan HookEvent
	// TerminatedUploads is used to send notifications whenever an upload is
	// terminated by a user. The HookEvent will contain information about this
	// upload gathered before the termination. Sending to this channel will only
	// happen if the NotifyTerminatedUploads field is set to true in the Config
	// structure.
	TerminatedUploads chan HookEvent
	// UploadProgress is used to send notifications about the progress of the
	// currently running uploads. For each open PATCH request, every second
	// a HookEvent instance will be sent over this channel with the Offset field
	// being set to the number of bytes which have been transfered to the server.
	// Please be aware that this number may be higher than the number of bytes
	// which have been stored by the data store! Sending to this channel will only
	// happen if the NotifyUploadProgress field is set to true in the Config
	// structure.
	UploadProgress chan HookEvent
	// CreatedUploads is used to send notifications about the uploads having been
	// created. It triggers post creation and therefore has all the HookEvent incl.
	// the ID available already. It facilitates the post-create hook. Sending to
	// this channel will only happen if the NotifyCreatedUploads field is set to
	// true in the Config structure.
	CreatedUploads chan HookEvent
	// Metrics provides numbers of the usage for this handler.
	Metrics Metrics
}

// writeChunk reads the body from the requests r and appends it to the upload
// with the corresponding id. Afterward, it will set the necessary response
// headers but will not send the response.
func (u *Uploader) writeChunk(ctx context.Context, upload Upload, info FileInfo, r *ghttp.Request) error {
	// Get Content-Length if possible
	length := r.ContentLength
	offset := info.Offset
	id := info.ID

	// Test if this upload fits into the file's size
	if !info.SizeIsDeferred && offset+length > info.Size {
		return ErrSizeExceeded
	}

	maxSize := info.Size - offset
	// If the upload's length is deferred and the PATCH request does not contain the Content-Length
	// header (which is allowed if 'Transfer-Encoding: chunked' is used), we still need to set limits for
	// the body size.
	if info.SizeIsDeferred {
		if u.config.MaxSize > 0 {
			// Ensure that the upload does not exceed the maximum upload size
			maxSize = u.config.MaxSize - offset
		} else {
			// If no upload limit is given, we allow arbitrary sizes
			maxSize = math.MaxInt64
		}
	}
	if length > 0 {
		maxSize = length
	}

	u.log(ctx, "ChunkWriteStart", "id", id, "maxSize", i64toa(maxSize), "offset", i64toa(offset))

	var bytesWritten int64
	var err error
	// Prevent a nil pointer dereference when accessing the body which may not be
	// available in the case of a malicious request.
	if r.Body != nil && maxSize > 0 {
		// Limit the data read from the request's body to the allowed maximum
		reader := newBodyReader(io.LimitReader(r.Body, maxSize))

		// We use a context object to allow the hook system to cancel an upload
		uploadCtx, stopUpload := context.WithCancel(context.Background())
		info.stopUpload = stopUpload
		// terminateUpload specifies whether the upload should be deleted after
		// the writing has finished
		terminateUpload := false
		// Cancel the context when the function exits to ensure that the goroutine
		// is properly cleaned up
		defer stopUpload()

		go func() {
			// Interrupt the Read() call from the request body
			<-uploadCtx.Done()
			terminateUpload = true
			_ = r.Body.Close()
		}()

		if u.config.NotifyUploadProgress {
			stopProgressEvents := u.sendProgressMessages(newHookEvent(info, r), reader)
			defer close(stopProgressEvents)
		}

		bytesWritten, err = upload.WriteChunk(ctx, offset, reader)
		if terminateUpload && u.composer.UsesTerminater {
			if terminateErr := u.terminateUpload(ctx, upload, info, r); terminateErr != nil {
				// We only log this error and not show it to the user since this
				// termination error is not relevant to the uploading client
				u.log(ctx, "UploadStopTerminateError", "id", id, "error", terminateErr.Error())
			}
		}

		// If we encountered an error while reading the body from the HTTP request, log it, but only include
		// it in the response if the store did not also return an error.
		if bodyErr := reader.hasError(); bodyErr != nil {
			u.log(ctx, "BodyReadError", "id", id, "error", bodyErr.Error())
			if err == nil {
				err = bodyErr
			}
		}

		// If the upload was stopped by the server, send an error response indicating this.
		// TODO: Include a custom reason for the end user why the upload was stopped.
		if terminateUpload {
			err = ErrUploadStoppedByServer
		}
	}

	u.log(ctx, "ChunkWriteComplete", "id", id, "bytesWritten", i64toa(bytesWritten))

	if err != nil {
		return err
	}

	// Send new offset to a client
	newOffset := offset + bytesWritten
	r.Response.Header().Set("Upload-Offset", strconv.FormatInt(newOffset, 10))
	u.Metrics.incBytesReceived(uint64(bytesWritten))
	info.Offset = newOffset

	return u.finishUploadIfComplete(ctx, upload, info, r)
}

// finishUploadIfComplete checks whether an upload is completed (i.e., upload offset
// matches upload size) and if so, it will call the data store's FinishUpload
// function and send the necessary message on the CompleteUpload channel.
func (u *Uploader) finishUploadIfComplete(ctx context.Context, upload Upload, info FileInfo, r *ghttp.Request) error {
	// If the upload is completed, ...
	if !info.SizeIsDeferred && info.Offset == info.Size {
		// ... allow the data storage to finish and cleanup the upload
		if err := upload.FinishUpload(ctx); err != nil {
			return err
		}

		// ... allow the hook callback to run before sending the response
		if u.config.PreFinishResponseCallback != nil {
			if err := u.config.PreFinishResponseCallback(newHookEvent(info, r)); err != nil {
				return err
			}
		}

		u.Metrics.incUploadsFinished()

		// ... send the info out to the channel
		if u.config.NotifyCompleteUploads {
			u.CompleteUploads <- newHookEvent(info, r)
		}
	}

	return nil
}

// sendProgressMessage will send a notification over the UploadProgress channel
// every second, indicating how much data has been transferred to the server.
// It will stop sending these instances once the returned channel has been
// closed.
func (u *Uploader) sendProgressMessages(hook HookEvent, reader *bodyReader) chan<- struct{} {
	previousOffset := int64(0)
	originalOffset := hook.Upload.Offset
	stop := make(chan struct{}, 1)

	go func() {
		for {
			select {
			case <-stop:
				hook.Upload.Offset = originalOffset + reader.bytesRead()
				if hook.Upload.Offset != previousOffset {
					u.UploadProgress <- hook
					previousOffset = hook.Upload.Offset
				}
				return
			case <-time.After(1 * time.Second):
				hook.Upload.Offset = originalOffset + reader.bytesRead()
				if hook.Upload.Offset != previousOffset {
					u.UploadProgress <- hook
					previousOffset = hook.Upload.Offset
				}
			}
		}
	}()

	return stop
}

// terminateUpload passes a given upload to the DataStore's Terminater,
// send the corresponding upload info on the TerminatedUploads channnel,
// and updates the statistics.
// Note the the info argument is only needed if the terminated uploads
// notifications are enabled.
func (u *Uploader) terminateUpload(ctx context.Context, upload Upload, info FileInfo, r *ghttp.Request) error {
	terminatableUpload := u.composer.Terminater.AsTerminatableUpload(upload)

	err := terminatableUpload.Terminate(ctx)
	if err != nil {
		return err
	}

	if u.config.NotifyTerminatedUploads {
		u.TerminatedUploads <- newHookEvent(info, r)
	}

	u.Metrics.incUploadsTerminated()

	return nil
}

// The get sum of all sizes for a list of upload ids while checking whether
// all of these uploads are already finished.
// This is used to calculate the size
// of a final resource.
func (u *Uploader) sizeOfUploads(ctx context.Context, ids []string) (partialUploads []Upload, size int64, err error) {
	partialUploads = make([]Upload, len(ids))

	for i, id := range ids {
		upload, err := u.composer.Core.GetUpload(ctx, id)
		if err != nil {
			return nil, 0, err
		}

		info, err := upload.GetInfo(ctx)
		if err != nil {
			return nil, 0, err
		}

		if info.SizeIsDeferred || info.Offset != info.Size {
			err = ErrUploadNotFinished
			return nil, 0, err
		}

		size += info.Size
		partialUploads[i] = upload
	}

	return
}

// Verify that the Upload-Length and Upload-Defer-Length headers are acceptable for creating a
// new upload
func (u *Uploader) validateNewUploadLengthHeaders(uploadLengthHeader string, uploadDeferLengthHeader string) (uploadLength int64, uploadLengthDeferred bool, err error) {
	haveBothLengthHeaders := uploadLengthHeader != "" && uploadDeferLengthHeader != ""
	haveInvalidDeferHeader := uploadDeferLengthHeader != "" && uploadDeferLengthHeader != UploadLengthDeferred
	lengthIsDeferred := uploadDeferLengthHeader == UploadLengthDeferred

	if lengthIsDeferred && !u.composer.UsesLengthDeferrer {
		err = ErrNotImplemented
	} else if haveBothLengthHeaders {
		err = ErrUploadLengthAndUploadDeferLength
	} else if haveInvalidDeferHeader {
		err = ErrInvalidUploadDeferLength
	} else if lengthIsDeferred {
		uploadLengthDeferred = true
	} else {
		uploadLength, err = strconv.ParseInt(uploadLengthHeader, 10, 64)
		if err != nil || uploadLength < 0 {
			err = ErrInvalidUploadLength
		}
	}

	return
}

// lockUpload creates a new lock for the given upload ID and attempts to lock it.
// The created lock is returned if it was aquired successfully.
func (u *Uploader) lockUpload(id string) (Lock, error) {
	lock, err := u.composer.Locker.NewLock(id)
	if err != nil {
		return nil, err
	}

	if err := lock.Lock(); err != nil {
		return nil, err
	}

	return lock, nil
}

// Make an absolute URLs to the given upload id. If the base path is absolute
// it will be prepended else the host and protocol from the request is used.
func (u *Uploader) absFileURL(r *ghttp.Request, id string) string {
	if u.isBasePathAbs {
		return u.basePath + id
	}

	// Read origin and protocol from request
	host, proto := getHostAndProtocol(r, u.config.RespectForwardedHeaders)

	url := proto + "://" + host + u.basePath + id

	return url
}

```
`pkg/tus/uid/uid.go`:

```go
package uid

import (
	"crypto/rand"
	"encoding/hex"
	"io"
)

// Uid returns a unique id. These ids consist of 128 bits from a
// cryptographically strong pseudo-random generator and are like uuids, but
// without the dashes and significant bits.
//
// See: http://en.wikipedia.org/wiki/UUID#Random_UUID_probability_of_duplicates
func Uid() string {
	id := make([]byte, 16)
	_, err := io.ReadFull(rand.Reader, id)
	if err != nil {
		// This is probably an appropriate way to handle errors from our source
		// for random bits.
		panic(err)
	}
	return hex.EncodeToString(id)
}

```
`pkg/ws/Room.go`:

```go
package ws

import (
	"sync"
)

// Room 房间
type Room struct {
	rwMutex sync.RWMutex
	roomId  string
	id2Conn map[uint64]*Connection
}

func InitRoom(roomId string) (room *Room) {
	room = &Room{
		roomId:  roomId,
		id2Conn: make(map[uint64]*Connection),
	}
	return
}

func (room *Room) Join(wsConn *Connection) (err error) {
	var (
		existed bool
	)

	room.rwMutex.Lock()
	defer room.rwMutex.Unlock()

	if _, existed = room.id2Conn[wsConn.connId]; existed {
		err = ErrJoinRoomTwice
		return
	}

	room.id2Conn[wsConn.connId] = wsConn
	return
}

func (room *Room) Leave(wsConn *Connection) (err error) {
	var (
		existed bool
	)

	room.rwMutex.Lock()
	defer room.rwMutex.Unlock()

	if _, existed = room.id2Conn[wsConn.connId]; !existed {
		err = ErrNotInRoom
		return
	}

	delete(room.id2Conn, wsConn.connId)
	return
}

func (room *Room) Count() int {
	room.rwMutex.RLock()
	defer room.rwMutex.RUnlock()

	return len(room.id2Conn)
}

func (room *Room) Push(wsMsg *Message) {
	var (
		wsConn *Connection
	)
	room.rwMutex.RLock()
	defer room.rwMutex.RUnlock()

	for _, wsConn = range room.id2Conn {
		err := wsConn.SendMessage(wsMsg)
		if err != nil {
			//return
		}
	}
}

```
`pkg/ws/api.go`:

```go
package ws

import "context"

func (i *Instance) PushAll(msg *MessageReq) error {
	return i.ConnManager.PushAll(msg)
}

func (i *Instance) PushSession(connId uint64, message *MessageReq) error {
	return i.ConnManager.PushByCID(connId, message)
}

func (i *Instance) CloseSession(ctx context.Context, connId uint64) error {
	i.ConnManager.DelConnByCID(ctx, connId)
	return nil
}

func (i *Instance) PushRoom(roomId string, msg *MessageReq) error {
	return i.ConnManager.PushRoom(roomId, msg)
}

func (i *Instance) GetStats() *Statistics {
	return i.Stat.GetStats()
}

```
`pkg/ws/bucket.go`:

```go
package ws

import (
	"context"
	"errors"
	"sync"
)

type Bucket struct {
	rwMutex sync.RWMutex
	index   int                    // 我是第几个桶
	id2Conn map[uint64]*Connection // 连接列表(key=连接唯一ID)
	rooms   map[string]*Room       // 房间列表
}

func InitBucket(bucketIdx int) (bucket *Bucket) {
	bucket = &Bucket{
		index:   bucketIdx,
		id2Conn: make(map[uint64]*Connection),
		rooms:   make(map[string]*Room),
	}
	return bucket
}

func (bucket *Bucket) JoinRoom(roomId string, wsConn *Connection) (err error) {
	var (
		existed bool
		room    *Room
	)
	bucket.rwMutex.Lock()
	defer bucket.rwMutex.Unlock()

	// 找到房间
	if room, existed = bucket.rooms[roomId]; !existed {
		room = InitRoom(roomId)
		bucket.rooms[roomId] = room
		GetStats().RoomCountIncr()
	}
	// 加入房间
	err = room.Join(wsConn)
	return
}

func (bucket *Bucket) LeaveRoom(roomId string, wsConn *Connection) (err error) {
	var (
		existed bool
		room    *Room
	)
	bucket.rwMutex.Lock()
	defer bucket.rwMutex.Unlock()

	// 找到房间
	if room, existed = bucket.rooms[roomId]; !existed {
		err = ErrNotInRoom
		return
	}

	err = room.Leave(wsConn)

	// 房间为空, 则删除
	if room.Count() == 0 {
		delete(bucket.rooms, roomId)
		GetStats().RoomCountDesc()
	}
	return
}

func (bucket *Bucket) AddConn(wsConn *Connection) {
	bucket.rwMutex.Lock()
	defer bucket.rwMutex.Unlock()

	bucket.id2Conn[wsConn.connId] = wsConn
}

func (bucket *Bucket) DelConn(wsConn *Connection) {
	bucket.rwMutex.Lock()
	defer bucket.rwMutex.Unlock()

	delete(bucket.id2Conn, wsConn.connId)
}

func (bucket *Bucket) DelConnByCID(ctx context.Context, connId uint64) {
	var (
		wsConn *Connection
		ok     bool
	)
	bucket.rwMutex.Lock()
	defer bucket.rwMutex.Unlock()
	if wsConn, ok = bucket.id2Conn[connId]; ok {
		wsConn.Close(ctx)
		delete(bucket.id2Conn, wsConn.connId)
	}
}

// PushAll 推送给Bucket内所有用户
func (bucket *Bucket) PushAll(wsMsg *Message) {
	var (
		wsConn *Connection
	)

	// 锁Bucket
	bucket.rwMutex.RLock()
	defer bucket.rwMutex.RUnlock()

	// 全量非阻塞推送
	for _, wsConn = range bucket.id2Conn {
		err := wsConn.SendMessage(wsMsg)
		if err != nil {
			//return
		}
	}
}

// PushByCid 根据CID 给用户推送消息
func (bucket *Bucket) PushByCid(connId uint64, wsMsg *Message) (err error) {
	var (
		wsConn *Connection
		ok     bool
	)
	// 锁Bucket
	bucket.rwMutex.RLock()
	defer bucket.rwMutex.RUnlock()
	if wsConn, ok = bucket.id2Conn[connId]; ok {
		if err := wsConn.SendMessage(wsMsg); err != nil {
			return err
		}
		return nil
	}
	return errors.New("发送失败，connId不正确或websocket连接不存在!")
}

```
`pkg/ws/codes.go`:

```go
package ws

const (
	NormalClosureCode           = 1000
	GoingAwayCode               = 1001
	ProtocolErrorCode           = 1002
	UnsupportedDataCode         = 1003
	ReservedCode                = 1004
	NoStatusRcvCode             = 1005
	AbnormalClosureCode         = 1006
	InvalidFramePayloadDataCode = 1007
	PolicyViolationCode         = 1008
	MessageTooBigCode           = 1009
	MandatoryExtCode            = 1010
	InternalErrorCode           = 1011
	ServiceRestartCode          = 1012
	TryAgainLaterCode           = 1013
	ProxyInvalidResponseCode    = 1014
	TLSHandshakeCode            = 1015
	UnauthorizedCode            = 3000
)

```
`pkg/ws/config.go`:

```go
package ws

type Config struct {
	// websocket HTTP握手读超时 单位毫秒
	ReadTimeout int `json:"readTimeout" yaml:"readTimeout"`
	// websocket HTTP握手写超时 单位毫秒
	WriteTimeout int `json:"writeTimeout" yaml:"writeTimeout"`
	// websocket读队列长度 一般不需要修改
	InChannelSize int `json:"inChannelSize" yaml:"inChannelSize"`
	// WebSocket写队列长度 一般不需要修改
	OutChannelSize int `json:"outChannelSize" yaml:"outChannelSize"`
	// WebSocket心跳检查间隔 单位秒, 超过时间没有收到心跳, 服务端将主动断开链接
	HeartbeatInterval int `json:"heartbeatInterval" yaml:"heartbeatInterval"`
	// 连接分桶的数量 桶越多, 推送的锁粒度越小, 推送并发度越高
	BucketCount int `json:"bucketCount" yaml:"bucketCount"`
	// 每个桶的处理协程数量 影响同一时刻可以有多少个不同消息被分发出去
	BucketWorkerCount int `json:"bucketWorkerCount" yaml:"bucketWorkerCount"`
	// bucket工作队列长度 每个bucket的分发任务放在一个独立队列中
	BucketJobChannelSize int `json:"bucketJobChannelSize" yaml:"bucketJobChannelSize"`
	// bucket发送协程的数量 每个bucket有多个协程并发的推送消息
	BucketJobWorkerCount int `json:"bucketJobWorkerCount" yaml:"bucketJobWorkerCount"`
	// 待分发队列的长度 分发队列缓冲所有待推送的消息, 等待被分发到bucket
	DispatchChannelSize int `json:"dispatchChannelSize" yaml:"dispatchChannelSize"`
	// 分发协程的数量 分发协程用于将待推送消息扇出给各个bucket
	DispatchWorkerCount int `json:"dispatchWorkerCount" yaml:"dispatchWorkerCount"`
	// 合并推送的最大延迟时间 单位毫秒, 在抵达maxPushBatchSize之前超时则发送
	MaxMergerDelay int `json:"maxMergerDelay" yaml:"maxMergerDelay"`
	// 合并最多消息条数 消息推送频次越高, 应该使用更大的合并批次, 得到更高的吞吐收益
	MaxMergerBatchSize int `json:"maxMergerBatchSize" yaml:"maxMergerBatchSize"`
	// 消息合并协程的数量 消息合并与json编码耗费CPU, 注意一个房间的消息只会由同一个协程处理.
	MergerWorkerCount int `json:"mergerWorkerCount" yaml:"mergerWorkerCount"`
	// 消息合并队列的容量 每个房间消息合并线程有一个队列, 推送量超过队列将被丢弃
	MergerChannelSize int `json:"mergerChannelSize" yaml:"mergerChannelSize"`
	// 每个房间连接最多加入数量
	MaxJoinRoom int `json:"maxJoinRoom" yaml:"maxJoinRoom"`
}

```
`pkg/ws/connMgr.go`:

```go
package ws

import (
	"context"
)

var (
	insConnManager = ConnManager{}
)

// PushJob 推送任务
type PushJob struct {
	pushType int    // 推送类型
	roomId   string // 房间ID
	// union {
	Msg   *MessageReq // 未序列化的业务消息
	wsMsg *Message    //  已序列化的业务消息
	// }
}

// ConnManager 连接管理器
type ConnManager struct {
	buckets []*Bucket
	jobChan []chan *PushJob // 每个Bucket对应一个Job Queue

	dispatchChan chan *PushJob // 待分发消息队列
}

func ConnMgr() *ConnManager {
	return &insConnManager
}

func NewConnMgr(config *Config) *ConnManager {
	var (
		bucketIdx         int
		jobWorkerIdx      int
		dispatchWorkerIdx int
	)

	insConnManager = ConnManager{
		buckets:      make([]*Bucket, config.BucketCount),
		jobChan:      make([]chan *PushJob, config.BucketCount),
		dispatchChan: make(chan *PushJob, config.DispatchChannelSize),
	}
	for bucketIdx = range insConnManager.buckets {
		insConnManager.buckets[bucketIdx] = InitBucket(bucketIdx)                            // 初始化Bucket
		insConnManager.jobChan[bucketIdx] = make(chan *PushJob, config.BucketJobChannelSize) // Bucket的Job队列
		// Bucket的Job worker
		for jobWorkerIdx = 0; jobWorkerIdx < config.BucketJobWorkerCount; jobWorkerIdx++ {
			go insConnManager.jobWorkerMain(bucketIdx)
		}
	}
	// 初始化分发协程, 用于将消息扇出给各个Bucket
	for dispatchWorkerIdx = 0; dispatchWorkerIdx < config.DispatchWorkerCount; dispatchWorkerIdx++ {
		go insConnManager.dispatchWorkerMain()
	}

	return &insConnManager
}

func (connMgr *ConnManager) JoinRoom(roomId string, wsConn *Connection) (err error) {
	var (
		bucket *Bucket
	)

	bucket = connMgr.GetBucket(wsConn)
	err = bucket.JoinRoom(roomId, wsConn)
	return
}

func (connMgr *ConnManager) LeaveRoom(roomId string, wsConn *Connection) (err error) {
	var (
		bucket *Bucket
	)

	bucket = connMgr.GetBucket(wsConn)
	err = bucket.LeaveRoom(roomId, wsConn)
	return
}

// 消息分发到Bucket
func (connMgr *ConnManager) dispatchWorkerMain() {
	var (
		bucketIdx int
		pushJob   *PushJob
		err       error
	)
	for {
		select {
		case pushJob = <-connMgr.dispatchChan:
			GetStats().DispatchPendingDesc()

			// 序列化
			if pushJob.wsMsg, err = EncodeWsMessage(pushJob.Msg); err != nil {
				continue
			}
			// 分发给所有Bucket, 若Bucket拥塞则等待
			for bucketIdx = range connMgr.buckets {
				GetStats().PushJobPendingIncr()
				connMgr.jobChan[bucketIdx] <- pushJob
			}
		}
	}
}

// Job负责消息广播给客户端
func (connMgr *ConnManager) jobWorkerMain(bucketIdx int) {
	var (
		bucket  = connMgr.buckets[bucketIdx]
		pushJob *PushJob
	)

	for {
		select {
		case pushJob = <-connMgr.jobChan[bucketIdx]: // 从Bucket的job queue取出一个任务
			GetStats().PushJobPendingDesc()
			if pushJob.pushType == PushTypeAll {
				bucket.PushAll(pushJob.wsMsg)
			}
		}
	}
}

func (connMgr *ConnManager) GetBucket(wsConnection *Connection) (bucket *Bucket) {
	bucket = connMgr.buckets[wsConnection.connId%uint64(len(connMgr.buckets))]
	return
}

func (connMgr *ConnManager) GetBucketByCID(connId uint64) (bucket *Bucket) {
	bucket = connMgr.buckets[connId%uint64(len(connMgr.buckets))]
	return
}

func (connMgr *ConnManager) AddConn(wsConnection *Connection) {
	var (
		bucket *Bucket
	)

	bucket = connMgr.GetBucket(wsConnection)
	bucket.AddConn(wsConnection)

	GetStats().OnlineConnectionsIncr()
}

func (connMgr *ConnManager) DelConn(wsConnection *Connection) {
	var (
		bucket *Bucket
	)

	bucket = connMgr.GetBucket(wsConnection)
	bucket.DelConn(wsConnection)

	GetStats().OnlineConnectionsDesc()
}

func (connMgr *ConnManager) DelConnByCID(ctx context.Context, connId uint64) {
	var (
		bucket *Bucket
	)
	bucket = connMgr.GetBucketByCID(connId)
	bucket.DelConnByCID(ctx, connId)
}

// PushAll 向所有在线用户发送消息
func (connMgr *ConnManager) PushAll(msg *MessageReq) (err error) {
	var (
		pushJob *PushJob
	)

	pushJob = &PushJob{
		pushType: PushTypeAll,
		Msg:      msg,
	}

	select {
	case connMgr.dispatchChan <- pushJob:
		GetStats().DispatchPendingIncr()
	default:
		err = ErrDispatchChannelFull
		GetStats().DispatchFailIncr()
	}
	return
}

func (connMgr *ConnManager) PushRoom(roomId string, items *MessageReq) (err error) {
	var (
		pushJob *PushJob
	)
	pushJob = &PushJob{
		pushType: PushTypeRoom,
		roomId:   roomId,
		Msg:      items,
	}

	select {
	case connMgr.dispatchChan <- pushJob:
		GetStats().DispatchTotalIncr(1)
	default:
		GetStats().DispatchFailNumIncr(1)
		err = ErrDispatchChannelFull
	}
	return
}

// PushByCID 向指定用户发送消息
func (connMgr *ConnManager) PushByCID(connId uint64, message *MessageReq) (err error) {
	var (
		wsMsg  *Message
		bucket *Bucket
	)

	bucket = connMgr.GetBucketByCID(connId)
	// 序列化
	if wsMsg, err = EncodeWsMessage(message); err != nil {
		return err
	}
	err = bucket.PushByCid(connId, wsMsg)
	return
}

```
`pkg/ws/connection.go`:

```go
package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gorilla/websocket"
	"net/http"
	"sync"
	"time"
)

type Connection struct {
	mutex             sync.Mutex
	connId            uint64
	wsSocket          *ghttp.WebSocket
	inChan            chan *Message
	outChan           chan *Message
	closeChan         chan byte
	isClosed          bool
	lastHeartbeatTime time.Time       // 最近一次心跳时间
	rooms             map[string]bool // 加入了哪些房间
	heartbeatInterval int
	inChannelSize     int
	outChannelSize    int
}

func NewConnection(
	ctx context.Context, connId uint64,
	wsSocket *ghttp.WebSocket,
	heartbeat, inChannelSize, outChannelSize int,
) (c *Connection) {
	c = &Connection{
		wsSocket:          wsSocket,
		connId:            connId,
		inChan:            make(chan *Message, inChannelSize),
		outChan:           make(chan *Message, outChannelSize),
		closeChan:         make(chan byte),
		lastHeartbeatTime: time.Now(),
		rooms:             make(map[string]bool),
		heartbeatInterval: heartbeat,
		inChannelSize:     inChannelSize,
		outChannelSize:    outChannelSize,
	}

	wsSocket.SetCloseHandler(func(code int, text string) error {
		glog.Debug(ctx, fmt.Sprintf("websocket Connection close code: %d, message: %s", code, text))
		c.Close(ctx)
		return nil
	})
	go c.readLoop(ctx)
	go c.writeLoop(ctx)

	return c
}

// 读websocket
func (conn *Connection) readLoop(ctx context.Context) {
	var (
		msgType int
		msgData []byte
		message *Message
		err     error
	)

	for {
		if msgType, msgData, err = conn.wsSocket.ReadMessage(); err != nil {
			goto ERR
		}

		message = BuildWsMessage(msgType, msgData)
		select {
		case conn.inChan <- message:
		case <-conn.closeChan:
			goto CLOSED
		}
	}

ERR:
	conn.Close(ctx)
CLOSED:
}

// 写websocket
func (conn *Connection) writeLoop(ctx context.Context) {
	var (
		message *Message
		err     error
	)
	for {
		select {
		case message = <-conn.outChan:
			if err = conn.wsSocket.WriteMessage(message.MsgType, message.MsgData); err != nil {
				goto ERR
			}
		case <-conn.closeChan:
			goto CLOSED
		}
	}
ERR:
	conn.Close(ctx)
CLOSED:
}

// SendMessage 发送消息
func (conn *Connection) SendMessage(message *Message) (err error) {
	select {
	case conn.outChan <- message:
		// 统计计数
		GetStats().SendMessageTotalIncr()
	case <-conn.closeChan:
		err = ErrConnectionLoss
	default: // 写操作不会阻塞, 因为channel已经预留给websocket一定的缓冲空间
		err = ErrSendMessageFull
		// 统计计数
		GetStats().SendMessageFailIncr()
	}
	return
}

// ReadMessage 读取消息
func (conn *Connection) ReadMessage() (message *Message, err error) {
	select {
	case message = <-conn.inChan:
	case <-conn.closeChan:
		err = ErrConnectionLoss
	}
	return
}

// Close 关闭连接
func (conn *Connection) Close(context.Context) {
	_ = conn.wsSocket.Close()

	conn.mutex.Lock()
	defer conn.mutex.Unlock()

	if !conn.isClosed {
		conn.isClosed = true
		close(conn.closeChan)
	}
}

// IsAlive 检查心跳（不需要太频繁）
func (conn *Connection) IsAlive() bool {
	var (
		now = time.Now()
	)

	conn.mutex.Lock()
	defer conn.mutex.Unlock()

	// 连接已关闭 或者 太久没有心跳
	if conn.isClosed || now.Sub(conn.lastHeartbeatTime) > time.Duration(conn.heartbeatInterval)*time.Second {
		return false
	}
	return true
}

// KeepAlive 更新心跳
func (conn *Connection) KeepAlive() {
	var (
		now = time.Now()
	)

	conn.mutex.Lock()
	defer conn.mutex.Unlock()

	conn.lastHeartbeatTime = now
}

// heartbeatChecker 每隔1秒, 检查一次连接是否健康
func (conn *Connection) heartbeatChecker(ctx context.Context) {
	var (
		timer *time.Timer
	)
	timer = time.NewTimer(time.Duration(conn.heartbeatInterval) * time.Second)
	for {
		select {
		case <-timer.C:
			if !conn.IsAlive() {
				conn.Close(ctx)
				// 更新统计

				goto EXIT
			}
			timer.Reset(time.Duration(conn.heartbeatInterval) * time.Second)
		case <-conn.closeChan:
			timer.Stop()
			goto EXIT
		}
	}

EXIT:
	// 确保连接被关闭
}

// 处理PING请求
func (conn *Connection) handlePing() (resp *MessageRes, err error) {
	conn.KeepAlive()
	t := gtime.Now().Add(time.Duration(conn.heartbeatInterval) * time.Second)

	resp = &MessageRes{
		Service: "ping",
		Action:  "pong",
		Data: PongData{
			SessionId: conn.connId,
			KeepAlive: conn.heartbeatInterval,
			Expire:    t.Unix(),
			DateTime:  t.Format("Y-m-d H:i:s"),
		},
	}
	return resp, nil
}

// 处理JOIN请求
func (conn *Connection) handleJoin(connMgr *ConnManager, maxJoinRoom int, req *MessageReq) (resp *MessageRes, err error) {
	var (
		joinData JoinData
		existed  bool
	)
	err = gconv.Struct(req.Data, &joinData)
	if err != nil {
		return nil, err
	}
	if len(joinData.Room) == 0 {
		return nil, ErrRoomIdInvalid
	}
	if len(conn.rooms) >= maxJoinRoom {
		// 房间超过了数量限制, 忽略这个请求
		return
	}
	// 已加入过
	if _, existed = conn.rooms[joinData.Room]; existed {
		// 忽略掉这个请求
		return
	}
	// 建立房间 -> 连接的关系
	if err = connMgr.JoinRoom(joinData.Room, conn); err != nil {
		return
	}
	// 建立连接 -> 房间的关系
	conn.rooms[joinData.Room] = true
	return
}

// 处理LEAVE请求
func (conn *Connection) handleLeave(connMgr *ConnManager, req *MessageReq) (resp *MessageRes, err error) {
	var (
		leaveData LeaveData
		existed   bool
	)
	err = gconv.Struct(req.Data, &leaveData)
	if err != nil {
		return nil, err
	}
	if len(leaveData.Room) == 0 {
		err = ErrRoomIdInvalid
		return
	}
	// 未加入过
	if _, existed = conn.rooms[leaveData.Room]; !existed {
		// 忽略掉这个请求
		return
	}
	// 删除房间 -> 连接的关系
	if err = connMgr.LeaveRoom(leaveData.Room, conn); err != nil {
		return
	}
	// 删除连接 -> 房间的关系
	delete(conn.rooms, leaveData.Room)
	return
}

func (conn *Connection) leaveAll(connMgr *ConnManager, ctx context.Context) {
	var (
		roomId string
	)
	// 从所有房间中退出
	for roomId = range conn.rooms {
		err := connMgr.LeaveRoom(roomId, conn)
		if err != nil {
			glog.Warning(ctx, "connMgr LeaveRoom error:", err.Error())
		}
		delete(conn.rooms, roomId)
	}
}

// RouterHandle 处理websocket请求
func (conn *Connection) RouterHandle(ctx context.Context, ins *Instance, routers *map[string]Service) {
	var (
		message *Message
		req     *MessageReq
		res     *MessageRes
		resp    *Response
		err     error
		buf     []byte
	)

	// 心跳检测线程
	go conn.heartbeatChecker(ctx)

	// 请求处理协程
	for {
		if message, err = conn.ReadMessage(); err != nil {
			goto ERR
		}

		// 只处理文本消息
		if message.MsgType != websocket.TextMessage {
			continue
		}

		// 解析消息体
		if req, err = DecodeMessage(message.MsgData); err != nil {
			goto ERR
		}

		// 1,收到PING则响应PONG: {"action": "ping"}, {"type": "pong"}
		// 2,收到JOIN则加入ROOM: {"action": "join", "data": {"room": "chrome-plugin"}}
		// 3,收到LEAVE则离开ROOM: {"action": "leave", "data": {"room": "chrome-plugin"}}
		//fmt.Println("收到新消息:", req.Data)
		switch req.Service {
		case "ping":
			res, err = conn.handlePing()
			//if err = conn.SendMessage(&Message{websocket.PongMessage, buf}); err != nil {
			//	if err != ErrSendMessageFull {
			//		goto ERR
			//	} else {
			//		err = nil
			//	}
			//}
			//continue
		//case "join":
		//	res, err = conn.handleJoin(ins.ConnMgr(), 100, req)
		//case "leave":
		//	res, err = conn.handleLeave(ins.ConnMgr(), req)
		default:
			res, err = conn.dispatcher(ctx, req, routers)
		}
		if err != nil {
			resp = &Response{Code: http.StatusInternalServerError, Message: err.Error(), Body: NullResp{}}
		} else {
			resp = &Response{Code: 0, Message: "ok", Body: res}
		}
		if buf, err = json.Marshal(resp); err != nil {
			goto ERR
		}
		// socket缓冲区写满不是致命错误
		if err = conn.SendMessage(&Message{websocket.TextMessage, buf}); err != nil {
			if err != ErrSendMessageFull {
				goto ERR
			} else {
				err = nil
			}
		}
	}

ERR:
	// 确保连接关闭
	conn.Close(ctx)

	// 离开所有房间
	conn.leaveAll(ins.ConnManager, ctx)

	// 从连接池中移除
	ins.ConnManager.DelConn(conn)
	return
}

func (conn *Connection) dispatcher(ctx context.Context, msg *MessageReq, routers *map[string]Service) (*MessageRes, error) {
	var res = &MessageRes{}
	var err error
	// action = join or leave ?
	if s, y := (*routers)[msg.Service]; y {
		// validation
		// before hook
		if h, ok := s.(SrvBefore); ok {
			err = h.Before(ctx, msg)
			if err != nil {
				glog.Warning(ctx, fmt.Sprintf("%s service handle after error:", msg.Service), err)
				return nil, err
			}
		}
		if h, ok := s.(SrvHandler); ok {
			res, err = h.Handle(ctx, msg)
			if err != nil {
				glog.Warning(ctx, fmt.Sprintf("%s service handle error:", msg.Service), err)
				return nil, err
			}
		} else {
			res, err = conn.Handle(ctx, s, msg)
			if err != nil {
				return nil, err
			}
		}
		// after hook
		if h, ok := s.(SrvAfter); ok {
			defer func(r *MessageRes, srvName string) {
				if r == nil {
					r = &MessageRes{}
				}
				err = h.After(ctx, r)
				if err != nil {
					glog.Warning(ctx, fmt.Sprintf("%s service handle after error:", srvName), err)
				}
			}(res, msg.Service)
		}

		return res, nil
	}
	// not found
	return nil, gerror.Newf("Not found service: %s", msg.Service)
}

func (conn *Connection) Handle(ctx context.Context, h Service, req *MessageReq) (res *MessageRes, err error) {
	glog.Infof(ctx, "default service %s handler.. ", req.Service)
	switch req.Action {
	case ActionJoin:
		if o, ok := h.Action().(ActJoin); ok {
			res, err = o.Join(ctx, req)
		}
	case ActionLeave:
		if o, ok := h.Action().(ActLeave); ok {
			res, err = o.Leave(ctx, req)
		}
	case ActionPost:
		if o, ok := h.Action().(ActPost); ok {
			res, err = o.Post(ctx, req)
		}
	case ActionDelete:
		if o, ok := h.Action().(ActDelete); ok {
			res, err = o.Delete(ctx, req)
		}
	case ActionUpdate:
		if o, ok := h.Action().(ActUpdate); ok {
			res, err = o.Update(ctx, req)
		}
	case ActionGet:
		if o, ok := h.Action().(ActGet); ok {
			res, err = o.Get(ctx, req)
		}
	default:
		return nil, gerror.Newf("default service %s not found action: %s ", req.Service, req.Action)
	}

	if res == nil {
		res = &MessageRes{}
	}

	return res, err
}

```
`pkg/ws/errors.go`:

```go
package ws

import (
	"github.com/gogf/gf/v2/errors/gerror"
)

var (
	ErrConnectionLoss = gerror.New("ERR_CONNECTION_LOSS")

	ErrSendMessageFull = gerror.New("ERR_SEND_MESSAGE_FULL")

	ErrJoinRoomTwice = gerror.New("ERR_JOIN_ROOM_TWICE")

	ErrNotInRoom = gerror.New("ERR_NOT_IN_ROOM")

	ErrRoomIdInvalid = gerror.New("ERR_ROOM_ID_INVALID")

	ErrDispatchChannelFull = gerror.New("ERR_DISPATCH_CHANNEL_FULL")

	ErrMergeChannelFull = gerror.New("ERR_MERGE_CHANNEL_FULL")
)

```
`pkg/ws/merger.go`:

```go
package ws

import (
	"encoding/json"
	"fmt"
	"time"
)

type PushBatch struct {
	items       []*json.RawMessage
	commitTimer *time.Timer

	// union {
	room string // 按room合并
	// }
}

type PushContext struct {
	msg *json.RawMessage

	// union {
	room string // 按room合并
	// }
}

type MergeWorker struct {
	mergeType int // 合并类型: 广播, room, uid...

	contextChan chan *PushContext
	timeoutChan chan *PushBatch

	// union {
	room2Batch map[string]*PushBatch // room合并
	allBatch   *PushBatch            // 广播合并
	// }
}

// Merger 广播消息、消息的合并
type Merger struct {
	roomWorkers     []*MergeWorker // 房间合并
	broadcastWorker *MergeWorker   // 广播合并
}

func NewMerger(config *Config) *Merger {
	insMerger := Merger{
		roomWorkers: make([]*MergeWorker, config.MergerWorkerCount),
	}
	insMerger.broadcastWorker = initMergeWorker(PushTypeAll, config)

	return &insMerger
}

func (worker *MergeWorker) autoCommit(batch *PushBatch) func() {
	return func() {
		worker.timeoutChan <- batch
	}
}

func (worker *MergeWorker) commitBatch(batch *PushBatch) (err error) {
	var (
		bizPushData *BizPushData
		message     *MessageReq
		buf         []byte
	)

	bizPushData = &BizPushData{
		Items: batch.items,
	}
	if buf, err = json.Marshal(*bizPushData); err != nil {
		return
	}

	message = &MessageReq{
		Data: buf,
	}

	// 打包发送
	if worker.mergeType == PushTypeAll {
		worker.allBatch = nil
		err = ConnMgr().PushAll(message)
	}
	return
}

func (worker *MergeWorker) mergeWorkerMain(config *Config) {
	var (
		context      *PushContext
		batch        *PushBatch
		timeoutBatch *PushBatch
		isCreated    bool
		err          error
	)
	for {
		select {
		case context = <-worker.contextChan:
			GetStats().MergerPendingDesc()

			isCreated = false
			// 按房间合并
			if worker.mergeType == PushTypeAll { // 广播合并
				batch = worker.allBatch
				if batch == nil {
					batch = &PushBatch{}
					worker.allBatch = batch
					isCreated = true
				}
			}

			// 合并消息
			batch.items = append(batch.items, context.msg)

			// 新建批次, 启动超时自动提交
			if isCreated {
				batch.commitTimer = time.AfterFunc(time.Duration(config.MaxMergerDelay)*time.Millisecond, worker.autoCommit(batch))
			}

			// 批次未满, 继续等待下次提交
			if len(batch.items) < config.MaxMergerBatchSize {
				continue
			}

			// 批次已满, 取消超时自动提交
			batch.commitTimer.Stop()
		case timeoutBatch = <-worker.timeoutChan:
			if worker.mergeType == PushTypeAll {
				batch = worker.allBatch
				// 定时器触发时, 批次已被提交
				if timeoutBatch != batch {
					continue
				}
			}
		}
		// 提交批次
		err = worker.commitBatch(batch)

		// 打点统计
		if worker.mergeType == PushTypeAll {
			GetStats().MergerAllTotalIncr(int64(len(batch.items)))
			if err != nil {
				GetStats().MergerAllFailIncr(int64(len(batch.items)))
			}
		}
	}
}

func initMergeWorker(mergeType int, config *Config) (worker *MergeWorker) {
	worker = &MergeWorker{
		mergeType:   mergeType,
		room2Batch:  make(map[string]*PushBatch),
		contextChan: make(chan *PushContext, config.MergerChannelSize),
		timeoutChan: make(chan *PushBatch, config.MergerChannelSize),
	}
	go worker.mergeWorkerMain(config)
	return
}

func (worker *MergeWorker) pushAll(msg *json.RawMessage) (err error) {
	var (
		context *PushContext
	)
	context = &PushContext{
		msg: msg,
	}
	select {
	case worker.contextChan <- context:
		GetStats().MergerPendingIncr()
	default:
		err = ErrMergeChannelFull
	}
	return
}

// PushAll 广播合并推送
func (merger *Merger) PushAll(msg *json.RawMessage) (err error) {
	return merger.broadcastWorker.pushAll(msg)
}

func (merger *Merger) PushByCid(connId uint64, msg *json.RawMessage) (err error) {
	fmt.Println(connId, msg)
	return err
}

```
`pkg/ws/protocol.go`:

```go
package ws

import (
	"encoding/json"
	"github.com/gorilla/websocket"
)

// 推送类型
const (
	ActionPost   = "post"
	ActionGet    = "get"
	ActionDelete = "delete"
	ActionUpdate = "update"
	ActionJoin   = "join"
	ActionLeave  = "leave"
	PushTypeUser = 0 // 推送房间
	PushTypeRoom = 1 // 推送房间
	PushTypeAll  = 2 // 推送在线
)

// Message websocket的Message对象
type Message struct {
	MsgType int
	MsgData []byte
}

// BizMessage 业务消息的固定格式(type+data)
type BizMessage struct {
	Type string          `json:"type"` // type消息类型: PING, PONG, JOIN, LEAVE, PUSH
	Data json.RawMessage `json:"data"` // data数据字段
}

// Data数据类型

// BizPushData PUSH
type BizPushData struct {
	Items []*json.RawMessage `json:"items"`
}

// PingData PING
type PingData struct{}

// PongData PONG
type PongData struct {
	SessionId uint64 `json:"session_id"`
	KeepAlive int    `json:"keep_alive"`
	DateTime  string `json:"date_time"`
	Expire    int64  `json:"expire"`
}

// JoinData JOIN
type JoinData struct {
	Room string `json:"room"`
}

// LeaveData LEAVE
type LeaveData struct {
	Room string `json:"room"`
}

func BuildWsMessage(msgType int, msgData []byte) (wsMessage *Message) {
	return &Message{
		MsgType: msgType,
		MsgData: msgData,
	}
}

func EncodeWsMessage(message *MessageReq) (wsMessage *Message, err error) {
	var (
		buf []byte
	)
	if buf, err = json.Marshal(Response{Code: 0, Message: "ok", Body: *message}); err != nil {
		return
	}
	wsMessage = &Message{websocket.TextMessage, buf}
	return
}

type MessageReq struct {
	Service string      `json:"service"`
	Action  string      `json:"action"`
	Data    interface{} `json:"data"`
}

type MessageRes struct {
	Service string      `json:"service"`
	Action  string      `json:"action"`
	Data    interface{} `json:"data"`
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Body    interface{} `json:"body"`
}

type NullResp struct{}

// DecodeMessage 解析{"type": "PING", "data": {...}}的包
func DecodeMessage(buf []byte) (message *MessageReq, err error) {
	var (
		msgObj MessageReq
	)

	if err = json.Unmarshal(buf, &msgObj); err != nil {
		return nil, err
	}

	message = &msgObj
	return
}

```
`pkg/ws/socket.go`:

```go
package ws

import (
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"sync/atomic"
)

var insInstance = Instance{}

type Instance struct {
	ServerId    *uint64      `json:"serverId"`
	ConnManager *ConnManager `json:"connMgr"`
	Merge       *Merger      `json:"merger"`
	Cfg         *Config      `json:"config"`
	Stat        *Statistics  `json:"stats"`
}

func NewSocket(id *uint64, cfg *Config) *Instance {
	// InitStats
	insInstance.Stat = GetStats()
	// InitConnMgr
	insInstance.ConnManager = NewConnMgr(cfg)
	// InitMerger
	insInstance.Merge = NewMerger(cfg)
	// serverId
	insInstance.ServerId = id
	// config
	insInstance.Cfg = cfg

	return &insInstance
}

func (i *Instance) GetInstance() *Instance {
	return i
}

func (i *Instance) Connection(ctx context.Context, wsSocket *ghttp.WebSocket, routers *map[string]Service) *Instance {
	conn := NewConnection(ctx, atomic.AddUint64(i.ServerId, 1),
		wsSocket, i.Cfg.HeartbeatInterval,
		i.Cfg.InChannelSize,
		i.Cfg.OutChannelSize,
	)
	// 连接加入管理器, 可以推送端查找到
	i.ConnManager.AddConn(conn)
	conn.RouterHandle(ctx, i, routers)
	return i
}

```
`pkg/ws/statistics.go`:

```go
package ws

import (
	"encoding/json"
	"sync/atomic"
)

var insStats = Statistics{}

type Statistics struct {
	// 反馈在线长连接的数量
	OnlineConnections int64 `json:"online_connections"`

	// 反馈客户端的推送压力
	SendMessageTotal int64 `json:"send_message_total"`
	SendMessageFail  int64 `json:"send_message_fail"`

	// 反馈ConnMgr消息分发模块的压力
	// 推送失败次数
	PushFail        int64 `json:"push_fail"`
	DispatchPending int64 `json:"dispatch_pending"`
	PushJobPending  int64 `json:"push_job_pending"`
	// 分发总消息数
	DispatchTotal int64 `json:"dispatch_total"`
	// 分发丢弃消息数
	DispatchFail int64 `json:"dispatch_fail"`
	// 返回出房间在线的总数, 有利于分析内存上涨的原因
	RoomCount int64 `json:"room_count"`

	// Merger模块处理队列, 反馈出消息合并的压力情况
	MergerPending int64 `json:"merger_pending"`

	// Merger模块合并发送的消息总数与失败总数
	MergerRoomTotal int64 `json:"merger_room_total"`
	MergerAllTotal  int64 `json:"merger_all_total"`
	MergerRoomFail  int64 `json:"merger_room_fail"`
	MergerAllFail   int64 `json:"merger_all_fail"`
}

func GetStats() *Statistics {
	return &insStats
}

func (s *Statistics) GetStats() *Statistics {
	return s
}

func (s *Statistics) DispatchPendingIncr() {
	atomic.AddInt64(&s.DispatchPending, 1)
}

func (s *Statistics) DispatchPendingDesc() {
	atomic.AddInt64(&s.DispatchPending, -1)
}

func (s *Statistics) PushJobPendingIncr() {
	atomic.AddInt64(&s.PushJobPending, 1)
}

func (s *Statistics) PushJobPendingDesc() {
	atomic.AddInt64(&s.PushJobPending, -1)
}

func (s *Statistics) OnlineConnectionsIncr() {
	atomic.AddInt64(&s.OnlineConnections, 1)
}

func (s *Statistics) OnlineConnectionsDesc() {
	atomic.AddInt64(&s.OnlineConnections, -1)
}

func (s *Statistics) RoomCountIncr() {
	atomic.AddInt64(&s.RoomCount, 1)
}

func (s *Statistics) RoomCountDesc() {
	atomic.AddInt64(&s.RoomCount, -1)
}

func (s *Statistics) MergerPendingIncr() {
	atomic.AddInt64(&s.MergerPending, 1)
}

func (s *Statistics) MergerPendingDesc() {
	atomic.AddInt64(&s.MergerPending, -1)
}

func (s *Statistics) MergerAllTotalIncr(batchSize int64) {
	atomic.AddInt64(&s.MergerAllTotal, batchSize)
}

func (s *Statistics) MergerAllFailIncr(batchSize int64) {
	atomic.AddInt64(&s.MergerAllFail, batchSize)
}

func (s *Statistics) DispatchFailIncr() {
	atomic.AddInt64(&s.DispatchFail, 1)
}

func (s *Statistics) DispatchTotalIncr(batchSize int64) {
	atomic.AddInt64(&s.DispatchTotal, batchSize)
}

func (s *Statistics) DispatchFailNumIncr(batchSize int64) {
	atomic.AddInt64(&s.DispatchFail, batchSize)
}

func (s *Statistics) SendMessageFailIncr() {
	atomic.AddInt64(&s.SendMessageFail, 1)
}

func (s *Statistics) SendMessageTotalIncr() {
	atomic.AddInt64(&s.SendMessageTotal, 1)
}

func (s *Statistics) Dump() (data []byte, err error) {
	return json.Marshal(s)
}

```
`pkg/ws/types.go`:

```go
package ws

import (
	"context"
)

type SrvBefore interface {
	Before(ctx context.Context, message *MessageReq) error
}

type SrvHandler interface {
	Handle(ctx context.Context, message *MessageReq) (*MessageRes, error)
}

type SrvAfter interface {
	After(ctx context.Context, response *MessageRes) error
}

type SrvAction interface {
	Action() Actions
}

type Service interface {
	SrvAction
}

type ActPost interface {
	Post(ctx context.Context, message *MessageReq) (*MessageRes, error)
}

type ActDelete interface {
	Delete(ctx context.Context, message *MessageReq) (*MessageRes, error)
}

type ActUpdate interface {
	Update(ctx context.Context, message *MessageReq) (*MessageRes, error)
}

type ActGet interface {
	Get(ctx context.Context, message *MessageReq) (*MessageRes, error)
}

type ActJoin interface {
	Join(ctx context.Context, message *MessageReq) (*MessageRes, error)
}

type ActLeave interface {
	Leave(ctx context.Context, message *MessageReq) (*MessageRes, error)
}

type Actions interface {
	ActPost
	ActDelete
	ActUpdate
	ActGet
	ActJoin
	ActLeave
}

```
`sdk/application.go`:

```go
package sdk

import (
	"github.com/mkrss/plus-core/core/v2/app"
	"github.com/mkrss/plus-core/sdk/v2/runtime"
)

var Runtime app.IRuntime = runtime.NewConfig()

```
`sdk/bucket/bucket_memory.go`:

```go
package bucket

import (
	"context"
	"sync"
)

// Memory 通用安全桶
type Memory[T any] struct {
	Mu  sync.Locker
	Idx string
	M   map[string]T
}

func (b *Memory[T]) Index() string {
	return b.Idx
}

func (b *Memory[T]) Set(ctx context.Context, key string, item T) (int64, error) {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	b.M[key] = item
	return 1, nil
}

func (b *Memory[T]) Del(ctx context.Context, key string) (int64, error) {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	delete(b.M, key)
	return 1, nil
}

func (b *Memory[T]) Get(ctx context.Context, key string) (T, error) {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	return b.M[key], nil
}

func (b *Memory[T]) Len(ctx context.Context) (int64, error) {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	return int64(len(b.M)), nil
}

func (b *Memory[T]) Has(ctx context.Context, key string) (bool, error) {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	if _, ok := b.M[key]; ok {
		return true, nil
	}
	return false, nil
}

func (b *Memory[T]) All(ctx context.Context) (map[string]T, error) {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	return b.M, nil
}

```
`sdk/bucket/bucket_redis.go`:

```go
package bucket

import (
	"context"
	"github.com/go-redsync/redsync/v4"
	"github.com/redis/go-redis/v9"
	"log"
)

type Redis struct {
	Mu    *redsync.Mutex
	Table string
	Store *redis.Client
	Safe  bool
}

func NewRedis(table string, mutex *redsync.Mutex, client *redis.Client, safe bool) *Redis {
	return &Redis{
		Mu:    mutex,
		Table: table,
		Store: client,
		Safe:  safe,
	}
}

func (b *Redis) Index() string {
	return b.Table
}

func (b *Redis) Lock(ctx context.Context) error {
	return b.Mu.LockContext(ctx)
}

func (b *Redis) Unlock(ctx context.Context) {
	_, err := b.Mu.UnlockContext(ctx)
	if err != nil {
		log.Println("Redis UnlockContext error:", err.Error())
	}
}

func (b *Redis) Set(ctx context.Context, field string, value string) (int64, error) {
	if b.Safe {
		err := b.Lock(ctx)
		if err != nil {
			return 0, err
		}
		defer b.Unlock(ctx)
	}

	return b.Store.HSet(ctx, b.Table, field, value).Result()
}

func (b *Redis) Del(ctx context.Context, field string) (int64, error) {
	if b.Safe {
		err := b.Lock(ctx)
		if err != nil {
			return 0, err
		}
		defer b.Unlock(ctx)
	}

	return b.Store.HDel(ctx, b.Table, field).Result()
}

func (b *Redis) Get(ctx context.Context, field string) (string, error) {
	if b.Safe {
		err := b.Lock(ctx)
		if err != nil {
			return "", err
		}
		defer b.Unlock(ctx)
	}

	return b.Store.HGet(ctx, b.Table, field).Result()
}

func (b *Redis) Len(ctx context.Context) (int64, error) {
	if b.Safe {
		err := b.Lock(ctx)
		if err != nil {
			return 0, err
		}
		defer b.Unlock(ctx)
	}

	return b.Store.HLen(ctx, b.Table).Result()
}

func (b *Redis) Has(ctx context.Context, field string) (bool, error) {
	if b.Safe {
		err := b.Lock(ctx)
		if err != nil {
			return false, err
		}
		defer b.Unlock(ctx)
	}

	return b.Store.HExists(ctx, b.Table, field).Result()
}

func (b *Redis) All(ctx context.Context) (map[string]string, error) {
	if b.Safe {
		err := b.Lock(ctx)
		if err != nil {
			return nil, err
		}
		defer b.Unlock(ctx)
	}
	return b.Store.HGetAll(ctx, b.Table).Result()
}

```
`sdk/bucket/bucket_redis_test.go`:

```go
package bucket

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/redis/go-redis/v9"
	"testing"
	"time"
)

type Item struct {
	ActiveT      int64  `json:"active_t"`
	AgentID      int64  `json:"agent_id"`
	Chips        int64  `json:"chips"`
	Chips2SQLT   int64  `json:"chips2sql_t"`
	ChipsChangeT int64  `json:"chips_change_t"`
	UserTag      string `json:"user_tag"`
}

func TestSet(t *testing.T) {
	opt := redis.Options{
		Addr:     "test.com:6379",
		Password: "aa123456",
	}
	client := redis.NewClient(&opt)
	sync := redsync.New(goredis.NewPool(client))
	item := Item{
		ActiveT:      1701245434,
		AgentID:      3540,
		Chips:        100000,
		Chips2SQLT:   1701244586,
		ChipsChangeT: 1701245440,
		UserTag:      "g2gCbQAAABgyMDIzMTEyOTA0MTA0MDI5NzY1MzA5NTRhBA==",
	}
	item1 := Item{AgentID: 3540}
	var tests = []struct {
		Table string
		Key   string
		Val   string
	}{
		{Table: "testBucket", Key: "123456", Val: gconv.String(item)},
		{Table: "testBucket", Key: "123457", Val: gconv.String(item1)},
	}
	for i, test := range tests {
		key := fmt.Sprintf("%s:%d", test.Table, i)
		r := NewRedis(test.Table, sync.NewMutex(key, redsync.WithRetryDelay(60*time.Second)), client, false)
		ctx := context.Background()
		set, err := r.Set(ctx, test.Key, test.Val)
		if err != nil {
			t.Error(`r.Set fail`, test.Table, test.Key, test.Val, err.Error())
		}
		t.Log("set result:", set)
		val, err := r.Get(ctx, test.Key)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}
		if test.Val != val {
			t.Error(`get result fail`, test.Val, val)
		}
		var res Item
		err = json.Unmarshal([]byte(val), &res)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}
		t.Log("json.Unmarshal result:", res.AgentID)
	}
}

func TestGet(t *testing.T) {
	opt := redis.Options{
		Addr:     "test.com:6379",
		Password: "aa123456",
	}
	client := redis.NewClient(&opt)
	sync := redsync.New(goredis.NewPool(client))
	item := Item{
		ActiveT:      1701245434,
		AgentID:      3540,
		Chips:        100000,
		Chips2SQLT:   1701244586,
		ChipsChangeT: 1701245440,
		UserTag:      "g2gCbQAAABgyMDIzMTEyOTA0MTA0MDI5NzY1MzA5NTRhBA==",
	}
	item1 := Item{AgentID: 3540}
	var tests = []struct {
		Table string
		Key   string
		Val   string
	}{
		{Table: "testBucket", Key: "123456", Val: gconv.String(item)},
		{Table: "testBucket", Key: "123457", Val: gconv.String(item1)},
	}
	for i, test := range tests {
		key := fmt.Sprintf("%s:%d", test.Table, i)
		r := NewRedis(test.Table, sync.NewMutex(key, redsync.WithRetryDelay(60*time.Second)), client, false)
		ctx := context.Background()
		val, err := r.Get(ctx, test.Key)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}
		if test.Val != val {
			t.Error(`get result fail`, test.Val, val)
		}
		var res Item
		err = json.Unmarshal([]byte(val), &res)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}
		t.Log("json.Unmarshal result:", res.AgentID)
	}
}

func TestHas(t *testing.T) {
	opt := redis.Options{
		Addr:     "test.com:6379",
		Password: "aa123456",
	}
	client := redis.NewClient(&opt)
	sync := redsync.New(goredis.NewPool(client))
	item := Item{
		ActiveT:      1701245434,
		AgentID:      3540,
		Chips:        100000,
		Chips2SQLT:   1701244586,
		ChipsChangeT: 1701245440,
		UserTag:      "g2gCbQAAABgyMDIzMTEyOTA0MTA0MDI5NzY1MzA5NTRhBA==",
	}
	item1 := Item{AgentID: 3540}
	var tests = []struct {
		Table string
		Key   string
		Val   string
	}{
		{Table: "testBucket", Key: "123456", Val: gconv.String(item)},
		{Table: "testBucket", Key: "123457", Val: gconv.String(item1)},
	}
	for i, test := range tests {
		key := fmt.Sprintf("%s:%d", test.Table, i)
		r := NewRedis(test.Table, sync.NewMutex(key, redsync.WithRetryDelay(60*time.Second)), client, false)
		ctx := context.Background()
		val, err := r.Has(ctx, test.Key)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}

		t.Log("r.Has result:", val)
	}
}

func TestDel(t *testing.T) {
	opt := redis.Options{
		Addr:     "test.com:6379",
		Password: "aa123456",
	}
	client := redis.NewClient(&opt)
	sync := redsync.New(goredis.NewPool(client))
	item := Item{
		ActiveT:      1701245434,
		AgentID:      3540,
		Chips:        100000,
		Chips2SQLT:   1701244586,
		ChipsChangeT: 1701245440,
		UserTag:      "g2gCbQAAABgyMDIzMTEyOTA0MTA0MDI5NzY1MzA5NTRhBA==",
	}
	item1 := Item{AgentID: 3540}
	var tests = []struct {
		Table string
		Key   string
		Val   string
	}{
		{Table: "testBucket", Key: "123456", Val: gconv.String(item)},
		{Table: "testBucket", Key: "123457", Val: gconv.String(item1)},
	}
	for i, test := range tests {
		key := fmt.Sprintf("%s:%d", test.Table, i)
		r := NewRedis(test.Table, sync.NewMutex(key, redsync.WithRetryDelay(60*time.Second)), client, false)
		ctx := context.Background()
		val, err := r.Del(ctx, test.Key)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}

		t.Log("r.Del result:", val)
	}
}

func TestLen(t *testing.T) {
	opt := redis.Options{
		Addr:     "test.com:6379",
		Password: "aa123456",
	}
	client := redis.NewClient(&opt)
	sync := redsync.New(goredis.NewPool(client))
	item := Item{
		ActiveT:      1701245434,
		AgentID:      3540,
		Chips:        100000,
		Chips2SQLT:   1701244586,
		ChipsChangeT: 1701245440,
		UserTag:      "g2gCbQAAABgyMDIzMTEyOTA0MTA0MDI5NzY1MzA5NTRhBA==",
	}
	item1 := Item{AgentID: 3540}
	var tests = []struct {
		Table string
		Key   string
		Val   string
	}{
		{Table: "testBucket", Key: "123456", Val: gconv.String(item)},
		{Table: "testBucket", Key: "123457", Val: gconv.String(item1)},
	}
	for i, test := range tests {
		key := fmt.Sprintf("%s:%d", test.Table, i)
		r := NewRedis(test.Table, sync.NewMutex(key, redsync.WithRetryDelay(60*time.Second)), client, false)
		ctx := context.Background()
		val, err := r.Len(ctx)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}

		t.Log("r.Len result:", val)
	}
}

```
`sdk/cache/cache.go`:

```go
package cache

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/mkrss/plus-core/core/v2/cache"
	"time"
)

// NewCache 创建对应上下文缓存
func NewCache(prefix string, store cache.ICache) cache.ICache {
	return &Cache{
		prefix: prefix,
		store:  store,
	}
}

type Cache struct {
	prefix string
	store  cache.ICache
}

// String string输出
func (e *Cache) String() string {
	if e.store == nil {
		return ""
	}
	return e.store.String()
}

func (e *Cache) getPrefixKey(key string) string {
	if e.prefix != "" {
		return fmt.Sprintf("%s:%s", e.prefix, key)
	}
	return key
}

// SetPrefix 设置前缀
func (e *Cache) SetPrefix(prefix string) {
	e.prefix = prefix
}

// Connect 初始化
func (e *Cache) Connect() error {
	return nil
	//return e.store.Connect()
}

// Get val in cache
func (e *Cache) Get(ctx context.Context, key string) (*gvar.Var, error) {
	return e.store.Get(ctx, e.getPrefixKey(key))
}

// Set val in cache
func (e *Cache) Set(ctx context.Context, key string, val interface{}, expire int) error {
	return e.store.Set(ctx, e.getPrefixKey(key), val, expire)
}

// Del delete key in cache
func (e *Cache) Del(ctx context.Context, key string) error {
	return e.store.Del(ctx, e.getPrefixKey(key))
}

// HashGet get val in hashtable cache
func (e *Cache) HashGet(ctx context.Context, hk, key string) (*gvar.Var, error) {
	return e.store.HashGet(ctx, hk, e.getPrefixKey(key))
}

func (e *Cache) HashSet(ctx context.Context, key string, fields map[string]interface{}) (int64, error) {
	return e.store.HashSet(ctx, key, fields)
}

func (e *Cache) HashMSet(ctx context.Context, key string, fields map[string]interface{}) error {
	return e.store.HashMSet(ctx, key, fields)
}

func (e *Cache) HashMGet(ctx context.Context, key string, fields ...string) (gvar.Vars, error) {
	return e.store.HashMGet(ctx, key, fields...)
}

func (e *Cache) ListLPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	return e.store.ListLPush(ctx, key, values...)
}

func (e *Cache) ListRange(ctx context.Context, key string, start, stop int64) (gvar.Vars, error) {
	return e.store.ListRange(ctx, key, start, stop)
}

func (e *Cache) HashVals(ctx context.Context, key string) (gvar.Vars, error) {
	return e.store.HashVals(ctx, key)
}

func (e *Cache) HashLen(ctx context.Context, key string) (int64, error) {
	return e.store.HashLen(ctx, key)
}

func (e *Cache) HashGetAll(ctx context.Context, key string) (*gvar.Var, error) {
	return e.store.HashGetAll(ctx, key)
}

// HashDel delete one key:value pair in hashtable cache
func (e *Cache) HashDel(ctx context.Context, hk, key string) error {
	return e.store.HashDel(ctx, hk, e.getPrefixKey(key))
}

func (e *Cache) ListRPop(ctx context.Context, key string, count ...int) (*gvar.Var, error) {
	return e.store.ListRPop(ctx, key, count...)
}

// Increase value
func (e *Cache) Increase(ctx context.Context, key string) (int64, error) {
	return e.store.Increase(ctx, e.getPrefixKey(key))
}

func (e *Cache) Decrease(ctx context.Context, key string) (int64, error) {
	return e.store.Decrease(ctx, e.getPrefixKey(key))
}

func (e *Cache) Expire(ctx context.Context, key string, dur time.Duration) error {
	return e.store.Expire(ctx, e.getPrefixKey(key), dur)
}

```
`sdk/cache/gredis/gredis.go`:

```go
package gredis

import (
	"context"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/util/gconv"
	"time"
)

// NewGredis redis模式
func NewGredis(client *gredis.Redis) (*Gredis, error) {
	r := &Gredis{
		client: client,
	}
	return r, nil
}

// Gredis cache implement
type Gredis struct {
	client *gredis.Redis
}

func (*Gredis) String() string {
	return "gredis"
}

// connect connect test
func (r *Gredis) connect() error {
	return nil
}

// Get from a key
func (r *Gredis) Get(ctx context.Context, key string) (*gvar.Var, error) {
	return r.client.Do(ctx, "GET", key)
}

// Set value with key and expire time
func (r *Gredis) Set(ctx context.Context, key string, val interface{}, expire int) error {
	var err error
	if expire != 0 {
		_, err = r.client.Do(ctx, "SET", key, val, "EX", expire)
	} else {
		_, err = r.client.Do(ctx, "SET", key, val)
	}

	return err
}

// Del delete key in redis
func (r *Gredis) Del(ctx context.Context, key string) error {
	_, err := r.client.Do(ctx, "DEL", key)
	return err
}

// HashGet from a key
func (r *Gredis) HashGet(ctx context.Context, hk, key string) (*gvar.Var, error) {
	return r.client.Do(ctx, "HGET", hk, key)
}

func (r *Gredis) HashSet(ctx context.Context, key string, fields map[string]interface{}) (int64, error) {
	var s = []interface{}{key}
	for k, v := range fields {
		s = append(s, k, v)
	}
	v, err := r.client.Do(ctx, "HSet", s...)
	return v.Int64(), err
}

func (r *Gredis) HashMSet(ctx context.Context, key string, fields map[string]interface{}) error {
	var s = []interface{}{key}
	for k, v := range fields {
		s = append(s, k, v)
	}
	_, err := r.client.Do(ctx, "HMSet", s...)
	return err
}

func (r *Gredis) HashMGet(ctx context.Context, key string, fields ...string) (gvar.Vars, error) {
	v, err := r.client.Do(ctx, "HMGet", append([]interface{}{key}, gconv.Interfaces(fields)...)...)
	return v.Vars(), err
}

func (r *Gredis) HashVals(ctx context.Context, key string) (gvar.Vars, error) {
	v, err := r.client.Do(ctx, "HVals", key)
	return v.Vars(), err
}

func (r *Gredis) HashLen(ctx context.Context, key string) (int64, error) {
	v, err := r.client.Do(ctx, "HLen", key)
	return v.Int64(), err
}

func (r *Gredis) HashGetAll(ctx context.Context, key string) (*gvar.Var, error) {
	v, err := r.client.Do(ctx, "HGetAll", key)
	return v, err
}

// HashDel delete key in specify redis's hashtable
func (r *Gredis) HashDel(ctx context.Context, hk, key string) error {
	_, err := r.client.Do(ctx, "HDEL", hk, key)
	r.client.LPush(ctx, key)
	r.client.RPop(ctx, key)
	return err
}

func (r *Gredis) ListLPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	v, err := r.client.Do(ctx, "LPush", append([]interface{}{key}, values...)...)
	return v.Int64(), err
}

func (r *Gredis) ListRange(ctx context.Context, key string, start, stop int64) (gvar.Vars, error) {
	v, err := r.client.Do(ctx, "LRange", key, start, stop)
	return v.Vars(), err
}

func (r *Gredis) ListRPop(ctx context.Context, key string, count ...int) (*gvar.Var, error) {
	if len(count) > 0 {
		return r.client.Do(ctx, "RPop", key, count[0])
	}
	return r.client.Do(ctx, "RPop", key)
}

// Increase get Increase
func (r *Gredis) Increase(ctx context.Context, key string) (int64, error) {
	v, err := r.client.Do(ctx, "INCR", key)
	return v.Int64(), err
}

func (r *Gredis) Decrease(ctx context.Context, key string) (int64, error) {
	v, err := r.client.Do(ctx, "DECR", key)
	return v.Int64(), err
}

// Expire Set ttl
func (r *Gredis) Expire(ctx context.Context, key string, dur time.Duration) error {
	_, err := r.client.Do(ctx, "EXPIRE", key, dur)
	return err
}

// GetClient 暴露原生client
func (r *Gredis) GetClient() *gredis.Redis {
	return r.client
}

```
`sdk/cache/memory/memory.go`:

```go
package memory

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"strings"
	"time"
)

// NewMemory memory模式
func NewMemory() *Memory {
	return &Memory{
		cache: gcache.New(),
	}
}

type Memory struct {
	cache *gcache.Cache
}

func (*Memory) String() string {
	return "memory"
}

func (m *Memory) connect() {
}

func (m *Memory) Get(ctx context.Context, key string) (*gvar.Var, error) {
	return m.getItem(ctx, key)
}

func (m *Memory) getItem(ctx context.Context, key string) (*gvar.Var, error) {
	return m.cache.Get(ctx, key)
}

func (m *Memory) Set(ctx context.Context, key string, val interface{}, expire int) error {
	return m.setItem(ctx, key, val, expire)
}

func (m *Memory) setItem(ctx context.Context, key string, item interface{}, expire int) error {
	return m.cache.Set(ctx, key, item, time.Duration(expire)*time.Second)
}

func (m *Memory) Del(ctx context.Context, key string) error {
	return m.del(ctx, key)
}

func (m *Memory) del(ctx context.Context, key string) error {
	_, err := m.cache.Remove(ctx, key)
	return err
}

func (m *Memory) HashGet(ctx context.Context, hk, key string) (*gvar.Var, error) {
	v, err := m.getItem(ctx, fmt.Sprintf("%s:%s", hk, key))
	if err != nil || v == nil {
		return nil, err
	}
	return v, err
}

func (m *Memory) HashSet(ctx context.Context, key string, fields map[string]interface{}) (int64, error) {
	var n int64
	var err error
	for k, v := range fields {
		err = m.setItem(ctx, fmt.Sprintf("%s:%s", key, k), v, -1)
		if err != nil {
			continue
		}
		n++
	}

	return n, err
}

func (m *Memory) HashMSet(ctx context.Context, key string, fields map[string]interface{}) error {
	var n int64
	var err error
	for k, v := range fields {
		err = m.setItem(ctx, fmt.Sprintf("%s:%s", key, k), v, -1)
		if err != nil {
			continue
		}
		n++
	}
	return err
}

func (m *Memory) HashMGet(ctx context.Context, key string, fields ...string) (gvar.Vars, error) {
	var vars gvar.Vars
	for _, hk := range fields {
		v, err := m.getItem(ctx, fmt.Sprintf("%s:%s", hk, key))
		if err != nil || v == nil {
			return nil, err
		}
		vars = append(vars, v)
	}

	return vars, nil
}

func (m *Memory) HashVals(ctx context.Context, key string) (gvar.Vars, error) {
	v, err := m.getItem(ctx, key)
	if err != nil || v == nil {
		return nil, err
	}

	return gvar.Vars{v}, err
}

func (m *Memory) HashLen(ctx context.Context, key string) (int64, error) {
	var n int64
	keys, err := m.cache.Keys(ctx)
	if err != nil {
		return 0, err
	}
	for _, mkey := range keys {
		if s, ok := mkey.(string); ok {
			if strings.Contains(s, fmt.Sprintf("%s:", key)) {
				n++
			}
		}
	}
	return n, err
}

func (m *Memory) HashGetAll(ctx context.Context, key string) (*gvar.Var, error) {
	var vals map[string]interface{}
	keys, err := m.cache.Keys(ctx)
	if err != nil {
		return nil, err
	}
	for _, mkey := range keys {
		if s, ok := mkey.(string); ok {
			if strings.Contains(s, fmt.Sprintf("%s:", key)) {
				get, err := m.Get(ctx, s)
				if err != nil {
					return nil, err
				}
				list := strings.Split(s, ":")
				if len(list) > 0 {
					vals[list[1]] = get.Val()
				}
			}
		}
	}
	return g.NewVar(vals), err
}

func (m *Memory) HashDel(ctx context.Context, hk, key string) error {
	return m.del(ctx, fmt.Sprintf("%s:%s", hk, key))
}

func (m *Memory) ListLPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	// todo impl
	return 0, nil
}

func (m *Memory) ListRPop(ctx context.Context, key string, count ...int) (*gvar.Var, error) {
	// todo impl
	return gvar.New(key), nil
}

func (m *Memory) ListRange(ctx context.Context, key string, start, stop int64) (gvar.Vars, error) {
	// todo impl
	var vars gvar.Vars
	return vars, nil
}

func (m *Memory) Increase(ctx context.Context, key string) (int64, error) {
	err := m.calculate(ctx, key, 1)
	if err != nil {
		return 0, err
	}
	v, err := m.getItem(ctx, key)
	if err != nil {
		return 0, err
	}
	if v == nil {
		return 0, fmt.Errorf("%s not exist", key)
	}
	return v.Int64(), nil
}

func (m *Memory) Decrease(ctx context.Context, key string) (int64, error) {
	err := m.calculate(ctx, key, -1)
	if err != nil {
		return 0, err
	}
	v, err := m.getItem(ctx, key)
	if err != nil {
		return 0, err
	}
	if v == nil {
		return 0, fmt.Errorf("%s not exist", key)
	}
	return v.Int64(), nil
}

func (m *Memory) calculate(ctx context.Context, key string, num int) error {
	v, err := m.getItem(ctx, key)
	if err != nil {
		return err
	}
	if v == nil {
		return fmt.Errorf("%s not exist", key)
	}
	expire, err := m.cache.GetExpire(ctx, key)
	if err != nil {
		return err
	}
	return m.cache.Set(ctx, key, v.Int()+num, expire)
}

func (m *Memory) Expire(ctx context.Context, key string, dur time.Duration) error {
	v, err := m.getItem(ctx, key)
	if err != nil {
		return err
	}
	if v == nil {
		err = fmt.Errorf("%s not exist", key)
		return err
	}
	return m.cache.Set(ctx, key, v, dur)
}

```
`sdk/cache/memory/memory_test.go`:

```go
package memory

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestMemory_Get(t *testing.T) {
	type fields struct {
		items   *sync.Map
		queue   *sync.Map
		wait    sync.WaitGroup
		mutex   sync.RWMutex
		PoolNum uint
	}
	type args struct {
		key    string
		value  string
		expire int
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    string
		wantErr bool
	}{
		{
			"test01",
			fields{},
			args{
				key:    "test",
				value:  "test",
				expire: 10,
			},
			"test",
			false,
		},
		{
			"test02",
			fields{},
			args{
				key:    "test",
				value:  "test1",
				expire: 1,
			},
			"",
			true,
		},
	}
	ctx := context.Background()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewMemory()
			if err := m.Set(ctx, tt.args.key, tt.args.value, tt.args.expire); err != nil {
				t.Errorf("Set() error = %v", err)
				return
			}
			time.Sleep(2 * time.Second)
			got, err := m.Get(ctx, tt.args.key)
			if (err != nil) != tt.wantErr {
				t.Errorf("Get() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got.String() != tt.want {
				t.Errorf("Get() got = %v, want %v", got, tt.want)
			}
		})
	}
}

```
`sdk/cache/redis/redis.go`:

```go
package redis

import (
	"context"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// NewRedis redis模式
func NewRedis(client *redis.Client, options *redis.Options) (*Redis, error) {
	if client == nil {
		client = redis.NewClient(options)
	}
	r := &Redis{
		client: client,
	}
	err := r.connect()
	if err != nil {
		return nil, err
	}
	return r, nil
}

// Redis cache implement
type Redis struct {
	client *redis.Client
}

func (*Redis) String() string {
	return "redis"
}

// connect connect test
func (r *Redis) connect() error {
	var err error
	_, err = r.client.Ping(context.TODO()).Result()
	return err
}

// Get from a key
func (r *Redis) Get(ctx context.Context, key string) (*gvar.Var, error) {
	result, err := r.client.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	return g.NewVar(result), nil
}

// Set value with key and expire time
func (r *Redis) Set(ctx context.Context, key string, val interface{}, expire int) error {
	return r.client.Set(ctx, key, val, time.Duration(expire)*time.Second).Err()
}

// Del delete key in redis
func (r *Redis) Del(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

// HashGet from a key
func (r *Redis) HashGet(ctx context.Context, hk, key string) (*gvar.Var, error) {
	result, err := r.client.HGet(ctx, hk, key).Result()
	if err != nil {
		return nil, err
	}
	return g.NewVar(result), nil
}

func (r *Redis) HashSet(ctx context.Context, key string, fields map[string]interface{}) (int64, error) {
	var s []interface{}
	for k, v := range fields {
		s = append(s, k, v)
	}
	v, err := r.client.HSet(ctx, key, s...).Result()
	return v, err
}

func (r *Redis) HashMSet(ctx context.Context, key string, fields map[string]interface{}) error {
	var s []interface{}
	for k, v := range fields {
		s = append(s, k, v)
	}
	_, err := r.client.HMSet(ctx, key, s...).Result()
	return err
}

func (r *Redis) HashMGet(ctx context.Context, key string, fields ...string) (gvar.Vars, error) {
	var vars gvar.Vars
	v, err := r.client.HMGet(ctx, key, fields...).Result()
	err = gconv.Structs(&v, &vars)
	if err != nil {
		return nil, err
	}
	return vars, err
}

func (r *Redis) HashVals(ctx context.Context, key string) (gvar.Vars, error) {
	var vars gvar.Vars
	v, err := r.client.HVals(ctx, key).Result()
	err = gconv.Structs(&v, &vars)
	if err != nil {
		return nil, err
	}
	return vars, err
}

func (r *Redis) HashLen(ctx context.Context, key string) (int64, error) {
	v, err := r.client.HLen(ctx, key).Result()
	return v, err
}

func (r *Redis) HashGetAll(ctx context.Context, key string) (*gvar.Var, error) {
	v, err := r.client.HGetAll(ctx, key).Result()
	return g.NewVar(v), err
}

// HashDel delete key in specify redis's hashtable
func (r *Redis) HashDel(ctx context.Context, hk, key string) error {
	return r.client.HDel(ctx, hk, key).Err()
}

func (r *Redis) ListLPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	v, err := r.client.LPush(ctx, key, values).Result()
	return v, err
}

func (r *Redis) ListRange(ctx context.Context, key string, start, stop int64) (gvar.Vars, error) {
	var vars gvar.Vars
	v, err := r.client.LRange(ctx, key, start, stop).Result()
	err = gconv.Structs(&v, &vars)
	if err != nil {
		return nil, err
	}
	return vars, err
}

func (r *Redis) ListRPop(ctx context.Context, key string, count ...int) (*gvar.Var, error) {
	if len(count) > 0 {
		v, err := r.client.RPopCount(ctx, key, count[0]).Result()
		return gvar.New(v), err
	}
	v, err := r.client.RPop(ctx, key).Result()
	return gvar.New(v), err
}

func (r *Redis) Increase(ctx context.Context, key string) (int64, error) {
	return r.client.Incr(ctx, key).Result()
}

func (r *Redis) Decrease(ctx context.Context, key string) (int64, error) {
	return r.client.Decr(ctx, key).Result()
}

// Expire Set ttl
func (r *Redis) Expire(ctx context.Context, key string, dur time.Duration) error {
	return r.client.Expire(ctx, key, dur).Err()
}

// GetClient 暴露原生client
func (r *Redis) GetClient() *redis.Client {
	return r.client
}

```
`sdk/config/README.md`:

```md
# sdk/config 指南

## 生命周期与启动器 Bootstrap
- Before/Process/Runner/After 四阶段
- 统一信号处理：SIGINT/SIGTERM 退出，SIGHUP 触发热重载
- 扩展：
  - Watchers(…): 注册外部配置变更监听
  - OnReload(…): 重载完成后的横切钩子
  - EnableAutoReloadCapabilities(): 自动对实现能力接口的对象执行ApplyConfig→Reload
  - EnableReloadDebounce(d): 重载去抖，合并高频事件
  - WithReloadBuffer(n): 调整重载事件缓冲

## 能力对象接口（可选实现）
- ApplyConfig(cfg interface{}) error：接收最新配置（由 Provider 提供）
- Reload(ctx context.Context) error：基于已应用的配置热重载
- 建议顺序：先 ApplyConfig → 后 Reload

## 能力注册中心（插件）
- 通过 `WithAbilityRegistry(view)` 注入能力注册视图（包含 Get/List）。
- 重载时会对插件执行 ApplyConfig → Reload。
- 热插拔：
  - Load(name) 优先调用插件 `Start(ctx)`（若实现），否则执行自定义 Loader。
  - Unload(name) 优先调用插件 `Stop(ctx)`（若实现），否则执行自定义 Unloader。

## 配置提供器与监听器
- WithConfigProvider(fn)：提供最新配置（任意结构，常为 map[string]any / struct）。
- Watchers(fn)：外部监听器检测到配置变更后调用 onChange()，统一通过 handleReload→worker 串行与去抖处理。

## Consul KV Bridge（示例，无外部依赖）
文件：`consul_kv_bridge.go`
- NewConsulKVBridge(addr, key, token, wait)
  - 基于 HTTP 阻塞查询监听 KV 变化
  - 支持 Value 为 base64 或明文 JSON，解析为 `map[string]any`
- Provider(ctx)：返回最新配置
- Watcher(ctx,onChange)：检测变更后调用 onChange

### Consul 接线示例
```go
ctx := context.Background()

b := config.NewBootstrap(ctx, myRuntime).
    EnableAutoReloadCapabilities().
    EnableReloadDebounce(200*time.Millisecond)

br := config.NewConsulKVBridge(
    "http://127.0.0.1:8500",
    "config/app.json",
    "",                 // token 可为空
    60*time.Second,      // 阻塞等待
)

b.WithConfigProvider(br.Provider).
  Watchers(br.Watcher)

b.OnReload(func(ctx context.Context, app app.IRuntime) error {
    // 横切逻辑：例如刷新路由/统计/缓存镜像等
    return nil
})

if err := b.Run(); err != nil { panic(err) }
```

### 能力对象实现示例
```go
type MyCap struct {
    cfg map[string]any
}

func (c *MyCap) ApplyConfig(cfg interface{}) error {
    if m, ok := cfg.(map[string]any); ok {
        c.cfg = m
    }
    return nil
}

func (c *MyCap) Reload(ctx context.Context) error {
    // 根据 c.cfg 重建连接池/更新路由/刷新策略等
    return nil
}
```

## 测试
- `bootstrap_reload_test.go`：watcher/SIGHUP重载
- `bootstrap_apply_reload_test.go`：ApplyConfig→Reload 链路
- `bootstrap_debounce_test.go`：去抖合并
- `bootstrap_ability_registry_test.go`：AbilityRegistry 插件 Start/Stop/ApplyConfig/Reload
- `consul_kv_bridge_test.go`：base64/明文 JSON 解析

## 建议
- Provider 返回带版本号/校验和的配置，processReload 做版本去重。
- 批量 Apply 成功后再统一 Reload，必要时设计回滚策略。
- 为重载流程与能力重载加埋点与日志，便于观测与告警。

## 最小可运行示例 main.go
```go
package main

import (
	"context"
	"time"

	cfg "github.com/jxo-me/plus-core/sdk/v2/config"
)

type myRuntime struct{}

func main() {
	ctx := context.Background()
	b := cfg.NewBootstrap(ctx, &myRuntime{}).
		EnableAutoReloadCapabilities().
		EnableReloadDebounce(200 * time.Millisecond)

	br := cfg.NewConsulKVBridge(
		"http://127.0.0.1:8500",
		"config/app.json",
		"",                // 可填token
		60*time.Second,
	)

	b.WithConfigProvider(br.Provider).
		Watchers(br.Watcher).
		OnReload(func(ctx context.Context, _ any) error {
			// 可增加横切逻辑，如刷新路由
			return nil
		})

	if err := b.Run(); err != nil { panic(err) }
}

## Consul / etcd 配置规范说明
- KV 建议：以 JSON 文本存储整体配置（或分模块JSON），示例：
  - key: `config/app.json`
  - value(JSON): `{"db":{"dsn":"..."},"cache":{"ttl":60}}`
- Consul：
  - Bridge 已支持 Value base64 和明文 JSON 两种形式。
  - 建议开启 ACL 使用 token；可配合 Namespace/Partition 按环境区隔。
- etcd：
  - 推荐将 etcd watcher 以与 Consul Bridge 类似方式实现：阻塞 watch + Provider 返回最新合并配置。
  - 将多 key 合并为一份配置对象（如以前缀聚合），在 Provider 中统一返回。
- 版本与幂等：
  - 建议在 JSON 中加入 `version` 或 `checksum` 字段，`WithConfigProvider` 返回后在 `processReload()` 做版本去重。
- 安全与审计：
  - 配置敏感字段建议加密存储（KMS/密钥服务），在 Provider 解密后再下发给能力层。
- 变更流程：
  - KV 更新 → Watcher onChange → Bootstrap 重载队列（去抖合并）→ ApplyConfig → Reload → OnReload 横切。

```
`sdk/config/bootstrap.go`:

```go
package config

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gogf/gf/v2/os/glog"
	"github.com/mkrss/plus-core/core/v2/app"
	"github.com/mkrss/plus-core/core/v2/boot"
)

// runnerWg 用于等待所有异步 Runner 执行完成
var runnerWg sync.WaitGroup

// Bootstrap 是启动器核心结构，负责统一管理应用生命周期的各个阶段(支持更自动与高级扩展)
type Bootstrap struct {
	ctx    context.Context    // 生命周期上下文
	cancel context.CancelFunc // 主动取消上下文的函数
	app    app.IRuntime       // 应用运行时接口，提供模块依赖、全局注入等能力

	before []boot.BootFunc   // 启动前执行的准备逻辑（如日志配置、配置加载）
	boots  []boot.Initialize // 启动阶段初始化的模块（如数据库、缓存、服务注册）
	runs   []boot.BootFunc   // 启动后的主运行逻辑（通常为阻塞服务）
	after  []boot.BootFunc   // 程序结束时的清理逻辑（如释放连接、同步日志等）

	runnerErrorPolicy string                        // Runner error 策略："exit"/"ignore"/"restart"
	healthChecks      []func(context.Context) error // 健康检查钩子
	sigReload         chan os.Signal                // 支持 SIGHUP 动态 reload

	// 配置变更监听器，触发时进行reload
	watchers []func(ctx context.Context, onChange func()) error
	// reload 钩子：配置或信号触发后的重载回调
	reload []boot.BootFunc
	// 热插拔：动态加载/卸载服务的回调集合
	loaders   map[string]boot.BootFunc
	unloaders map[string]boot.BootFunc

	// 是否自动对各能力Registry中实现Reloadable的对象执行Reload
	autoReloadCaps bool
	// 可选：提供最新配置的提供器，供能力在重载前应用配置
	configProvider func(ctx context.Context) interface{}

	// 重载事件通道与控制
	reloadChan     chan struct{}
	reloadDebounce time.Duration
	reloadMu       sync.Mutex

	// 可选：能力插件注册中心（通过视图接口避免强耦合）
	abilityReg AbilityRegistryView
}

// 能力注册中心简化视图接口
// 仅用于获取与遍历插件对象

type AbilityRegistryView interface {
	Get(name string) (interface{}, bool)
	List() []string
}

// 本地断言接口，避免跨模块强依赖
// 任何实现 Reload(context.Context) error 的对象都将被自动重载

type capabilityReloadable interface {
	Reload(ctx context.Context) error
}

// 本地断言接口：实现 ApplyConfig(any) error 的对象会先应用配置

type capabilityConfigurable interface {
	ApplyConfig(cfg interface{}) error
}

// NewBootstrap 创建并初始化一个 Bootstrap 启动器实例
func NewBootstrap(ctx context.Context, app app.IRuntime) *Bootstrap {
	c, cancel := context.WithCancel(ctx)
	return &Bootstrap{
		ctx:        c,
		cancel:     cancel,
		app:        app,
		sigReload:  make(chan os.Signal, 1),
		loaders:    make(map[string]boot.BootFunc),
		unloaders:  make(map[string]boot.BootFunc),
		reloadChan: make(chan struct{}, 16),
	}
}

// 可选增强配置
func (b *Bootstrap) WithRunnerErrorPolicy(policy string) *Bootstrap {
	b.runnerErrorPolicy = policy
	return b
}

func (b *Bootstrap) WithHealthCheck(checks ...func(context.Context) error) *Bootstrap {
	b.healthChecks = append(b.healthChecks, checks...)
	return b
}

// WithReloadBuffer 设置reload事件通道缓冲
func (b *Bootstrap) WithReloadBuffer(n int) *Bootstrap {
	if n <= 0 {
		n = 1
	}
	b.reloadChan = make(chan struct{}, n)
	return b
}

// EnableReloadDebounce 启用重载去抖（将短时间内多次变更合并为一次）
func (b *Bootstrap) EnableReloadDebounce(d time.Duration) *Bootstrap {
	b.reloadDebounce = d
	return b
}

// Watchers 注册配置变更监听器。监听器内部检测到变更后应调用 onChange()。
func (b *Bootstrap) Watchers(fns ...func(ctx context.Context, onChange func()) error) *Bootstrap {
	b.watchers = append(b.watchers, fns...)
	return b
}

// OnReload 注册重载钩子，在收到 SIGHUP 或配置变更时被执行。
func (b *Bootstrap) OnReload(fns ...boot.BootFunc) *Bootstrap {
	b.reload = append(b.reload, fns...)
	return b
}

// EnableAutoReloadCapabilities 打开自动对实现 app.Reloadable 的能力对象进行重载
func (b *Bootstrap) EnableAutoReloadCapabilities() *Bootstrap {
	b.autoReloadCaps = true
	return b
}

// WithConfigProvider 设置配置提供器；在自动能力重载时会为实现了 ApplyConfig 的能力先下发配置
func (b *Bootstrap) WithConfigProvider(provider func(ctx context.Context) interface{}) *Bootstrap {
	b.configProvider = provider
	return b
}

// WithAbilityRegistry 注入能力插件注册中心，便于在重载与热插拔时统一编排
func (b *Bootstrap) WithAbilityRegistry(ar AbilityRegistryView) *Bootstrap {
	b.abilityReg = ar
	return b
}

// RegisterLoader 注册热加载回调（按名称）。调用 Load(name) 时执行。
func (b *Bootstrap) RegisterLoader(name string, fn boot.BootFunc) *Bootstrap {
	b.loaders[name] = fn
	return b
}

// RegisterUnloader 注册热卸载回调（按名称）。调用 Unload(name) 时执行。
func (b *Bootstrap) RegisterUnloader(name string, fn boot.BootFunc) *Bootstrap {
	b.unloaders[name] = fn
	return b
}

// Load 触发指定名称的服务加载（热插拔装载）。
func (b *Bootstrap) Load(name string) error {
	if b.abilityReg != nil {
		if p, ok := b.abilityReg.Get(name); ok {
			// 插件可选实现启动接口
			if s, ok := any(p).(interface {
				Start(ctx context.Context) error
			}); ok {
				return s.Start(b.ctx)
			}
		}
	}
	if fn, ok := b.loaders[name]; ok {
		return fn(b.ctx, b.app)
	}
	return nil
}

// Unload 触发指定名称的服务卸载（热插拔卸载）。
func (b *Bootstrap) Unload(name string) error {
	if b.abilityReg != nil {
		if p, ok := b.abilityReg.Get(name); ok {
			// 插件可选实现停止接口
			if s, ok := any(p).(interface {
				Stop(ctx context.Context) error
			}); ok {
				return s.Stop(b.ctx)
			}
		}
	}
	if fn, ok := b.unloaders[name]; ok {
		return fn(b.ctx, b.app)
	}
	return nil
}

// Before 设置启动前执行的 BootFunc 阶段，通常用于加载配置、日志等
func (b *Bootstrap) Before(fns ...boot.BootFunc) boot.IBootstrap {
	b.before = fns
	return b
}

// Process 设置模块初始化阶段（可用于注册服务、连接数据库等）
func (b *Bootstrap) Process(boots ...boot.Initialize) boot.IBootstrap {
	b.boots = boots
	return b
}

// Runner 设置主运行逻辑（如监听 HTTP 服务、消费者、计划任务等）
func (b *Bootstrap) Runner(fns ...boot.BootFunc) boot.IBootstrap {
	b.runs = fns
	return b
}

// After 设置关闭前的清理逻辑（如关闭连接、日志收尾等）
func (b *Bootstrap) After(fns ...boot.BootFunc) boot.IBootstrap {
	b.after = fns
	return b
}

// Run 启动并管理完整应用生命周期：准备、初始化、运行、等待、清理
func (b *Bootstrap) Run() error {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	defer signal.Stop(sigChan)

	if err := b.startup(); err != nil {
		return err
	}
	// startup后阶段健康检查
	for _, f := range b.healthChecks {
		if err := f(b.ctx); err != nil {
			return errors.New("healthcheck failed: " + err.Error())
		}
	}
	done := false
	for !done {
		select {
		case sig := <-sigChan:
			switch sig {
			case syscall.SIGHUP:
				go b.handleReload()
				continue // reload不退出
			case syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM:
				glog.Infof(b.ctx, "Received exit signal: %v", sig)
				b.cancel()
				done = true
			}
		case <-b.ctx.Done():
			glog.Info(b.ctx, "Context canceled")
			done = true
		}
	}

	b.waitForRunners()
	return b.cleanup()
}

// handleReload 作为唯一编排入口：仅推送事件到重载通道，由worker去抖与串行执行
func (b *Bootstrap) handleReload() {
	select {
	case b.reloadChan <- struct{}{}:
	default:
		// 通道已满，丢弃多余事件，等待worker合并
	}
}

// processReload 串行执行实际重载：ApplyConfig -> Reload -> OnReload
func (b *Bootstrap) processReload() {
	b.reloadMu.Lock()
	defer b.reloadMu.Unlock()
	glog.Info(b.ctx, "processing reload...")
	if b.autoReloadCaps {
		b.reloadCapabilities()
		b.reloadPlugins()
	}
	_ = b.execPhase("reload", b.reload)
}

// reloaderWorker 消费重载事件，带去抖合并
func (b *Bootstrap) reloaderWorker() {
	defer func() {
		if r := recover(); r != nil {
			glog.Errorf(b.ctx, "reloaderWorker panic: %v", r)
		}
	}()
	for {
		select {
		case <-b.ctx.Done():
			return
		case <-b.reloadChan:
			// 去抖窗口
			if b.reloadDebounce > 0 {
				t := time.NewTimer(b.reloadDebounce)
				debouncing := true
				for debouncing {
					select {
					case <-b.ctx.Done():
						if !t.Stop() {
							<-t.C
						}
						return
					case <-b.reloadChan:
						// 吸收更多事件直至定时器到期
					case <-t.C:
						debouncing = false
					}
				}
			}
			b.processReload()
		}
	}
}

// reloadCapabilities 遍历已注册的能力对象，对实现 app.Reloadable 的执行 Reload
func (b *Bootstrap) reloadCapabilities() {
	defer func() {
		if r := recover(); r != nil {
			glog.Errorf(b.ctx, "reloadCapabilities panic: %v", r)
		}
	}()
	apply := func(v interface{}) {
		if b.configProvider != nil {
			if c, ok := v.(capabilityConfigurable); ok {
				_ = c.ApplyConfig(b.configProvider(b.ctx))
			}
		}
		if r, ok := v.(capabilityReloadable); ok {
			_ = r.Reload(b.ctx)
		}
	}
	// cache
	for _, v := range b.app.CacheRegistry().GetAll() {
		apply(v)
	}
	// queue
	for _, v := range b.app.QueueRegistry().GetAll() {
		apply(v)
	}
	// task service
	for _, v := range b.app.TaskRegister().GetAll() {
		apply(v)
	}
	// memory task service
	for _, v := range b.app.MemoryTaskRegister().GetAll() {
		apply(v)
	}
	// jwt
	for _, v := range b.app.JwtRegister().GetAll() {
		apply(v)
	}
	// verifier
	for _, v := range b.app.VerifyRegistry().GetAll() {
		apply(v)
	}
}

// reloadPlugins 针对AbilityRegistry内的插件执行 ApplyConfig 与 Reload
func (b *Bootstrap) reloadPlugins() {
	if b.abilityReg == nil {
		return
	}
	apply := func(v interface{}) {
		if b.configProvider != nil {
			if c, ok := v.(capabilityConfigurable); ok {
				_ = c.ApplyConfig(b.configProvider(b.ctx))
			}
		}
		if r, ok := v.(capabilityReloadable); ok {
			_ = r.Reload(b.ctx)
		}
	}
	for _, name := range b.abilityReg.List() {
		if v, ok := b.abilityReg.Get(name); ok {
			apply(v)
		}
	}
}

// startup 执行 Before、Init、Run 阶段
func (b *Bootstrap) startup() error {
	if err := b.execPhase("before", b.before); err != nil {
		return err
	}
	if err := b.initModules(); err != nil {
		return err
	}
	// 启动重载worker
	runnerWg.Add(1)
	go func() {
		defer runnerWg.Done()
		b.reloaderWorker()
	}()
	b.runRunners()
	b.runWatchers()
	return nil
}

// initModules 执行所有模块的初始化逻辑（Process）
func (b *Bootstrap) initModules() error {
	for _, mod := range b.boots {
		if err := mod.Init(b.ctx, b.app); err != nil {
			glog.Errorf(b.ctx, "Init module [%s] failed: %v", mod.String(), err)
			return err
		}
	}
	return nil
}

// runRunners 启动所有注册的 Runner 函数（通常为异步阻塞服务）
func (b *Bootstrap) runRunners() {
	for i, fn := range b.runs {
		runnerWg.Add(1)
		go func(i int, f boot.BootFunc) {
			defer runnerWg.Done()
			defer func() {
				if r := recover(); r != nil {
					glog.Errorf(b.ctx, "Runner #%d panic: %v", i, r)
					if b.runnerErrorPolicy == "restart" {
						glog.Warningf(b.ctx, "Restarting runner #%d ...", i)
						go b.restartRunner(i, f, 1)
						return
					}
					if b.runnerErrorPolicy != "ignore" {
						b.cancel()
					}
				}
			}()
			if err := f(b.ctx, b.app); err != nil {
				glog.Errorf(b.ctx, "Runner #%d error: %v", i, err)
				if b.runnerErrorPolicy == "restart" {
					glog.Warningf(b.ctx, "Restarting runner #%d ...", i)
					go b.restartRunner(i, f, 1)
					return
				}
				if b.runnerErrorPolicy != "ignore" {
					b.cancel()
				}
			}
		}(i, fn)
	}
}

// restartRunner 支持Runner崩溃时自动重启，带指数退避
func (b *Bootstrap) restartRunner(i int, f boot.BootFunc, times int) {
	glog.Warningf(b.ctx, "Restarting #%d attempt %d", i, times)
	d := time.Duration(times*times) * time.Second
	time.Sleep(d)
	runnerWg.Add(1)
	go func() {
		defer runnerWg.Done()
		if err := f(b.ctx, b.app); err != nil && times < 5 {
			b.restartRunner(i, f, times+1)
		}
	}()
}

// waitForRunners 等待所有 Runner 正常退出
func (b *Bootstrap) waitForRunners() {
	glog.Info(b.ctx, "waitForRunners...")
	runnerWg.Wait()
}

// cleanup 执行 After 阶段的清理逻辑
func (b *Bootstrap) cleanup() error {
	return b.execPhase("after", b.after)
}

// execPhase 用于统一执行指定阶段的 BootFunc 列表，并添加统一日志
func (b *Bootstrap) execPhase(name string, fns []boot.BootFunc) error {
	glog.Info(b.ctx, "cleanup...")
	for i, fn := range fns {
		glog.Infof(b.ctx, "[%s #%d] execPhase...\n", name, i)
		if err := fn(b.ctx, b.app); err != nil {
			glog.Errorf(b.ctx, "[%s #%d] failed: %v", name, i, err)
			return err
		}
	}
	return nil
}

// 启动配置变更监听器
func (b *Bootstrap) runWatchers() {
	for i, w := range b.watchers {
		runnerWg.Add(1)
		go func(i int, wf func(ctx context.Context, onChange func()) error) {
			defer runnerWg.Done()
			onChange := func() {
				glog.Infof(b.ctx, "config changed by watcher #%d, triggering reload", i)
				b.handleReload()
			}
			// 忽略 watcher 错误，仅记录
			_ = wf(b.ctx, onChange)
		}(i, w)
	}
}

```
`sdk/config/bootstrap_ability_registry_test.go`:

```go
package config

import (
	"context"
	"testing"
	"time"
)

type arView struct{ m map[string]interface{} }

func (a *arView) Get(name string) (interface{}, bool) { v, ok := a.m[name]; return v, ok }
func (a *arView) List() []string {
	ks := make([]string, 0, len(a.m))
	for k := range a.m {
		ks = append(ks, k)
	}
	return ks
}

type pluginX struct {
	applied  int
	reloaded int
	started  int
	stopped  int
}

func (p *pluginX) ApplyConfig(cfg interface{}) error {
	if m, ok := cfg.(map[string]any); ok {
		if v, ok := m["v"].(int); ok {
			p.applied = v
		}
	}
	return nil
}
func (p *pluginX) Reload(ctx context.Context) error { p.reloaded++; return nil }
func (p *pluginX) Start(ctx context.Context) error  { p.started++; return nil }
func (p *pluginX) Stop(ctx context.Context) error   { p.stopped++; return nil }

func TestAbilityRegistry_Integration(t *testing.T) {
	pl := &pluginX{}
	reg := &arView{m: map[string]interface{}{"svc": pl}}
	b := NewBootstrap(context.Background(), nil).WithAbilityRegistry(reg).EnableAutoReloadCapabilities().WithConfigProvider(func(ctx context.Context) interface{} { return map[string]any{"v": 7} })
	// 使用内置loader/unloader优先走AbilityRegistry的Start/Stop
	if err := b.Load("svc"); err != nil {
		t.Fatalf("load err: %v", err)
	}
	if err := b.Unload("svc"); err != nil {
		t.Fatalf("unload err: %v", err)
	}
	// 触发一次重载
	b.handleReload()
	// 等待worker处理
	time.Sleep(50 * time.Millisecond)
	if pl.applied != 7 || pl.reloaded < 1 || pl.started < 1 || pl.stopped < 1 {
		t.Fatalf("plugin not integrated: applied=%d reloaded=%d started=%d stopped=%d", pl.applied, pl.reloaded, pl.started, pl.stopped)
	}
}

```
`sdk/config/bootstrap_apply_reload_test.go`:

```go
package config

import (
	"context"
	"os"
	"syscall"
	"testing"
	"time"

	jwt "github.com/gogf/gf-jwt/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/mkrss/plus-core/core/v2/app"
	"github.com/mkrss/plus-core/core/v2/cache"
	"github.com/mkrss/plus-core/core/v2/queue"
	reg "github.com/mkrss/plus-core/core/v2/registry"
	"github.com/mkrss/plus-core/core/v2/task"
	"github.com/mkrss/plus-core/pkg/v2/security/auth"
)

type arRuntime struct {
	app.IRuntime
	c  reg.IRegistry[cache.ICache]
	q  reg.IRegistry[queue.IQueue]
	t  reg.IRegistry[task.TasksService]
	mt reg.IRegistry[task.MemoryService]
	j  reg.IRegistry[*jwt.GfJWTMiddleware]
	v  reg.IRegistry[*auth.Verifier]
}

func (a *arRuntime) CacheRegistry() reg.IRegistry[cache.ICache]            { return a.c }
func (a *arRuntime) QueueRegistry() reg.IRegistry[queue.IQueue]            { return a.q }
func (a *arRuntime) TaskRegister() reg.IRegistry[task.TasksService]        { return a.t }
func (a *arRuntime) MemoryTaskRegister() reg.IRegistry[task.MemoryService] { return a.mt }
func (a *arRuntime) JwtRegister() reg.IRegistry[*jwt.GfJWTMiddleware]      { return a.j }
func (a *arRuntime) VerifyRegistry() reg.IRegistry[*auth.Verifier]         { return a.v }

// 简单内存Registry实现

type mr[T any] struct{ m map[string]T }

func (m *mr[T]) Register(name string, v T) error {
	if m.m == nil {
		m.m = make(map[string]T)
	}
	m.m[name] = v
	return nil
}
func (m *mr[T]) Unregister(name string)        { delete(m.m, name) }
func (m *mr[T]) IsRegistered(name string) bool { _, ok := m.m[name]; return ok }
func (m *mr[T]) Get(name string) T             { return m.m[name] }
func (m *mr[T]) GetAll() map[string]T          { return m.m }

// 能力对象：实现ApplyConfig与Reload，并实现 cache.ICache 接口以便注册进 CacheRegistry

type capCache struct {
	applied  interface{}
	reloaded int
}

func (c *capCache) ApplyConfig(cfg interface{}) error { c.applied = cfg; return nil }
func (c *capCache) Reload(ctx context.Context) error  { c.reloaded++; return nil }

// 实现 cache.ICache 所有方法（空实现用于测试）
func (c *capCache) String() string                                         { return "capCache" }
func (c *capCache) Get(ctx context.Context, key string) (*gvar.Var, error) { return nil, nil }
func (c *capCache) Set(ctx context.Context, key string, val interface{}, expire int) error {
	return nil
}
func (c *capCache) Del(ctx context.Context, key string) error                      { return nil }
func (c *capCache) HashGet(ctx context.Context, hk, key string) (*gvar.Var, error) { return nil, nil }
func (c *capCache) HashDel(ctx context.Context, hk, key string) error              { return nil }
func (c *capCache) HashSet(ctx context.Context, key string, fields map[string]interface{}) (int64, error) {
	return 0, nil
}
func (c *capCache) HashVals(ctx context.Context, key string) (gvar.Vars, error)   { return nil, nil }
func (c *capCache) HashLen(ctx context.Context, key string) (int64, error)        { return 0, nil }
func (c *capCache) HashGetAll(ctx context.Context, key string) (*gvar.Var, error) { return nil, nil }
func (c *capCache) HashMSet(ctx context.Context, key string, fields map[string]interface{}) error {
	return nil
}
func (c *capCache) HashMGet(ctx context.Context, key string, fields ...string) (gvar.Vars, error) {
	return nil, nil
}
func (c *capCache) ListLPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	return 0, nil
}
func (c *capCache) ListRange(ctx context.Context, key string, start, stop int64) (gvar.Vars, error) {
	return nil, nil
}
func (c *capCache) ListRPop(ctx context.Context, key string, count ...int) (*gvar.Var, error) {
	return nil, nil
}
func (c *capCache) Increase(ctx context.Context, key string) (int64, error)         { return 0, nil }
func (c *capCache) Decrease(ctx context.Context, key string) (int64, error)         { return 0, nil }
func (c *capCache) Expire(ctx context.Context, key string, dur time.Duration) error { return nil }

func TestApplyConfigThenReload_ByWatcher(t *testing.T) {
	c := &capCache{}
	cReg := &mr[cache.ICache]{m: map[string]cache.ICache{"x": c}}
	ar := &arRuntime{c: cReg, q: &mr[queue.IQueue]{}, t: &mr[task.TasksService]{}, mt: &mr[task.MemoryService]{}, j: &mr[*jwt.GfJWTMiddleware]{}, v: &mr[*auth.Verifier]{}}
	b := NewBootstrap(context.Background(), ar).EnableAutoReloadCapabilities().WithConfigProvider(func(ctx context.Context) interface{} { return map[string]any{"k": 1} })
	b.Watchers(func(ctx context.Context, onChange func()) error {
		go func() { time.Sleep(120 * time.Millisecond); onChange() }()
		<-ctx.Done()
		return nil
	})
	b.Runner(func(ctx context.Context, a app.IRuntime) error { <-ctx.Done(); return nil })
	go func() {
		time.Sleep(240 * time.Millisecond)
		p, _ := os.FindProcess(os.Getpid())
		p.Signal(syscall.SIGTERM)
	}()
	if err := b.Run(); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if c.applied == nil {
		t.Fatal("ApplyConfig not called")
	}
	if c.reloaded < 1 {
		t.Fatal("Reload not called")
	}
}

func TestApplyConfigThenReload_BySIGHUP(t *testing.T) {
	c := &capCache{}
	cReg := &mr[cache.ICache]{m: map[string]cache.ICache{"x": c}}
	ar := &arRuntime{c: cReg, q: &mr[queue.IQueue]{}, t: &mr[task.TasksService]{}, mt: &mr[task.MemoryService]{}, j: &mr[*jwt.GfJWTMiddleware]{}, v: &mr[*auth.Verifier]{}}
	b := NewBootstrap(context.Background(), ar).EnableAutoReloadCapabilities().WithConfigProvider(func(ctx context.Context) interface{} { return map[string]any{"k": 2} })
	b.Runner(func(ctx context.Context, a app.IRuntime) error { <-ctx.Done(); return nil })
	go func() {
		time.Sleep(120 * time.Millisecond)
		p, _ := os.FindProcess(os.Getpid())
		p.Signal(syscall.SIGHUP)
		time.Sleep(120 * time.Millisecond)
		p.Signal(syscall.SIGTERM)
	}()
	if err := b.Run(); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	m, ok := c.applied.(map[string]any)
	if !ok || m["k"].(int) != 2 {
		t.Fatal("ApplyConfig value incorrect")
	}
	if c.reloaded < 1 {
		t.Fatal("Reload not called")
	}
}

```
`sdk/config/bootstrap_debounce_test.go`:

```go
package config

import (
	"context"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/mkrss/plus-core/core/v2/app"
)

type dummyApp2 struct{ app.IRuntime }

func TestReload_Debounce_MergesEvents(t *testing.T) {
	b := NewBootstrap(context.Background(), &dummyApp2{}).EnableAutoReloadCapabilities().EnableReloadDebounce(120 * time.Millisecond)
	var reloadCount int
	b.OnReload(func(ctx context.Context, a app.IRuntime) error { reloadCount++; return nil })
	b.Runner(func(ctx context.Context, a app.IRuntime) error { <-ctx.Done(); return nil })

	// 快速多次触发（小于去抖窗口）
	for i := 0; i < 10; i++ {
		b.handleReload()
	}
	// 再稍后再触发一组事件，也应合并为第二次
	go func() {
		time.Sleep(50 * time.Millisecond)
		for i := 0; i < 5; i++ {
			b.handleReload()
		}
		// 等待合并并退出
		time.Sleep(300 * time.Millisecond)
		p, _ := os.FindProcess(os.Getpid())
		p.Signal(syscall.SIGTERM)
	}()

	if err := b.Run(); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	// 预期：两批事件各合并一次，共约2次；考虑调度偶发，至少应为1次，最多不应等于10+5
	if reloadCount < 1 || reloadCount > 4 {
		t.Fatalf("debounce not effective, count=%d", reloadCount)
	}
}

```
`sdk/config/bootstrap_reload_test.go`:

```go
package config

import (
	"context"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/mkrss/plus-core/core/v2/app"
)

type dummyApp struct{ app.IRuntime }

func TestBootstrap_WatcherReload(t *testing.T) {
	b := NewBootstrap(context.Background(), &dummyApp{})
	var reloadCalled int
	b.OnReload(func(ctx context.Context, a app.IRuntime) error {
		reloadCalled++
		return nil
	})
	b.Watchers(func(ctx context.Context, onChange func()) error {
		go func() { time.Sleep(150 * time.Millisecond); onChange() }()
		<-ctx.Done()
		return nil
	})
	b.Runner(func(ctx context.Context, a app.IRuntime) error { <-ctx.Done(); return nil })
	go func() {
		time.Sleep(300 * time.Millisecond)
		p, _ := os.FindProcess(os.Getpid())
		p.Signal(syscall.SIGTERM)
	}()
	if err := b.Run(); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if reloadCalled < 1 {
		t.Fatal("reload not called by watcher")
	}
}

func TestBootstrap_SIGHUP_Reload(t *testing.T) {
	b := NewBootstrap(context.Background(), &dummyApp{})
	var reloadCalled int
	b.OnReload(func(ctx context.Context, a app.IRuntime) error { reloadCalled++; return nil })
	b.Runner(func(ctx context.Context, a app.IRuntime) error { <-ctx.Done(); return nil })
	go func() {
		time.Sleep(120 * time.Millisecond)
		p, _ := os.FindProcess(os.Getpid())
		p.Signal(syscall.SIGHUP)
		time.Sleep(120 * time.Millisecond)
		p.Signal(syscall.SIGTERM)
	}()
	if err := b.Run(); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if reloadCalled < 1 {
		t.Fatal("reload not called by SIGHUP")
	}
}

func TestBootstrap_HotPlug_LoadUnload(t *testing.T) {
	b := NewBootstrap(context.Background(), &dummyApp{})
	var loaded, unloaded bool
	b.RegisterLoader("svcA", func(ctx context.Context, a app.IRuntime) error { loaded = true; return nil })
	b.RegisterUnloader("svcA", func(ctx context.Context, a app.IRuntime) error { unloaded = true; return nil })
	b.Runner(func(ctx context.Context, a app.IRuntime) error { <-ctx.Done(); return nil })
	go func() {
		time.Sleep(100 * time.Millisecond)
		_ = b.Load("svcA")
		_ = b.Unload("svcA")
		p, _ := os.FindProcess(os.Getpid())
		time.Sleep(100 * time.Millisecond)
		p.Signal(syscall.SIGTERM)
	}()
	if err := b.Run(); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if !loaded || !unloaded {
		t.Fatalf("hot plug not executed: loaded=%v unloaded=%v", loaded, unloaded)
	}
}

```
`sdk/config/bootstrap_test.go`:

```go
package config

import (
	"context"
	"errors"
	"os"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/mkrss/plus-core/core/v2/app"
	"github.com/mkrss/plus-core/core/v2/boot"
)

// mockApp 用于模拟 IRuntime
var _ app.IRuntime = (*mockApp)(nil)

type mockApp struct{}

func (m *mockApp) ArpcServerRegistry() interface{}            { return nil }
func (m *mockApp) ArpcClientRegistry() interface{}            { return nil }
func (m *mockApp) BotRegistry() interface{}                   { return nil }
func (m *mockApp) CacheRegistry() interface{}                 { return nil }
func (m *mockApp) CasBinRegistry() interface{}                { return nil }
func (m *mockApp) ConfigRegister() interface{}                { return nil }
func (m *mockApp) CronRegistry() interface{}                  { return nil }
func (m *mockApp) GrpcRegistry() interface{}                  { return nil }
func (m *mockApp) GrpcConnRegistry() interface{}              { return nil }
func (m *mockApp) JwtRegister() interface{}                   { return nil }
func (m *mockApp) LanguageRegister() interface{}              { return nil }
func (m *mockApp) LockerRegistry() interface{}                { return nil }
func (m *mockApp) MemoryTaskRegister() interface{}            { return nil }
func (m *mockApp) MetricsRegister() interface{}               { return nil }
func (m *mockApp) MongoRegister() interface{}                 { return nil }
func (m *mockApp) QueueRegistry() interface{}                 { return nil }
func (m *mockApp) RabbitTaskRegister() interface{}            { return nil }
func (m *mockApp) RocketTaskRegister() interface{}            { return nil }
func (m *mockApp) RiakRegister() interface{}                  { return nil }
func (m *mockApp) ServerRegistry() interface{}                { return nil }
func (m *mockApp) SenderRegistry() interface{}                { return nil }
func (m *mockApp) StateRegistry() interface{}                 { return nil }
func (m *mockApp) TaskRegister() interface{}                  { return nil }
func (m *mockApp) TusUploaderRegister() interface{}           { return nil }
func (m *mockApp) WebSocketRegister() interface{}             { return nil }
func (m *mockApp) Lang(context.Context, string) string        { return "" }
func (m *mockApp) Config(context.Context, string) interface{} { return nil }
func (m *mockApp) GetQueueMessage(id, routingKey string, value map[string]interface{}) (interface{}, error) {
	return nil, nil
}
func (m *mockApp) VerifyRegistry() interface{} { return nil }

// mock boots and runners
func mockInitializeOk() boot.Initialize {
	return &testInit{"ok", false}
}
func mockInitializeFail() boot.Initialize {
	return &testInit{"fail", true}
}

type testInit struct {
	name string
	fail bool
}

func (t *testInit) String() string { return t.name }
func (t *testInit) Init(context.Context, app.IRuntime) error {
	if t.fail {
		return errors.New("init fail")
	}
	return nil
}

func TestBootstrap_Lifecycle(t *testing.T) {
	var beforeCalled, afterCalled int32
	var runnerRun int32
	b := NewBootstrap(context.Background(), &mockApp{})
	b.Before(func(context.Context, app.IRuntime) error {
		atomic.AddInt32(&beforeCalled, 1)
		return nil
	}).Process(mockInitializeOk()).Runner(func(ctx context.Context, app app.IRuntime) error {
		atomic.AddInt32(&runnerRun, 1)
		return nil
	}).After(func(context.Context, app.IRuntime) error {
		atomic.AddInt32(&afterCalled, 1)
		return nil
	})

	go func() {
		// 模拟发信号退出
		time.Sleep(200 * time.Millisecond)
		p, _ := os.FindProcess(os.Getpid())
		p.Signal(syscall.SIGTERM)
	}()
	if err := b.Run(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if beforeCalled != 1 || afterCalled != 1 || runnerRun != 1 {
		t.Fatalf("phase not executed correctly: before=%d, run=%d, after=%d", beforeCalled, runnerRun, afterCalled)
	}
}

func TestBootstrap_InitFail(t *testing.T) {
	b := NewBootstrap(context.Background(), &mockApp{})
	b.Process(mockInitializeFail())
	if err := b.Run(); err == nil {
		t.Fatal("expected error on init fail")
	}
}

func TestBootstrap_HealthCheck(t *testing.T) {
	b := NewBootstrap(context.Background(), &mockApp{})
	var hcall int32
	b.Process(mockInitializeOk()).WithHealthCheck(func(ctx context.Context) error {
		atomic.AddInt32(&hcall, 1)
		return nil
	})
	go func() {
		time.Sleep(200 * time.Millisecond)
		p, _ := os.FindProcess(os.Getpid())
		p.Signal(syscall.SIGTERM)
	}()
	if err := b.Run(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hcall != 1 {
		t.Fatal("health check not called")
	}
}

func TestBootstrap_RunnerAutoRestart(t *testing.T) {
	var runCount int32
	b := NewBootstrap(context.Background(), &mockApp{}).WithRunnerErrorPolicy("restart")
	b.Runner(func(ctx context.Context, a app.IRuntime) error {
		atomic.AddInt32(&runCount, 1)
		if runCount < 2 {
			return errors.New("fail to trigger restart")
		}
		// 模拟持久阻塞
		select {
		case <-ctx.Done():
			return nil
		}
	})
	go func() {
		time.Sleep(800 * time.Millisecond)
		p, _ := os.FindProcess(os.Getpid())
		p.Signal(syscall.SIGTERM)
	}()
	if err := b.Run(); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if runCount < 2 {
		t.Fatal("restart policy not triggered")
	}
}

func TestBootstrap_HotReloadSignal(t *testing.T) {
	b := NewBootstrap(context.Background(), &mockApp{})
	b.Runner(func(ctx context.Context, a app.IRuntime) error {
		select {
		case <-ctx.Done():
			return nil
		}
	})
	go func() {
		time.Sleep(300 * time.Millisecond)
		p, _ := os.FindProcess(os.Getpid())
		p.Signal(syscall.SIGHUP)
		// 再sleep等待reload后发SIGTERM退出
		time.Sleep(200 * time.Millisecond)
		p.Signal(syscall.SIGTERM)
	}()
	if err := b.Run(); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

```
`sdk/config/common.go`:

```go
package config

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

const (
	DefaultGroupName  = "default" // Default configuration group name.
	MemoryQueueName   = "memory"
	RabbitmqQueueName = "rabbitmq"
	RocketQueueName   = "rocketmq"
)

type Tls struct {
	Cert string `yaml:"cert" json:"cert"`
	Key  string `yaml:"key" json:"key"`
	Ca   string `yaml:"ca" json:"ca"`
}

func GetTLS(c *Tls) (*tls.Config, error) {
	if c != nil && c.Cert != "" {
		// 从证书相关文件中读取和解析信息，得到证书公钥、密钥对
		cert, err := tls.LoadX509KeyPair(c.Cert, c.Key)
		if err != nil {
			fmt.Printf("tls.LoadX509KeyPair err: %v\n", err)
			return nil, err
		}
		// 创建一个新的、空的 CertPool，并尝试解析 PEM 编码的证书，解析成功会将其加到 CertPool 中
		certPool := x509.NewCertPool()
		ca, err := os.ReadFile(c.Ca)
		if err != nil {
			fmt.Printf("ioutil.ReadFile err: %v\n", err)
			return nil, err
		}

		if ok := certPool.AppendCertsFromPEM(ca); !ok {
			fmt.Println("certPool.AppendCertsFromPEM err")
			return nil, err
		}
		return &tls.Config{
			// 设置证书链，允许包含一个或多个
			Certificates: []tls.Certificate{cert},
			// 要求必须校验客户端的证书
			ClientAuth: tls.RequireAndVerifyClientCert,
			// 设置根证书的集合，校验方式使用 ClientAuth 中设定的模式
			ClientCAs: certPool,
		}, nil
	}
	return nil, nil
}

func GetQueueName(typeName, name string) string {
	return fmt.Sprintf("%s_%s", typeName, name)
}

```
`sdk/config/config.go`:

```go
package config

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/mkrss/plus-core/sdk/v2/send/telegram"
	"sync"
)

var (
	global = &Config{
		Database: make(map[string]*gdb.ConfigNode),
		Redis:    make(map[string]*RedisOptions),
		Server:   &ghttp.ServerConfig{},
		Settings: &SettingOptions{
			Queue: &QueueGroups{
				Rocketmq: make(map[string]*RocketmqOptions),
				Rabbitmq: make(map[string]*RabbitmqOptions),
			},
			Auth:        make(map[string]*JwtAuth),
			FailedLimit: make(map[string]*FailedLimitOptions),
			Uploads:     &UploadGroups{Tus: make(map[string]*TusOptions)},
			RateLimit:   &RateLimitOptions{},
		},
		Bot:      &BotGroups{},
		Telegram: &telegram.SendConf{},
	}
	globalMux sync.RWMutex
)

func Global() *Config {
	globalMux.RLock()
	defer globalMux.RUnlock()

	cfg := &Config{
		Database: make(map[string]*gdb.ConfigNode),
		Redis:    make(map[string]*RedisOptions),
		Server:   &ghttp.ServerConfig{},
		Settings: &SettingOptions{
			Queue: &QueueGroups{
				Rocketmq: make(map[string]*RocketmqOptions),
				Rabbitmq: make(map[string]*RabbitmqOptions),
			},
			Auth:        make(map[string]*JwtAuth),
			FailedLimit: make(map[string]*FailedLimitOptions),
			Uploads:     &UploadGroups{Tus: make(map[string]*TusOptions)},
			RateLimit:   &RateLimitOptions{},
		},
		Bot:      &BotGroups{},
		Telegram: &telegram.SendConf{},
	}
	*cfg = *global
	return cfg
}

func (c *Config) Load(ctx context.Context, cfg *gcfg.Config) error {
	get, err := cfg.Get(ctx, ".")
	if err != nil {
		return err
	}
	err = get.Scan(global)
	if err != nil {
		return err
	}
	return nil
}

```
`sdk/config/consul_kv_bridge.go`:

```go
package config

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ConsulKVBridge 基于HTTP的轻量KV watcher + 配置提供器（JSON）
// 用法：
//   br := NewConsulKVBridge("http://127.0.0.1:8500", "config/app.json", "", 60*time.Second)
//   b.WithConfigProvider(br.Provider).Watchers(br.Watcher)

type ConsulKVBridge struct {
	addr   string
	key    string
	token  string
	wait   time.Duration
	client *http.Client
	// 最新配置缓存（JSON -> map[string]any）
	lastCfg map[string]any
}

func NewConsulKVBridge(addr, key, token string, wait time.Duration) *ConsulKVBridge {
	if wait <= 0 {
		wait = 60 * time.Second
	}
	return &ConsulKVBridge{
		addr:   strings.TrimRight(addr, "/"),
		key:    strings.TrimLeft(key, "/"),
		token:  token,
		wait:   wait,
		client: &http.Client{Timeout: wait + 10*time.Second},
	}
}

// Provider 供 Bootstrap.WithConfigProvider 使用
func (c *ConsulKVBridge) Provider(ctx context.Context) interface{} {
	return c.lastCfg
}

// Watcher 供 Bootstrap.Watchers 使用：监听KV变化并在变化时调用 onChange
func (c *ConsulKVBridge) Watcher(ctx context.Context, onChange func()) error {
	var lastIndex uint64
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		index, cfg, err := c.blockingGet(ctx, lastIndex)
		if err != nil {
			// 退避后重试
			time.Sleep(2 * time.Second)
			continue
		}
		if index > lastIndex {
			lastIndex = index
			c.lastCfg = cfg
			onChange()
		}
	}
}

func (c *ConsulKVBridge) blockingGet(ctx context.Context, lastIndex uint64) (uint64, map[string]any, error) {
	q := url.Values{}
	if lastIndex > 0 {
		q.Set("index", strconv.FormatUint(lastIndex, 10))
	}
	q.Set("wait", fmt.Sprintf("%ds", int(c.wait.Seconds())))
	endpoint := fmt.Sprintf("%s/v1/kv/%s?%s", c.addr, url.PathEscape(c.key), q.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, nil, err
	}
	if c.token != "" {
		req.Header.Set("X-Consul-Token", c.token)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return headerIndex(resp.Header.Get("X-Consul-Index")), nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return 0, nil, errors.New(string(b))
	}
	idx := headerIndex(resp.Header.Get("X-Consul-Index"))
	// Consul KV API返回数组，元素含Value通常为base64
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, err
	}
	// 兼容返回为数组或对象的情况
	var obj any
	if err := json.Unmarshal(b, &obj); err != nil {
		return idx, nil, nil
	}
	switch v := obj.(type) {
	case []any:
		if len(v) == 0 {
			return idx, nil, nil
		}
		m, _ := v[0].(map[string]any)
		if raw, ok := m["Value"].(string); ok && raw != "" {
			if cfg, ok := parseConsulValue(raw); ok {
				return idx, cfg, nil
			}
		}
		if val, ok := m["Value"].(map[string]any); ok {
			return idx, val, nil
		}
		return idx, nil, nil
	case map[string]any:
		return idx, map[string]any{"data": v}, nil
	default:
		return idx, nil, nil
	}
}

// parseConsulValue 同时支持base64编码或明文JSON两种形式
func parseConsulValue(raw string) (map[string]any, bool) {
	// 尝试作为base64解码
	if dec, err := base64.StdEncoding.DecodeString(raw); err == nil {
		var m map[string]any
		if json.Unmarshal(dec, &m) == nil {
			return m, true
		}
	}
	// 尝试作为JSON明文
	var mm map[string]any
	if json.Unmarshal([]byte(raw), &mm) == nil {
		return mm, true
	}
	return nil, false
}

func headerIndex(s string) uint64 {
	if s == "" {
		return 0
	}
	v, _ := strconv.ParseUint(s, 10, 64)
	return v
}

```
`sdk/config/consul_kv_bridge_test.go`:

```go
package config

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestParseConsulValue_Base64(t *testing.T) {
	m := map[string]any{"a": 1}
	b, _ := json.Marshal(m)
	raw := base64.StdEncoding.EncodeToString(b)
	got, ok := parseConsulValue(raw)
	if !ok || got["a"].(float64) != 1 {
		t.Fatalf("unexpected: %#v", got)
	}
}

func TestParseConsulValue_PlainJSON(t *testing.T) {
	raw := `{"b":2}`
	got, ok := parseConsulValue(raw)
	if !ok || got["b"].(float64) != 2 {
		t.Fatalf("unexpected: %#v", got)
	}
}

```
`sdk/config/models.go`:

```go
package config

import (
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/mkrss/plus-core/pkg/v2/security"
	"github.com/mkrss/plus-core/pkg/v2/ws"
	"github.com/mkrss/plus-core/sdk/v2/send/telegram"
	"github.com/mkrss/rabbitmq-go"
	"time"
)

type Config struct {
	Database map[string]*gdb.ConfigNode `json:"database"`
	Redis    map[string]*RedisOptions   `json:"redis"`
	Server   *ghttp.ServerConfig        `json:"server"`
	Settings *SettingOptions            `json:"settings"`
	Bot      *BotGroups                 `json:"bot,omitempty"`
	Telegram *telegram.SendConf         `json:"telegram,omitempty"`
}

type RedisOptions struct {
	gredis.Config
	// Base number of socket connections.
	// Default is 10 connections per every available CPU as reported by runtime.GOMAXPROCS.
	// If there are not enough connections in the pool, new connections will be allocated in excess of PoolSize;
	// you can limit it through MaxActiveConns
	PoolSize int ` yaml:"poolSize" json:"poolSize"`
}

type CryptoOptions struct {
	Enable    bool                      `json:"enable" yaml:"enable"`
	Algorithm string                    `json:"algorithm" yaml:"algorithm"`
	Rc4       security.Rc4CipherConfig  `json:"rc4" yaml:"rc4"`
	Rsa       security.RsaCiphersConfig `json:"rsa" yaml:"rsa"`
	Aes       security.AesCipherConfig  `json:"aes" yaml:"aes"`
}

type MetricsOptions struct {
	Enable          bool      `json:"enable" yaml:"enable"`
	Path            string    `json:"path" yaml:"path"`
	SlowTime        int32     `json:"slowTime" yaml:"slowTime"`
	RequestDuration []float64 `json:"requestDuration" yaml:"requestDuration"`
}

type JwtOptions struct {
	Secret          string `yaml:"secret" json:"secret"`
	SigningKey      string `yaml:"signingKey" json:"signing_key"`
	Timeout         int64  `yaml:"timeout" json:"timeout"`
	MaxRefresh      int64  `yaml:"maxRefresh" json:"max_refresh"`
	IdentityKey     string `yaml:"identityKey" json:"identity_key"`
	BlacklistPrefix string `yaml:"blacklistPrefix" json:"blacklistPrefix"`
}

type BotGroups struct {
	Default *TgBot `json:"default,omitempty"`
}

type TgBot struct {
	LogPath   string `json:"logPath,omitempty"`
	LogFile   string `json:"logFile,omitempty"`
	LogLevel  string `json:"logLevel,omitempty"`
	LogStdout bool   `json:"logStdout,omitempty"`
	HookUrl   string `json:"hook,omitempty"`
	Token     string `json:"token,omitempty"`
}

type SettingOptions struct {
	System      *System                        `json:"system,omitempty"`
	Queue       *QueueGroups                   `json:"queue,omitempty"`
	Uploads     *UploadGroups                  `json:"uploads,omitempty"`
	Auth        map[string]*JwtAuth            `json:"auth,omitempty"`
	Websocket   *ws.Config                     `json:"websocket,omitempty"`
	FailedLimit map[string]*FailedLimitOptions `json:"failedLimit,omitempty"`
	Metrics     *MetricsOptions                `json:"metrics,omitempty"`
	RateLimit   *RateLimitOptions              `json:"rateLimit,omitempty"`
}

type JwtAuth struct {
	Jwt *JwtOptions `json:"jwt,omitempty"`
}

type FailedLimitOptions struct {
	Limit  int64 `json:"limit,omitempty"`
	Expire int64 `json:"expire,omitempty"`
}

type QueueGroups struct {
	Memory   *MemoryOptions              `json:"memory,omitempty"`
	Rabbitmq map[string]*RabbitmqOptions `json:"rabbitmq,omitempty"`
	Rocketmq map[string]*RocketmqOptions `json:"rocketmq,omitempty"`
	Nsq      *NSQOptions                 `json:"nsq"`
}

type MemoryOptions struct {
	PoolSize uint `json:"poolSize,omitempty"`
}

type RabbitmqOptions struct {
	DSN               string           `json:"dsn,omitempty"`
	Vhost             string           `json:"vhost,omitempty"`
	ChannelMax        int64            `json:"channelMax,omitempty"`
	FrameSize         int64            `json:"frameSize,omitempty"`
	Heartbeat         int64            `json:"heartbeat,omitempty"`
	ReconnectInterval int              `json:"reconnectInterval,omitempty"`
	MaxConnections    int              `json:"maxConnections,omitempty"`
	Cfg               *rabbitmq.Config `json:"cfg" yaml:"cfg"`
	LogPath           string           `json:"logPath,omitempty"`
	LogFile           string           `json:"logFile,omitempty"`
	LogLevel          string           `json:"logLevel,omitempty"`
	LogStdout         bool             `json:"logStdout,omitempty"`
}

type RocketmqOptions struct {
	Urls []string `json:"urls,omitempty"`
	*primitive.Credentials
	LogPath   string `json:"logPath,omitempty"`
	LogFile   string `json:"logFile,omitempty"`
	LogLevel  string `json:"logLevel,omitempty"`
	LogStdout bool   `json:"logStdout,omitempty"`
}

type NSQOptions struct {
	DialTimeout time.Duration `opt:"dial_timeout" default:"1s"`

	// Deadlines for network reads and writes
	ReadTimeout  time.Duration `opt:"read_timeout" min:"100ms" max:"5m" default:"60s"`
	WriteTimeout time.Duration `opt:"write_timeout" min:"100ms" max:"5m" default:"1s"`
	// Addresses is the local address to use when dialing an nsqd.
	Addresses     []string `opt:"addresses"`
	ChannelPrefix string
}

type System struct {
	EnableCAPTCHA  bool           `json:"enableCaptcha,omitempty"`
	Logger         *SystemLogger  `json:"logger,omitempty"`
	DataPermission bool           `json:"dataPermission,omitempty"`
	Crypto         *CryptoOptions `json:"crypto,omitempty"`
}

type SystemLogger struct {
	EnabledDB bool `json:"enabledDb,omitempty"`
}

type UploadGroups struct {
	Normal *UploadOptions         `json:"normal,omitempty"`
	Tus    map[string]*TusOptions `json:"tus,omitempty"`
}

type UploadOptions struct {
	Path     string `json:"path,omitempty"`
	BasePath string `json:"basePath,omitempty"`
}

type TusOptions struct {
	Path      string `json:"path,omitempty"`
	BasePath  string `json:"basePath,omitempty"`
	LogPath   string `json:"logPath,omitempty"`
	LogFile   string `json:"logFile,omitempty"`
	LogLevel  string `json:"logLevel,omitempty"`
	LogStdout bool   `json:"logStdout,omitempty"`
}

type RateLimitOptions struct {
	Bucket int `json:"bucket" yaml:"bucket"`
	// refilled at rate “r” tokens per second.
	Limit int `json:"limit" yaml:"limit"`
	// It implements a “token bucket” of size “b”
	Burst int `json:"burst" yaml:"burst"`
	// exclude ip list
	Exclude []string `json:"exclude,omitempty" yaml:"exclude,omitempty"`
}

```
`sdk/config/parsing/cache.go`:

```go
package parsing

import (
	"github.com/gogf/gf/v2/database/gredis"
	cacheLib "github.com/mkrss/plus-core/core/v2/cache"
	redisLib "github.com/mkrss/plus-core/sdk/v2/cache/gredis"
	"github.com/mkrss/plus-core/sdk/v2/cache/memory"
	redis2 "github.com/mkrss/plus-core/sdk/v2/cache/redis"
	"github.com/mkrss/plus-core/sdk/v2/config"
	redisLib2 "github.com/redis/go-redis/v9"
)

func ParseRedisCache(cfg *config.RedisOptions) (cacheLib.ICache, error) {
	opt := redisLib2.Options{
		Network:  "tcp",
		Addr:     cfg.Address,
		Username: cfg.User,
		Password: cfg.Pass,
		DB:       cfg.Db,
	}

	return redis2.NewRedis(nil, &opt)
}

func ParseGredisCache(cfg *config.RedisOptions) (cacheLib.ICache, error) {
	redis, err := gredis.New(&cfg.Config)
	if err != nil {
		return nil, err
	}
	r, err := redisLib.NewGredis(redis)
	if err != nil {
		return nil, err
	}

	return r, nil
}

func ParseMemoryCache(cfg *config.MemoryOptions) (cacheLib.ICache, error) {
	return memory.NewMemory(), nil
}

```
`sdk/config/parsing/locker.go`:

```go
package parsing

import (
	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	lockerLib "github.com/mkrss/plus-core/core/v2/locker"
	"github.com/mkrss/plus-core/sdk/v2/config"
	redisLocker "github.com/mkrss/plus-core/sdk/v2/locker/redis"
	redisLib "github.com/redis/go-redis/v9"
)

func ParseRedisLocker(cfg *config.RedisOptions) (lockerLib.ILocker, error) {
	opt := redisLib.Options{
		Network:  "tcp",
		Addr:     cfg.Address,
		Username: cfg.User,
		Password: cfg.Pass,
		DB:       cfg.Db,
		PoolSize: cfg.PoolSize,
	}

	return redisLocker.NewRedis(redsync.New(goredis.NewPool(redisLib.NewClient(&opt)))), nil
}

```
`sdk/config/parsing/queue.go`:

```go
package parsing

import (
	"context"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	queueLib "github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/sdk/v2/config"
	"github.com/mkrss/plus-core/sdk/v2/queue/memory"
	nsq2 "github.com/mkrss/plus-core/sdk/v2/queue/nsq"
	"github.com/mkrss/plus-core/sdk/v2/queue/rabbitmq"
	"github.com/mkrss/plus-core/sdk/v2/queue/rocketmq"
	"github.com/nsqio/go-nsq"
)

func ParseRabbitMQ(ctx context.Context, cfg *config.RabbitmqOptions) (queueLib.IQueue, error) {
	logger := glog.New()
	err := logger.SetConfigWithMap(g.Map{
		"flags":  glog.F_TIME_STD | glog.F_FILE_LONG,
		"path":   cfg.LogPath,
		"file":   cfg.LogFile,
		"level":  cfg.LogLevel,
		"stdout": cfg.LogStdout,
	})

	q, err := rabbitmq.NewRabbitMQ(
		ctx,
		cfg.DSN,
		cfg.MaxConnections,
		cfg.ReconnectInterval,
		cfg.Cfg,
		logger,
	)

	return q, err
}

func ParseRocketMQ(ctx context.Context, cfg *config.RocketmqOptions) (queueLib.IQueue, error) {
	logger := glog.New()
	err := logger.SetConfigWithMap(g.Map{
		"flags":  glog.F_TIME_STD | glog.F_FILE_LONG,
		"path":   cfg.LogPath,
		"file":   cfg.LogFile,
		"level":  cfg.LogLevel,
		"stdout": cfg.LogStdout,
	})
	if err != nil {
		return nil, err
	}

	// primitive.Credentials
	if cfg.AccessKey != "" && cfg.SecretKey != "" {
		cfg.Credentials = &primitive.Credentials{
			AccessKey: cfg.AccessKey,
			SecretKey: cfg.SecretKey,
		}
	}
	q, err := rocketmq.NewRocketMQ(
		ctx,
		cfg.Urls,
		cfg.Credentials,
		logger,
	)
	if err != nil {
		return nil, err
	}

	return q, nil
}

func ParseNSQMQ(ctx context.Context, cfg *config.NSQOptions) (queueLib.IQueue, error) {
	c := &nsq.Config{}
	q, err := nsq2.NewNSQ(cfg.Addresses, c, cfg.ChannelPrefix)
	return q, err
}

func ParseMemoryMQ(ctx context.Context, cfg *config.MemoryOptions) (queueLib.IQueue, error) {
	return memory.NewMemory(cfg.PoolSize), nil
}

```
`sdk/cron/crontab.go`:

```go
package cron

import (
	"context"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/mkrss/plus-core/core/v2/cron"
)

var insCrontab = crontab{
	Jobs:    []cron.Job{},
	Cron:    gcron.New(),
	Workers: map[string]*gcron.Entry{},
}

type crontab struct {
	Jobs    []cron.Job
	Cron    *gcron.Cron
	Workers map[string]*gcron.Entry
}

func Crontab() *crontab {
	return &insCrontab
}

func (t *crontab) String() string {
	return "CrontabService"
}

func (t *crontab) GetCron() *gcron.Cron {
	return t.Cron
}

func (t *crontab) GetRawJobs() []cron.Job {
	return t.Jobs
}

func (t *crontab) GetWorkers() map[string]*gcron.Entry {
	return t.Workers
}

func (t *crontab) AddJobs(jobs ...cron.Job) cron.ICron {
	t.Jobs = jobs
	return t
}

func (t *crontab) GetJobs() []*gcron.Entry {
	return t.Cron.Entries()
}

func (t *crontab) StartJob(ctx context.Context, jobName string) bool {
	if j, ok := t.Workers[jobName]; ok {
		j.Start()
		return true
	}
	return false
}

func (t *crontab) StopJob(ctx context.Context, jobName string) bool {
	if j, ok := t.Workers[jobName]; ok {
		j.Stop()
		return true
	}
	return false
}

func (t *crontab) Start(ctx context.Context) {
	var err error
	var entry *gcron.Entry
	for _, job := range t.Jobs {
		sp := job.GetSpec()
		entry, err = t.Cron.AddSingleton(ctx, sp.Pattern, job.Handle, sp.Name)
		if err != nil {
			glog.Debug(ctx, "cron job register error:", err.Error())
			continue
		}
		t.Workers[sp.Name] = entry
	}
}

func (t *crontab) Stop(ctx context.Context) {
	for _, worker := range t.Workers {
		worker.Stop()
	}
}

```
`sdk/errors/api_error.go`:

```go
package errors

import (
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/mkrss/plus-core/sdk/v2/errors/code"
)

func New(number int, message string) error {
	return gerror.NewCodeSkip(code.New(number, message, nil), code.MaxStackDepth)
}

func WithCode(co gcode.Code) error {
	return gerror.NewCodeSkip(code.WithCode(co, co.Detail()), code.MaxStackDepth)
}

```
`sdk/errors/code/code.go`:

```go
package code

import "github.com/gogf/gf/v2/errors/gcode"

const (
	// MaxStackDepth marks the max stack depth for error back traces.
	MaxStackDepth = 1
)

var (
	CodeLimitExceed = ApiCode{code: 429, message: "service unavailable due to rate limit exceeded", detail: nil} // is service unavailable due to rate limit exceeded.
)

// New creates and returns an error code.
// Note that it returns an interface object of Code.
func New(code int, message string, detail interface{}) gcode.Code {
	return ApiCode{
		code:    code,
		message: message,
		detail:  detail,
	}
}

// WithCode creates and returns a new error code based on given Code.
// The code and message is from given `code`, but the detail if from given `detail`.
func WithCode(code gcode.Code, detail interface{}) gcode.Code {
	return ApiCode{
		code:    code.Code(),
		message: code.Message(),
		detail:  detail,
	}
}

```
`sdk/errors/code/code_api.go`:

```go
package code

import "fmt"

// ApiCode is an implementer for interface Code for internal usage only.
type ApiCode struct {
	code    int         // Error code, usually an integer.
	message string      // Brief message for this error code.
	detail  interface{} // As type of interface, it is mainly designed as an extension field for error code.
}

// Code returns the integer number of current error code.
func (c ApiCode) Code() int {
	return c.code
}

// Message returns the brief message for current error code.
func (c ApiCode) Message() string {
	return c.message
}

// Detail returns the detailed information of current error code,
// which is mainly designed as an extension field for error code.
func (c ApiCode) Detail() interface{} {
	return c.detail
}

// String returns current error code as a string.
func (c ApiCode) String() string {
	if c.detail != nil {
		return fmt.Sprintf(`%d:%s %v`, c.code, c.message, c.detail)
	}
	if c.message != "" {
		return fmt.Sprintf(`%d:%s`, c.code, c.message)
	}
	return fmt.Sprintf(`%d`, c.code)
}

```
`sdk/go.mod`:

```mod
module github.com/mkrss/plus-core/sdk/v2

go 1.27.3

replace (
	github.com/mkrss/plus-core/core/v2 => ../core
	github.com/mkrss/plus-core/pkg/v2 => ../pkg
)

require (
	github.com/apache/rocketmq-client-go/v2 v2.1.2
	github.com/casbin/casbin/v2 v2.135.0
	github.com/go-redsync/redsync/v4 v4.18.1
	github.com/gogf/gf-jwt/v2 v2.1.0
	github.com/gogf/gf/contrib/rpc/grpcx/v2 v2.10.6
	github.com/gogf/gf/v2 v2.10.6
	github.com/google/uuid v1.6.0
	github.com/json-iterator/go v1.1.12
	github.com/lesismal/arpc v1.2.18
	github.com/mkrss/gf-metrics v0.1.8
	github.com/mkrss/gfbot v0.1.21
	github.com/mkrss/plus-core/core/v2 v2.0.82
	github.com/mkrss/plus-core/pkg/v2 v2.0.92
	github.com/mkrss/rabbitmq-go v1.0.18
	github.com/nsqio/go-nsq v1.1.0
	github.com/redis/go-redis/v9 v9.24.1
	github.com/zegl/goriak/v3 v3.2.4
	go.mongodb.org/mongo-driver v1.17.10
	golang.org/x/text v0.44.0
	google.golang.org/grpc v1.85.0
)

require (
	github.com/BurntSushi/toml v1.6.0 // indirect
	github.com/basho/backoff v0.0.0-20150307023525-2ff7c4694083 // indirect
	github.com/basho/riak-go-client v0.0.0-20170327205844-5587c16e0b8b // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/bits-and-blooms/bitset v1.30.0 // indirect
	github.com/bmatcuk/doublestar/v4 v4.10.7 // indirect
	github.com/casbin/govaluate v1.10.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/clbanning/mxj/v2 v2.7.0 // indirect
	github.com/clipperhouse/displaywidth v0.11.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/emirpasic/gods v1.18.1 // indirect
	github.com/emirpasic/gods/v2 v2.0.0-alpha // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/goccy/go-json v0.12.0 // indirect
	github.com/gogf/gf/contrib/registry/file/v2 v2.10.6 // indirect
	github.com/golang-jwt/jwt/v4 v4.5.2 // indirect
	github.com/golang/mock v1.6.0 // indirect
	github.com/golang/protobuf v1.5.4 // indirect
	github.com/golang/snappy v1.0.0 // indirect
	github.com/gorilla/websocket v1.5.4-0.20240701034025-d67f41855da4 // indirect
	github.com/grokify/html-strip-tags-go v0.1.0 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/magiconair/properties v1.18.13 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mattn/go-runewidth v0.0.31 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/montanaflynn/stats v0.15.0 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/olekukonko/cat v0.0.0-20250911104152-50322a0618f6 // indirect
	github.com/olekukonko/errors v1.3.0 // indirect
	github.com/olekukonko/ll v0.1.9 // indirect
	github.com/olekukonko/tablewriter v1.1.5 // indirect
	github.com/pandatix/go-abnf v0.5.5 // indirect
	github.com/patrickmn/go-cache v2.1.0+incompatible // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/prometheus/client_golang v1.25.0 // indirect
	github.com/prometheus/client_model v0.6.3 // indirect
	github.com/prometheus/common v0.74.0 // indirect
	github.com/prometheus/procfs v0.23.0 // indirect
	github.com/rabbitmq/amqp091-go v1.17.0 // indirect
	github.com/richardlehane/mscfb v1.0.10 // indirect
	github.com/richardlehane/msoleps v1.0.6 // indirect
	github.com/sirupsen/logrus v1.10.2 // indirect
	github.com/tidwall/gjson v1.21.2 // indirect
	github.com/tidwall/match v1.2.0 // indirect
	github.com/tidwall/pretty v1.3.1 // indirect
	github.com/tiendc/go-deepcopy v1.7.2 // indirect
	github.com/xdg-go/scram v1.4.0 // indirect
	github.com/xdg-go/stringprep v1.0.5 // indirect
	github.com/xuri/efp v0.0.3-0.20260924042702-217b81952dec // indirect
	github.com/xuri/excelize/v2 v2.11.1 // indirect
	github.com/xuri/nfp v0.0.2-0.20250530014748-2ddeb826f9a9 // indirect
	github.com/youmark/pkcs8 v0.0.0-20240726163527-a2c0da244d78 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/crypto v0.60.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261202194610-22e8acf14972 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	gopkg.in/natefinch/lumberjack.v2 v2.2.1 // indirect
	stathat.com/c/consistent v1.0.0 // indirect
)

```
`sdk/locker/locker.go`:

```go
package locker

import (
	"context"
	"fmt"
	"github.com/go-redsync/redsync/v4"
	"github.com/mkrss/plus-core/core/v2/locker"
)

// NewLocker 创建对应上下文分布式锁
func NewLocker(prefix string, locker locker.ILocker) locker.ILocker {
	return &Locker{
		prefix: prefix,
		locker: locker,
	}
}

type Locker struct {
	prefix string
	locker locker.ILocker
}

func (e *Locker) String() string {
	return e.locker.String()
}

func (e *Locker) getPrefixKey(key string) string {
	return fmt.Sprintf("%s:%s", e.prefix, key)
}

// Mutex 返回分布式互斥锁对象
func (e *Locker) Mutex(ctx context.Context, key string, options ...redsync.Option) *redsync.Mutex {
	return e.locker.Mutex(ctx, e.getPrefixKey(key), options...)
}

```
`sdk/locker/redis/redis.go`:

```go
package redis

import (
	"context"
	"github.com/go-redsync/redsync/v4"
)

// NewRedis 初始化locker
func NewRedis(c *redsync.Redsync) *Redis {
	return &Redis{
		client: c,
	}
}

type Redis struct {
	client *redsync.Redsync
}

func (Redis) String() string {
	return "redis"
}

func (r *Redis) Mutex(ctx context.Context, key string, options ...redsync.Option) *redsync.Mutex {
	mutex := r.client.NewMutex(key,
		options...,
	)
	return mutex
}

```
`sdk/message/message.go`:

```go
package message

type Message struct {
	Id         string
	RoutingKey string
	Exchange   string
	Values     any
	GroupId    string
	ErrorCount uint64
}

func (m *Message) GetId() string {
	return m.Id
}

func (m *Message) GetExchange() string {
	return m.Exchange
}

func (m *Message) GetRoutingKey() string {
	return m.RoutingKey
}

func (m *Message) GetValue() any {
	return m.Values
}

func (m *Message) SetId(id string) {
	m.Id = id
}

func (m *Message) SetExchange(exchange string) {
	m.Exchange = exchange
}

func (m *Message) SetRoutingKey(routingKey string) {
	m.RoutingKey = routingKey
}

func (m *Message) SetValue(values any) {
	m.Values = values
}

func (m *Message) SetErrorIncr() {
	m.ErrorCount = m.ErrorCount + 1
}

func (m *Message) SetErrorCount(count uint64) {
	m.ErrorCount = count
}

func (m *Message) GetErrorCount() uint64 {
	return m.ErrorCount
}

```
`sdk/middleware/crypto.go`:

```go
package middleware

import (
	"bytes"
	"encoding/json"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/mkrss/plus-core/pkg/v2/response"
	"github.com/mkrss/plus-core/pkg/v2/security"
	"io"
)

var insCrypto = crypto{}

type crypto struct {
	Cipher security.Crypto
}

func Crypto(cipher security.Crypto) *crypto {
	insCrypto.Cipher = cipher
	return &insCrypto
}

// DecryptRequest 解密请求数据
func (c *crypto) DecryptRequest(r *ghttp.Request) {
	ctx := r.GetCtx()
	var (
		err error
	)
	buf, err := io.ReadAll(r.Request.Body)
	if err != nil {
		glog.Error(ctx, "Crypto io.ReadAll Request.Body err", err)
	}
	ciphertext := string(buf)
	//glog.Debug(ctx, "raw request:", ciphertext)
	decrypt, err := c.Cipher.Decrypt(ciphertext)
	if err != nil {
		glog.Errorf(ctx, "RsaDecrypt error:%v", err)
	} else {
		//glog.Debug(ctx, "request Decrypt:", decrypt)
		r.Request.Body = io.NopCloser(bytes.NewReader(decrypt))
		r.Request.ContentLength = int64(len(decrypt))
	}
}

// EncryptResponse 加密响应数据
func (c *crypto) EncryptResponse(r *ghttp.Request) {
	ctx := r.GetCtx()
	bf := r.Response.Buffer()
	//glog.Debug(ctx, "raw Response body:", bf)
	// decode json response
	res := response.JsonRes{}
	err := json.Unmarshal(bf, &res)
	if err != nil {
		glog.Errorf(ctx, `json Unmarshal error: %+v`, err)
	}
	str := gconv.String(res.Data)
	encryptData, err := c.Cipher.Encrypt(str)
	if err != nil {
		glog.Warningf(ctx, `RsaEncrypt error: %+v`, err)
	} else {
		res.Data = encryptData
		//glog.Debug(ctx, "aes.Encrypt Response body:", encryptData)
	}
	// Override response body
	r.Response.SetBuffer([]byte(gconv.String(res)))
}

```
`sdk/middleware/language.go`:

```go
package middleware

import (
	"context"
	"github.com/gogf/gf/v2/i18n/gi18n"
	"github.com/gogf/gf/v2/net/ghttp"
	"golang.org/x/text/language"
)

// Language Set language I18n.
func Language(r *ghttp.Request) {
	ctx := r.GetCtx()
	lang := r.Get("lang").String()
	if lang == "" {
		lang = r.Get("language").String()
	}
	ctx = WithLanguage(ctx, lang, r)
	r.SetCtx(ctx)
	r.Middleware.Next()
}

func WithLanguage(ctx context.Context, lang string, r *ghttp.Request) context.Context {
	var preferred []language.Tag
	var err error
	// 语言
	if lang != "" {
		preferred, _, err = language.ParseAcceptLanguage(lang)
		if err != nil {
			// log err
			lang = "en"
		}
	}
	if preferred == nil && r != nil {
		preferred, _, err = language.ParseAcceptLanguage(r.GetHeader("Accept-Language"))
		if err != nil {
			// log err
			lang = "en"
		}
	}
	matcher := language.NewMatcher([]language.Tag{
		language.English,           // 英语
		language.Chinese,           // 中文
		language.SimplifiedChinese, // 简体中文
		language.Malay,             // 马来西亚语 Malay
	})
	code, _, _ := matcher.Match(preferred...)
	base, _ := code.Base()
	lang = base.String()
	ctx = gi18n.WithLanguage(ctx, lang)
	return ctx
}

```
`sdk/middleware/ratelimit.go`:

```go
package middleware

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/mkrss/plus-core/pkg/v2/ratelimit/ip"
	"github.com/mkrss/plus-core/pkg/v2/response"
	"github.com/mkrss/plus-core/sdk/v2/errors/code"
)

func IpRateLimit(opts ...ip.Option) ghttp.HandlerFunc {
	rateLimit := ip.NewRateLimiter(opts...)
	return func(r *ghttp.Request) {
		// r.RemoteAddr 127.0.0.1:53274 r.GetClientIp 127.0.0.1
		var clientIp = r.GetClientIp()
		for _, excludeIp := range rateLimit.GetExcludes() {
			if clientIp == excludeIp {
				r.Middleware.Next()
				return
			}
		}

		limiter := rateLimit.Get(clientIp)
		if !limiter.Allow() {
			// rejected
			e := code.CodeLimitExceed
			r.Response.Status = e.Code()
			r.Response.WriteJsonExit(response.JsonRes{Code: e.Code(), Message: e.Message(), Data: g.Map{}})
		}
		// allowed
		r.Middleware.Next()
	}
}

```
`sdk/middleware/response.go`:

```go
package middleware

import (
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/mkrss/plus-core/pkg/v2/response"
	"net/http"
)

// Response is the default middleware handling handler response object and its error.
func Response(r *ghttp.Request) {
	r.Middleware.Next()
	//glog.Warning(r.GetCtx(), "Response start ......")
	// There's custom buffer content, it then exits current handler.
	if r.Response.BufferLength() > 0 {
		return
	}
	var (
		msg  string
		err  = r.GetError()
		res  = r.GetHandlerResponse()
		code = gerror.Code(err)
	)
	if err != nil {
		code = gerror.Code(err)
		if code == gcode.CodeNil {
			code = gcode.CodeInternalError
		}
		response.JsonExit(r, code.Code(), err.Error())
	} else if r.Response.Status > 0 && r.Response.Status != http.StatusOK {
		msg = http.StatusText(r.Response.Status)
		switch r.Response.Status {
		case http.StatusNotFound:
			code = gcode.CodeNotFound
		case http.StatusForbidden:
			code = gcode.CodeNotAuthorized
		default:
			code = gcode.CodeUnknown
		}
	} else {
		code = gcode.CodeOK
		msg = "ok"
	}
	//glog.Warning(r.GetCtx(), "Response end ......")
	response.JsonExit(r, code.Code(), msg, res)
}

```
`sdk/queue/memory/memory.go`:

```go
package memory

import (
	"context"
	"github.com/google/uuid"
	messageLib "github.com/mkrss/plus-core/core/v2/message"
	queueLib "github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/sdk/v2/message"
	"sync"
)

type queue chan messageLib.IMessage

// NewMemory 内存模式
func NewMemory(poolNum uint) *Memory {
	return &Memory{
		queue:   new(sync.Map),
		PoolNum: poolNum,
	}
}

type Memory struct {
	queue   *sync.Map
	wait    sync.WaitGroup
	mutex   sync.RWMutex
	PoolNum uint
}

func (*Memory) String() string {
	return "memory"
}

func (m *Memory) makeQueue() queue {
	if m.PoolNum <= 0 {
		return make(queue)
	}
	return make(queue, m.PoolNum)
}

// Publish 消息入生产者
func (m *Memory) Publish(ctx context.Context, msg messageLib.IMessage, optionFuncs ...func(*queueLib.PublishOptions)) error {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	memoryMessage := new(message.Message)
	memoryMessage.SetId(msg.GetId())
	memoryMessage.SetRoutingKey(msg.GetRoutingKey())
	memoryMessage.SetValue(msg.GetValue())
	v, ok := m.queue.Load(msg.GetRoutingKey())

	// TODO: 错误超出5次将放弃
	if !ok && memoryMessage.GetErrorCount() < 5 {
		v = m.makeQueue()
		m.queue.Store(msg.GetRoutingKey(), v)
		memoryMessage.SetErrorIncr()
	}

	var q queue
	switch v.(type) {
	case queue:
		q = v.(queue)
	default:
		q = m.makeQueue()
		m.queue.Store(msg.GetRoutingKey(), q)
	}
	go func(gm messageLib.IMessage, gq queue) {
		gm.SetId(uuid.New().String())
		gq <- gm
	}(memoryMessage, q)
	return nil
}

// Consumer 监听消费者
func (m *Memory) Consumer(ctx context.Context, name string, f queueLib.ConsumerFunc, optionFuncs ...func(*queueLib.ConsumeOptions)) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	v, ok := m.queue.Load(name)
	if !ok {
		v = m.makeQueue()
		m.queue.Store(name, v)
	}
	var q queue
	switch v.(type) {
	case queue:
		q = v.(queue)
	default:
		q = m.makeQueue()
		m.queue.Store(name, q)
	}
	go func(out queue, gf queueLib.ConsumerFunc) {
		var err error
		for iMessage := range q {
			err = gf(ctx, nil, iMessage)
			if err != nil {
				out <- iMessage
				err = nil
			}
		}
	}(q, f)
}

func (m *Memory) RpcRequest(ctx context.Context, key string, data []byte, optionFuncs ...func(*queueLib.ClientOptions)) ([]byte, error) {
	return nil, nil
}

func (m *Memory) Run(ctx context.Context) {
	m.wait.Add(1)
	m.wait.Wait()
}

func (m *Memory) Shutdown(ctx context.Context) {
	m.wait.Done()
}

```
`sdk/queue/memory/memory_test.go`:

```go
package memory

import (
	"context"
	"fmt"
	messageLib "github.com/mkrss/plus-core/core/v2/message"
	queueLib "github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/sdk/v2/message"
	"io"
	"log"
	"sync"
	"testing"
	"time"
)

func TestMemory_Publish(t *testing.T) {
	type fields struct {
		items *sync.Map
		queue *sync.Map
		wait  sync.WaitGroup
		mutex sync.RWMutex
	}
	type args struct {
		name    string
		message messageLib.IMessage
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			"test01",
			fields{},
			args{
				name: "test",
				message: &message.Message{
					Id:         "",
					RoutingKey: "test",
					Values: map[string]interface{}{
						"key": "value",
					},
				},
			},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			m := NewMemory(100)
			if err := m.Publish(ctx, tt.args.message); (err != nil) != tt.wantErr {
				t.Errorf("Append() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMemory_Consumer(t *testing.T) {
	log.SetFlags(19)
	type fields struct {
		items *sync.Map
		queue *sync.Map
		wait  sync.WaitGroup
		mutex sync.RWMutex
	}
	type args struct {
		name string
		f    queueLib.ConsumerFunc
	}
	tests := []struct {
		name   string
		fields fields
		args   args
	}{
		{
			"test01",
			fields{},
			args{
				name: "test",
				f: func(ctx context.Context, rw io.Writer, msg messageLib.IMessage) error {
					fmt.Println(msg.GetValue())
					return nil
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewMemory(100)
			ctx := context.Background()
			m.Consumer(ctx, tt.name, tt.args.f)
			if err := m.Publish(ctx, &message.Message{
				Id:         "",
				RoutingKey: "test",
				Values: map[string]interface{}{
					"key": "value",
				}}); err != nil {
				t.Error(err)
				return
			}
			go func() {
				m.Run(ctx)
			}()
			time.Sleep(3 * time.Second)
			m.Shutdown(ctx)
		})
	}
}

```
`sdk/queue/nsq/nsq.go`:

```go
package nsq

import (
	"context"
	json "github.com/json-iterator/go"
	messageLib "github.com/mkrss/plus-core/core/v2/message"
	queueLib "github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/sdk/v2/message"
	"github.com/nsqio/go-nsq"
)

// NewNSQ nsq模式 只能监听一个channel
func NewNSQ(addresses []string, cfg *nsq.Config, channelPrefix string) (*NSQ, error) {
	n := &NSQ{
		addresses:     addresses,
		cfg:           cfg,
		channelPrefix: channelPrefix,
	}
	var err error
	n.producer, err = n.newProducer()
	return n, err
}

type NSQ struct {
	addresses     []string
	cfg           *nsq.Config
	producer      *nsq.Producer
	consumer      *nsq.Consumer
	channelPrefix string
}

// String 字符串类型
func (NSQ) String() string {
	return "nsq"
}

// switchAddress ⚠️生产环境至少配置三个节点
func (e *NSQ) switchAddress() {
	if len(e.addresses) > 1 {
		e.addresses[0], e.addresses[len(e.addresses)-1] =
			e.addresses[1],
			e.addresses[0]
	}
}

func (e *NSQ) newProducer() (*nsq.Producer, error) {
	if e.cfg == nil {
		e.cfg = nsq.NewConfig()
	}
	return nsq.NewProducer(e.addresses[0], e.cfg)
}

func (e *NSQ) newConsumer(topic string, h nsq.Handler) (err error) {
	if e.cfg == nil {
		e.cfg = nsq.NewConfig()
	}
	if e.consumer == nil {
		e.consumer, err = nsq.NewConsumer(topic, e.channelPrefix+topic, e.cfg)
		if err != nil {
			return err
		}
	}
	e.consumer.AddHandler(h)
	err = e.consumer.ConnectToNSQDs(e.addresses)

	return err
}

// Publish 消息入生产者
func (e *NSQ) Publish(ctx context.Context, message messageLib.IMessage, optionFuncs ...func(*queueLib.PublishOptions)) error {
	rb, err := json.Marshal(message.GetValue())
	if err != nil {
		return err
	}
	return e.producer.Publish(message.GetRoutingKey(), rb)
}

// Consumer 监听消费者
func (e *NSQ) Consumer(ctx context.Context, name string, f queueLib.ConsumerFunc, optionFuncs ...func(*queueLib.ConsumeOptions)) {
	h := &nsqConsumerHandler{f}
	err := e.newConsumer(name, h)
	if err != nil {
		//目前不支持动态注册
		panic(err)
	}
}

func (e *NSQ) RpcRequest(ctx context.Context, key string, data []byte, optionFuncs ...func(*queueLib.ClientOptions)) ([]byte, error) {
	return nil, nil
}

func (e *NSQ) Run(ctx context.Context) {
}

func (e *NSQ) Shutdown(ctx context.Context) {
	if e.producer != nil {
		e.producer.Stop()
	}
	if e.consumer != nil {
		e.consumer.Stop()
	}
}

type nsqConsumerHandler struct {
	f queueLib.ConsumerFunc
}

func (e nsqConsumerHandler) HandleMessage(msg *nsq.Message) error {
	m := new(message.Message)
	data := make(map[string]interface{})
	err := json.Unmarshal(msg.Body, &data)
	if err != nil {
		return err
	}
	m.SetValue(data)
	return e.f(context.Background(), nil, m)
}

```
`sdk/queue/queue.go`:

```go
package queue

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/mkrss/plus-core/core/v2/message"
	queueLib "github.com/mkrss/plus-core/core/v2/queue"
)

// NewQueue 创建对应上下文队列
func NewQueue(prefix string, queue queueLib.IQueue) queueLib.IQueue {
	return &Queue{
		prefix: prefix,
		queue:  queue,
	}
}

type Queue struct {
	prefix string
	queue  queueLib.IQueue
}

func (e *Queue) String() string {
	return e.queue.String()
}

// Consumer 注册消费者
func (e *Queue) Consumer(ctx context.Context, name string, f queueLib.ConsumerFunc, optionFuncs ...func(*queueLib.ConsumeOptions)) {
	e.queue.Consumer(ctx, name, f, optionFuncs...)
}

// Publish 数据生产者
func (e *Queue) Publish(ctx context.Context, msg message.IMessage, optionFuncs ...func(*queueLib.PublishOptions)) error {
	return e.queue.Publish(ctx, msg, optionFuncs...)
}

func (e *Queue) RpcRequest(ctx context.Context, key string, data []byte, optionFuncs ...func(*queueLib.ClientOptions)) ([]byte, error) {
	return e.queue.RpcRequest(ctx, key, data, optionFuncs...)
}

// Run 运行
func (e *Queue) Run(ctx context.Context) {
	e.queue.Run(ctx)
}

// Shutdown 停止
func (e *Queue) Shutdown(ctx context.Context) {
	if e.queue != nil {
		e.queue.Shutdown(ctx)
	}
}

func Marshal(v any) ([]byte, error) {
	bf := bytes.NewBuffer([]byte{})
	jsonEncoder := json.NewEncoder(bf)
	jsonEncoder.SetEscapeHTML(false)
	err := jsonEncoder.Encode(v)
	if err != nil {
		return nil, err
	}
	return bf.Bytes(), nil
}

```
`sdk/queue/rabbitmq/rabbitmq.go`:

```go
package rabbitmq

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	messageLib "github.com/mkrss/plus-core/core/v2/message"
	queueLib "github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/sdk/v2/message"
	"github.com/mkrss/plus-core/sdk/v2/queue"
	"github.com/mkrss/rabbitmq-go"
	"sync"
)

func NewRabbitMQ(
	ctx context.Context,
	dsn string,
	maxConnections int,
	reconnectInterval int,
	cfg *rabbitmq.Config,
	logger rabbitmq.Logger,
) (*RabbitMQ, error) {
	p, err := NewConnectionPool(ctx, dsn, maxConnections, reconnectInterval, logger, cfg)
	if err != nil {
		return nil, err
	}
	r := &RabbitMQ{
		producers:  map[string]*rabbitmq.Publisher{},
		consumers:  make([]*rabbitmq.Consumer, 0),
		rpcClients: map[string]*rabbitmq.RpcClient{},
		Logger:     logger,
		pool:       p,
	}

	return r, nil
}

// RabbitMQ cache implement
type RabbitMQ struct {
	Handler          []rabbitmq.Handler
	mux              sync.RWMutex
	consumers        []*rabbitmq.Consumer
	ConsumerOptions  *rabbitmq.ConsumerOptions
	producers        map[string]*rabbitmq.Publisher
	rpcClients       map[string]*rabbitmq.RpcClient
	PublisherOptions *rabbitmq.PublisherOptions
	Logger           rabbitmq.Logger
	pool             *ConnectionPool
}

func (r *RabbitMQ) String() string {
	return "rabbitmq"
}

func (r *RabbitMQ) newConsumer(ctx context.Context, queueName string, handler rabbitmq.Handler, options queueLib.ConsumeOptions) (*rabbitmq.Consumer, error) {
	var err error
	var conn *rabbitmq.Conn
	conn, err = r.pool.GetConnection(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		// 将连接释放回连接池
		r.pool.ReleaseConnection(conn)
	}()
	var optionFuncs []func(*rabbitmq.ConsumerOptions)
	if options.BindingExchange.Declare {
		optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsExchangeDeclare)
	}
	if options.BindingExchange.Durable {
		optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsExchangeDurable)
	}
	if options.BindingExchange.Passive {
		optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsExchangePassive)
	}
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsQueueDurable)
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsExchangeName(options.BindingExchange.Name))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsExchangeKind(options.BindingExchange.Kind))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsLogger(r.Logger))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsRoutingKeys(options.BindingRoutingKeys))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsConsumerName(options.ConsumerName))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsConcurrency(options.Concurrency))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsConsumerAutoAck(options.ConsumerAutoAck))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsQOSPrefetch(options.QOSPrefetch))
	return rabbitmq.NewConsumer(ctx,
		conn,
		handler,
		queueName,
		optionFuncs...,
	)
}

func (r *RabbitMQ) newProducer(ctx context.Context) (*rabbitmq.Publisher, error) {
	var err error
	var conn *rabbitmq.Conn
	conn, err = r.pool.GetConnection(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		// 将连接释放回连接池
		r.pool.ReleaseConnection(conn)
	}()
	return rabbitmq.NewPublisher(ctx,
		conn,
		rabbitmq.WithPublisherOptionsLogger(r.Logger),
	)
}

// Publish 消息入生产者
func (r *RabbitMQ) Publish(ctx context.Context, message messageLib.IMessage, optionFuncs ...func(*queueLib.PublishOptions)) error {
	// exchange exchangeType routingKey
	rb, err := queue.Marshal(message.GetValue())
	if err != nil {
		return err
	}
	options := &queueLib.PublishOptions{
		ContentType: "application/json",
		MessageID:   gctx.CtxId(ctx),
	}
	for _, optionFunc := range optionFuncs {
		optionFunc(options)
	}
	var p *rabbitmq.Publisher
	var ok bool
	if p, ok = r.producers[options.Exchange]; !ok {
		p, err = r.newProducer(ctx)
		if err != nil {
			glog.Warning(ctx, "rabbitmq newProducer error:", err)
			return err
		}
		r.producers[options.Exchange] = p
	}

	err = p.PublishWithContext(
		ctx,
		rb,
		[]string{message.GetRoutingKey()},
		rabbitmq.WithPublishOptionsExchange(options.Exchange),
		rabbitmq.WithPublishOptionsContentType(options.ContentType),
		rabbitmq.WithPublishOptionsMessageID(options.MessageID),
		rabbitmq.WithPublishOptionsAppID(options.AppID),
		rabbitmq.WithPublishOptionsUserID(options.UserID),
		rabbitmq.WithPublishOptionsReplyTo(options.ReplyTo),
		rabbitmq.WithPublishOptionsMandatory,
		rabbitmq.WithPublishOptionsPersistentDelivery,
	)
	return err
}

func (r *RabbitMQ) newRpcClient(ctx context.Context, optionFuncs ...func(*rabbitmq.ClientOptions)) (*rabbitmq.RpcClient, error) {
	var err error
	var conn *rabbitmq.Conn
	conn, err = r.pool.GetConnection(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		// 将连接释放回连接池
		r.pool.ReleaseConnection(conn)
	}()
	return rabbitmq.NewRpcClient(ctx,
		conn,
		rabbitmq.WithClientOptionsLogger(r.Logger),
	)
}

// RpcRequest AMQP RPC Request
func (r *RabbitMQ) RpcRequest(ctx context.Context, key string, data []byte, optionFuncs ...func(*queueLib.ClientOptions)) ([]byte, error) {
	options := queueLib.GetDefaultClientOptions(key)
	for _, optionFunc := range optionFuncs {
		optionFunc(&options)
	}
	var (
		p        *rabbitmq.RpcClient
		ok       bool
		err      error
		optFuncs []func(*rabbitmq.ClientOptions)
		resp     []byte
	)
	if options.PublishOptions.Mandatory {
		optFuncs = append(optFuncs, rabbitmq.WithClientPublishOptionsMandatory)
	}
	if options.PublishOptions.Immediate {
		optFuncs = append(optFuncs, rabbitmq.WithClientPublishOptionsImmediate)
	}
	if options.ConsumeOptions.ConsumerName != "" {
		optFuncs = append(optFuncs, rabbitmq.WithClientOptionsConsumerName(options.ConsumeOptions.ConsumerName))
	}
	if options.ConsumeOptions.ConsumerAutoAck {
		optFuncs = append(optFuncs, rabbitmq.WithClientOptionsConsumerAutoAck(true))
	}
	if options.ConsumeOptions.Exclusive {
		optFuncs = append(optFuncs, rabbitmq.WithClientOptionsConsumerExclusive)
	}
	if options.QueueOptions.Durable {
		optFuncs = append(optFuncs, rabbitmq.WithClientOptionsQueueDurable)
	}
	if options.QueueOptions.AutoDelete {
		optFuncs = append(optFuncs, rabbitmq.WithClientOptionsQueueAutoDelete)
	}
	if options.QueueOptions.Exclusive {
		optFuncs = append(optFuncs, rabbitmq.WithClientOptionsQueueExclusive)
	}
	if options.QueueOptions.Args != nil {
		optFuncs = append(optFuncs, rabbitmq.WithClientOptionsQueueArgs(options.QueueOptions.Args))
	}
	if p, ok = r.rpcClients[options.GroupName]; !ok {
		p, err = r.newRpcClient(ctx, optFuncs...)
		if err != nil {
			glog.Warning(ctx, "rabbitmq new rpcClient error:", err)
			return nil, err
		}
		r.rpcClients[options.GroupName] = p
	}

	resp, err = p.PublishWithContext(
		ctx,
		data,
		key,
	)
	return resp, err
}

// Consumer 监听消费者
func (r *RabbitMQ) Consumer(ctx context.Context, queueName string, consumerFunc queueLib.ConsumerFunc, optionFuncs ...func(*queueLib.ConsumeOptions)) {
	options := queueLib.GetDefaultConsumeOptions()
	for _, optionFunc := range optionFuncs {
		optionFunc(&options)
	}
	var c *rabbitmq.Consumer
	var err error
	//var ok bool
	r.mux.Lock()
	defer r.mux.Unlock()
	//if c, ok = r.consumers[queueName]; !ok {
	handler := func(ctx context.Context, rw *rabbitmq.ResponseWriter, d rabbitmq.Delivery) rabbitmq.Action {
		//glog.Debug(ctx, fmt.Sprintf("rabbitmq handle raw message: %s", gconv.String(d)))
		m := new(message.Message)
		m.SetValue(d.Body)
		m.SetRoutingKey(d.RoutingKey)
		m.SetExchange(d.Exchange)
		m.SetId(d.MessageId)
		if d.Redelivered {
			m.SetErrorCount(d.DeliveryTag)
		}
		err = consumerFunc(ctx, rw, m)
		if err != nil {
			glog.Warning(ctx, fmt.Sprintf("RabbitMQ Requeue error:%s msg: %v", err.Error(), gconv.String(m)))
			return rabbitmq.NackRequeue
		}
		// rabbitmq.Ack, rabbitmq.NackDiscard, rabbitmq.NackRequeue
		return rabbitmq.Ack
	}
	c, err = r.newConsumer(ctx, queueName, handler, options)
	if err != nil {
		glog.Error(ctx, "rabbitmq newConsumer error:", err)
		return
	}
	r.consumers = append(r.consumers, c)
	//r.consumers[queueName] = c
	//}

}

func (r *RabbitMQ) Run(ctx context.Context) {
	return
}

func (r *RabbitMQ) Shutdown(ctx context.Context) {
	for _, pd := range r.producers {
		pd.Close(ctx)
	}
	for _, pushConsumer := range r.consumers {
		pushConsumer.Close(ctx)
	}
	if r.pool != nil {
		err := r.pool.Close(ctx)
		if err != nil {
			glog.Warning(ctx, "rabbitmq conn close error:", err.Error())
		}
	}
}

```
`sdk/queue/rabbitmq/rabbitmq_pool.go`:

```go
package rabbitmq

import (
	"context"
	"github.com/mkrss/rabbitmq-go"
	"sync"
	"time"
)

// ConnectionPool 是一个带有计数器和最大连接数限制的连接池
type ConnectionPool struct {
	mu                sync.Mutex
	cond              *sync.Cond
	connections       []*connectionWithCounter
	url               string
	maxConnections    int
	reconnectInterval int
	logger            rabbitmq.Logger
	config            rabbitmq.Config
}

type connectionWithCounter struct {
	conn     *rabbitmq.Conn
	counter  int
	isInUse  bool
	lastUsed time.Time
}

// NewConnectionPool 创建一个新的带有计数器和最大连接数限制的连接池
func NewConnectionPool(ctx context.Context, url string, maxConnections, reconnectInterval int,
	log rabbitmq.Logger, cfg *rabbitmq.Config) (*ConnectionPool, error) {

	pool := &ConnectionPool{
		connections:       make([]*connectionWithCounter, 0),
		url:               url,
		maxConnections:    maxConnections,
		reconnectInterval: reconnectInterval,
		logger:            log,
	}
	if cfg != nil {
		pool.config = *cfg
	}

	return pool, nil
}

// GetConnection 从连接池获取一个连接
func (pool *ConnectionPool) GetConnection(ctx context.Context) (*rabbitmq.Conn, error) {
	pool.mu.Lock()
	defer pool.mu.Unlock()

	// 检查连接池是否已达到最大连接数限制
	if len(pool.connections) >= pool.maxConnections {
		for len(pool.connections) >= pool.maxConnections {
			// 选择计数器最小且未被占用的连接
			selectedConn := pool.connections[0]
			for _, conn := range pool.connections {
				if !conn.isInUse && conn.counter < selectedConn.counter {
					selectedConn = conn
				}
			}

			selectedConn.isInUse = true
			selectedConn.counter++
			selectedConn.lastUsed = time.Now()

			return selectedConn.conn, nil
		}
	}

	conn, err := pool.createConnection(ctx)
	if err != nil {
		return nil, err
	}
	conn.isInUse = true
	conn.counter++
	conn.lastUsed = time.Now()
	pool.connections = append(pool.connections, conn)
	return conn.conn, nil
}

// ReleaseConnection 将连接释放回连接池
func (pool *ConnectionPool) ReleaseConnection(conn *rabbitmq.Conn) {
	pool.mu.Lock()
	defer pool.mu.Unlock()

	for _, c := range pool.connections {
		if c.conn == conn {
			c.isInUse = false
			c.lastUsed = time.Now()
			return
		}
	}
}

// createConnection 创建一个新的连接
func (pool *ConnectionPool) createConnection(ctx context.Context) (*connectionWithCounter, error) {
	conn, err := rabbitmq.NewConn(
		ctx,
		pool.url,
		rabbitmq.WithConnectionOptionsLogger(pool.logger),
		rabbitmq.WithConnectionOptionsConfig(pool.config),
		rabbitmq.WithConnectionOptionsReconnectInterval(time.Duration(pool.reconnectInterval)*time.Second),
	)
	if err != nil {
		return nil, err
	}
	return &connectionWithCounter{
		conn:     conn,
		counter:  0,
		isInUse:  false,
		lastUsed: time.Now(),
	}, nil
}

func (pool *ConnectionPool) Close(ctx context.Context) error {
	for _, conn := range pool.connections {
		_ = conn.conn.Close(ctx)
	}
	return nil
}

```
`sdk/queue/rocketmq/rocketmq.go`:

```go
package rocketmq

import (
	"context"
	"encoding/json"
	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/apache/rocketmq-client-go/v2/producer"
	"github.com/apache/rocketmq-client-go/v2/rlog"
	"github.com/gogf/gf/v2/os/glog"
	messageLib "github.com/mkrss/plus-core/core/v2/message"
	queueLib "github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/sdk/v2/message"
	"sync"
)

func NewRocketMQ(
	ctx context.Context,
	urls []string,
	credentials *primitive.Credentials,
	logger *glog.Logger,
) (*RocketMQ, error) {
	r := &RocketMQ{
		Urls:        urls,
		Credentials: credentials,
		consumers:   map[string]rocketmq.PushConsumer{},
		producers:   map[string]rocketmq.Producer{},
	}

	rlog.SetLogger(&QLoger{Logger: logger})
	return r, nil
}

// RocketMQ cache implement
type RocketMQ struct {
	Urls        []string
	consumers   map[string]rocketmq.PushConsumer
	producers   map[string]rocketmq.Producer
	mux         sync.RWMutex
	Credentials *primitive.Credentials
}

func (r *RocketMQ) String() string {
	return "rocketmq"
}

type RocketConsumerOptions struct {
	GroupName         string
	MaxReconsumeTimes int32
}

type RocketProducerOptions struct {
	GroupName  string
	RetryTimes int
}

func (r *RocketMQ) newConsumer(ctx context.Context, opt queueLib.ConsumeOptions) (rocketmq.PushConsumer, error) {
	if r.Credentials != nil {
		return rocketmq.NewPushConsumer(
			consumer.WithGroupName(opt.GroupName),
			consumer.WithNsResolver(primitive.NewPassthroughResolver(r.Urls)),
			consumer.WithConsumerModel(consumer.Clustering),
			consumer.WithMaxReconsumeTimes(opt.MaxReconsumeTimes),
			consumer.WithAutoCommit(opt.AutoCommit),
			consumer.WithCredentials(*r.Credentials),
			//consumer.WithCredentials(primitive.Credentials{
			//	AccessKey: "RocketMQ",
			//	SecretKey: "12345678",
			//}),
		)
	}
	return rocketmq.NewPushConsumer(
		consumer.WithGroupName(opt.GroupName),
		consumer.WithNsResolver(primitive.NewPassthroughResolver(r.Urls)),
		consumer.WithConsumerModel(consumer.Clustering),
		consumer.WithMaxReconsumeTimes(opt.MaxReconsumeTimes),
		consumer.WithAutoCommit(opt.AutoCommit),
		//consumer.WithCredentials(*r.Credentials),
		//consumer.WithCredentials(primitive.Credentials{
		//	AccessKey: "RocketMQ",
		//	SecretKey: "12345678",
		//}),
	)
}

func (r *RocketMQ) newProducer(ctx context.Context, opt queueLib.PublishOptions) (rocketmq.Producer, error) {
	if r.Credentials != nil {
		return rocketmq.NewProducer(
			producer.WithNsResolver(primitive.NewPassthroughResolver(r.Urls)),
			producer.WithRetry(opt.RetryTimes),
			producer.WithCredentials(*r.Credentials),
			//producer.WithCredentials(primitive.Credentials{
			//	AccessKey: "RocketMQ",
			//	SecretKey: "12345678",
			//}),
			//producer.WithNamespace("namespace"),
		)
	}

	return rocketmq.NewProducer(
		producer.WithNsResolver(primitive.NewPassthroughResolver(r.Urls)),
		producer.WithRetry(opt.RetryTimes),
		//producer.WithCredentials(*r.Credentials),
		//producer.WithCredentials(primitive.Credentials{
		//	AccessKey: "RocketMQ",
		//	SecretKey: "12345678",
		//}),
		//producer.WithNamespace("namespace"),
	)
}

// Publish 消息入生产者
func (r *RocketMQ) Publish(ctx context.Context, message messageLib.IMessage, optionFuncs ...func(*queueLib.PublishOptions)) error {
	options := queueLib.PublishOptions{}
	for _, optionFunc := range optionFuncs {
		optionFunc(&options)
	}
	var p rocketmq.Producer
	var err error
	var ok bool
	if p, ok = r.producers[options.GroupName]; !ok {
		p, err = r.newProducer(ctx, options)
		if err != nil {
			glog.Error(ctx, "RocketMQ newConsumer error:", err)
			return err
		}
		r.producers[options.GroupName] = p
	}
	// encode message
	rb, err := json.Marshal(message.GetValue())
	if err != nil {
		return err
	}
	_, err = p.SendSync(
		ctx,
		&primitive.Message{
			Topic: message.GetRoutingKey(),
			Body:  rb,
		})
	return err
}

func (r *RocketMQ) RpcRequest(ctx context.Context, key string, data []byte, optionFuncs ...func(*queueLib.ClientOptions)) ([]byte, error) {
	return nil, nil
}

// Consumer 监听消费者
func (r *RocketMQ) Consumer(ctx context.Context, topicName string, f queueLib.ConsumerFunc, optionFuncs ...func(*queueLib.ConsumeOptions)) {
	options := queueLib.GetDefaultConsumeOptions()
	for _, optionFunc := range optionFuncs {
		optionFunc(&options)
	}
	var c rocketmq.PushConsumer
	var err error
	var ok bool
	r.mux.Lock()
	defer r.mux.Unlock()
	if c, ok = r.consumers[options.GroupName]; !ok {
		c, err = r.newConsumer(ctx, options)
		if err != nil {
			glog.Error(ctx, "RocketMQ newConsumer error:", err)
			return
		}
		r.consumers[options.GroupName] = c
	}
	err = c.Subscribe(
		topicName,
		consumer.MessageSelector{},
		func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
			for i := range msgs {
				if len(msgs[i].Body) > 0 {
					glog.Debugf(ctx, "rocketmq consumed: %v\n", msgs[i])
					m := new(message.Message)
					m.SetValue(msgs[i].Body)
					m.SetRoutingKey(msgs[i].GetTags())
					m.SetId(msgs[i].MsgId)
					m.SetErrorCount(uint64(msgs[i].ReconsumeTimes))
					err = f(ctx, nil, m)
					if err != nil {
						glog.Warning(ctx, "RocketMQ Rollback msg:", m)
						return consumer.Rollback, err
					}
				}
			}
			return consumer.ConsumeSuccess, nil
		},
	)
	if err != nil {
		glog.Errorf(ctx, "rocketmq consumer Subscribe error:%v", err)
		return
	}
}

func (r *RocketMQ) Run(ctx context.Context) {
	for _, pushConsumer := range r.consumers {
		err := pushConsumer.Start()
		if err != nil {
			glog.Warning(ctx, "rocketmq consumer Start error", err)
			continue
		}
	}
	return
}

func (r *RocketMQ) Shutdown(ctx context.Context) {
	for _, pd := range r.producers {
		err := pd.Shutdown()
		if err != nil {
			glog.Warning(ctx, "rocketmq producer Close error", err)
		}
	}
	for _, pushConsumer := range r.consumers {
		err := pushConsumer.Shutdown()
		if err != nil {
			glog.Warning(ctx, "rocketmq consumer Close error", err)
		}
	}
}

```
`sdk/queue/rocketmq/rocketmq_log.go`:

```go
package rocketmq

import (
	"context"
	"github.com/gogf/gf/v2/os/glog"
	"strings"
)

const (
	// PanicLevel level, highest level of severity. Logs and then calls panic with the
	// message passed to Debug, Info, ...
	PanicLevel = iota
	// FatalLevel level. Logs and then calls `logger.Exit(1)`. It will exit even if the
	// logging level is set to Panic.
	FatalLevel
	// ErrorLevel level. Logs. Used for errors that should definitely be noted.
	// Commonly used for hooks to send errors to an error tracking service.
	ErrorLevel
	// WarnLevel level. Non-critical entries that deserve eyes.
	WarnLevel
	// InfoLevel level. General operational entries about what's going on inside the
	// application.
	InfoLevel
	// DebugLevel level. Usually only enabled when debugging. Very verbose logging.
	DebugLevel
	// TraceLevel level. Designates finer-grained informational events than the Debug.
	TraceLevel
)

type QLoger struct {
	Ctx    context.Context
	Logger *glog.Logger
}

func (q *QLoger) OutputPath(path string) (err error) {
	if "" == path {
		return
	}
	q.Logger.Path(path)
	return nil
}

func (q *QLoger) Debug(msg string, fields map[string]interface{}) {
	q.Logger.Debug(q.Ctx, msg, fields)
}

func (q *QLoger) Info(msg string, fields map[string]interface{}) {
	if msg == "" && len(fields) == 0 {
		return
	}
	q.Logger.Info(q.Ctx, msg, fields)
}

func (q *QLoger) Warning(msg string, fields map[string]interface{}) {
	if msg == "" && len(fields) == 0 {
		return
	}
	q.Logger.Warning(q.Ctx, msg, fields)
}

func (q *QLoger) Error(msg string, fields map[string]interface{}) {
	q.Logger.Error(q.Ctx, msg, fields)
}

func (q *QLoger) Fatal(msg string, fields map[string]interface{}) {
	q.Logger.Fatal(q.Ctx, msg, fields)
}

func (q *QLoger) Level(level string) {
	switch strings.ToLower(level) {
	case "debug":
		q.Logger.SetLevel(DebugLevel)
	case "warn":
		q.Logger.SetLevel(WarnLevel)
	case "error":
		q.Logger.SetLevel(ErrorLevel)
	case "fatal":
		q.Logger.SetLevel(FatalLevel)
	default:
		q.Logger.SetLevel(InfoLevel)
	}
}

```
`sdk/registry/registry.go`:

```go
package registry

import (
	"errors"
	"io"
	"sync"
)

var (
	ErrDup = errors.New("registry: duplicate object")
)

const (
	Default = "default"
)

type registry[T any] struct {
	m sync.Map
}

func (r *registry[T]) Register(name string, v T) error {
	if name == "" {
		name = Default
	}
	if _, loaded := r.m.LoadOrStore(name, v); loaded {
		return ErrDup
	}

	return nil
}

func (r *registry[T]) Unregister(name string) {
	if v, ok := r.m.Load(name); ok {
		if closer, ok := v.(io.Closer); ok {
			_ = closer.Close()
		}
		r.m.Delete(name)
	}
}

func (r *registry[T]) IsRegistered(name string) bool {
	_, ok := r.m.Load(name)
	return ok
}

func (r *registry[T]) Get(name string) (t T) {
	if name == "" {
		name = Default
	}
	v, _ := r.m.Load(name)
	t, _ = v.(T)
	return
}

func (r *registry[T]) GetAll() (m map[string]T) {
	m = make(map[string]T)
	r.m.Range(func(key, value any) bool {
		k, _ := key.(string)
		v, _ := value.(T)
		m[k] = v
		return true
	})
	return
}

```
`sdk/registry/registry_arpc.go`:

```go
package registry

import (
	"github.com/lesismal/arpc"
)

type ArpcServerRegistry struct {
	registry[*arpc.Server]
}

type ArpcClientRegistry struct {
	registry[*arpc.Client]
}

```
`sdk/registry/registry_bot.go`:

```go
package registry

import telebot "github.com/mkrss/gfbot"

type BotRegistry struct {
	registry[*telebot.Bot]
}

```
`sdk/registry/registry_cache.go`:

```go
package registry

import (
	cacheLib "github.com/mkrss/plus-core/core/v2/cache"
)

type CacheRegistry struct {
	registry[cacheLib.ICache]
}

```
`sdk/registry/registry_casbin.go`:

```go
package registry

import "github.com/casbin/casbin/v2"

type CasBinRegistry struct {
	registry[*casbin.SyncedEnforcer]
}

```
`sdk/registry/registry_config.go`:

```go
package registry

import (
	"github.com/gogf/gf/v2/os/gcfg"
)

type ConfigRegistry struct {
	registry[*gcfg.Config]
}

```
`sdk/registry/registry_crontab.go`:

```go
package registry

import "github.com/mkrss/plus-core/core/v2/cron"

type CrontabRegistry struct {
	registry[cron.ICron]
}

```
`sdk/registry/registry_grpc.go`:

```go
package registry

import (
	"github.com/gogf/gf/contrib/rpc/grpcx/v2"
)

type GrpcRegistry struct {
	registry[*grpcx.GrpcServer]
}

```
`sdk/registry/registry_grpc_conn.go`:

```go
package registry

import (
	"google.golang.org/grpc"
)

type GrpcConnRegistry struct {
	registry[*grpc.ClientConn]
}

```
`sdk/registry/registry_jwt.go`:

```go
package registry

import jwt "github.com/gogf/gf-jwt/v2"

type JwtRegistry struct {
	registry[*jwt.GfJWTMiddleware]
}

```
`sdk/registry/registry_language.go`:

```go
package registry

import (
	"github.com/gogf/gf/v2/i18n/gi18n"
)

type LanguageRegistry struct {
	registry[*gi18n.Manager]
}

```
`sdk/registry/registry_locker.go`:

```go
package registry

import lockerLib "github.com/mkrss/plus-core/core/v2/locker"

type LockerRegistry struct {
	registry[lockerLib.ILocker]
}

```
`sdk/registry/registry_memory_service.go`:

```go
package registry

import (
	"github.com/mkrss/plus-core/core/v2/task"
)

type MemoryServiceRegistry struct {
	registry[task.MemoryService]
}

```
`sdk/registry/registry_metrics.go`:

```go
package registry

import metrics "github.com/mkrss/gf-metrics"

type MetricsRegistry struct {
	registry[*metrics.Monitor]
}

```
`sdk/registry/registry_mongo.go`:

```go
package registry

import "go.mongodb.org/mongo-driver/mongo"

type MongoRegistry struct {
	registry[*mongo.Client]
}

```
`sdk/registry/registry_multi_send.go`:

```go
package registry

import (
	"github.com/mkrss/plus-core/core/v2/send"
)

type SenderRegistry struct {
	registry[send.ISender[send.ISendMsg]]
}

```
`sdk/registry/registry_queue.go`:

```go
package registry

import queueLib "github.com/mkrss/plus-core/core/v2/queue"

type QueueRegistry struct {
	registry[queueLib.IQueue]
}

```
`sdk/registry/registry_rabbitmq_service.go`:

```go
package registry

import (
	"github.com/mkrss/plus-core/core/v2/task"
)

type RabbitMqServiceRegistry struct {
	registry[task.RabbitMqService]
}

```
`sdk/registry/registry_riak.go`:

```go
package registry

import (
	"github.com/zegl/goriak/v3"
)

type RiakRegistry struct {
	registry[*goriak.Session]
}

```
`sdk/registry/registry_rocketmq_service.go`:

```go
package registry

import (
	"github.com/mkrss/plus-core/core/v2/task"
)

type RocketMqServiceRegistry struct {
	registry[task.RocketMqService]
}

```
`sdk/registry/registry_server.go`:

```go
package registry

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

type ServerRegistry struct {
	registry[*ghttp.Server]
}

```
`sdk/registry/registry_state.go`:

```go
package registry

import "github.com/mkrss/plus-core/core/v2/bucket"

type StateRegistry struct {
	registry[bucket.IState]
}

```
`sdk/registry/registry_task_service.go`:

```go
package registry

import (
	"github.com/mkrss/plus-core/core/v2/task"
)

type TaskServiceRegistry struct {
	registry[task.TasksService]
}

```
`sdk/registry/registry_tus_uploader.go`:

```go
package registry

import (
	"github.com/mkrss/plus-core/pkg/v2/tus"
)

type TusRegistry struct {
	registry[*tus.Uploader]
}

```
`sdk/registry/registry_verify.go`:

```go
package registry

import (
	"github.com/mkrss/plus-core/pkg/v2/security/auth"
)

type VerifyRegistry struct {
	registry[*auth.Verifier]
}

```
`sdk/registry/registry_websocket.go`:

```go
package registry

import (
	"github.com/mkrss/plus-core/pkg/v2/ws"
)

type WebSocketRegistry struct {
	registry[*ws.Instance]
}

```
`sdk/runtime/application.go`:

```go
package runtime

import (
	"context"
	"fmt"
	"github.com/casbin/casbin/v2"
	jwt "github.com/gogf/gf-jwt/v2"
	"github.com/gogf/gf/contrib/rpc/grpcx/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/i18n/gi18n"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/glog"
	metrics "github.com/mkrss/gf-metrics"
	telebot "github.com/mkrss/gfbot"
	"github.com/mkrss/plus-core/core/v2/bucket"
	cacheLib "github.com/mkrss/plus-core/core/v2/cache"
	"github.com/mkrss/plus-core/core/v2/cron"
	lockerLib "github.com/mkrss/plus-core/core/v2/locker"
	messageLib "github.com/mkrss/plus-core/core/v2/message"
	queueLib "github.com/mkrss/plus-core/core/v2/queue"
	reg "github.com/mkrss/plus-core/core/v2/registry"
	"github.com/mkrss/plus-core/core/v2/send"
	"github.com/mkrss/plus-core/core/v2/task"
	"github.com/mkrss/plus-core/pkg/v2/security/auth"
	"github.com/mkrss/plus-core/pkg/v2/tus"
	"github.com/mkrss/plus-core/pkg/v2/ws"
	"github.com/mkrss/plus-core/sdk/v2/message"
	"github.com/mkrss/plus-core/sdk/v2/registry"
	"github.com/lesismal/arpc"
	"github.com/zegl/goriak/v3"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/grpc"
)

type Application struct {
	arpcServerReg      reg.IRegistry[*arpc.Server]
	arpcClientReg      reg.IRegistry[*arpc.Client]
	botReg             reg.IRegistry[*telebot.Bot]
	cacheReg           reg.IRegistry[cacheLib.ICache]
	casBinReg          reg.IRegistry[*casbin.SyncedEnforcer]
	configReg          reg.IRegistry[*gcfg.Config]
	crontabReg         reg.IRegistry[cron.ICron]
	grpcReg            reg.IRegistry[*grpcx.GrpcServer]
	grpcConnReg        reg.IRegistry[*grpc.ClientConn]
	jwtReg             reg.IRegistry[*jwt.GfJWTMiddleware]
	languageReg        reg.IRegistry[*gi18n.Manager]
	lockerReg          reg.IRegistry[lockerLib.ILocker]
	memoryServiceReg   reg.IRegistry[task.MemoryService]
	metricsReg         reg.IRegistry[*metrics.Monitor]
	mongoReg           reg.IRegistry[*mongo.Client]
	queueReg           reg.IRegistry[queueLib.IQueue]
	rabbitMqServiceReg reg.IRegistry[task.RabbitMqService]
	rocketMqServiceReg reg.IRegistry[task.RocketMqService]
	serverReg          reg.IRegistry[*ghttp.Server]
	senderReg          reg.IRegistry[send.ISender[send.ISendMsg]]
	stateReg           reg.IRegistry[bucket.IState]
	taskServiceReg     reg.IRegistry[task.TasksService]
	tusReg             reg.IRegistry[*tus.Uploader]
	websocketReg       reg.IRegistry[*ws.Instance]
	riakReg            reg.IRegistry[*goriak.Session]
	verifyReg          reg.IRegistry[*auth.Verifier]
}

// NewConfig 默认值
func NewConfig() *Application {
	return &Application{
		arpcServerReg:      new(registry.ArpcServerRegistry),
		arpcClientReg:      new(registry.ArpcClientRegistry),
		botReg:             new(registry.BotRegistry),
		cacheReg:           new(registry.CacheRegistry),
		casBinReg:          new(registry.CasBinRegistry),
		configReg:          new(registry.ConfigRegistry),
		crontabReg:         new(registry.CrontabRegistry),
		grpcReg:            new(registry.GrpcRegistry),
		grpcConnReg:        new(registry.GrpcConnRegistry),
		jwtReg:             new(registry.JwtRegistry),
		languageReg:        new(registry.LanguageRegistry),
		lockerReg:          new(registry.LockerRegistry),
		memoryServiceReg:   new(registry.MemoryServiceRegistry),
		metricsReg:         new(registry.MetricsRegistry),
		mongoReg:           new(registry.MongoRegistry),
		queueReg:           new(registry.QueueRegistry),
		rabbitMqServiceReg: new(registry.RabbitMqServiceRegistry),
		rocketMqServiceReg: new(registry.RocketMqServiceRegistry),
		serverReg:          new(registry.ServerRegistry),
		senderReg:          new(registry.SenderRegistry),
		stateReg:           new(registry.StateRegistry),
		taskServiceReg:     new(registry.TaskServiceRegistry),
		tusReg:             new(registry.TusRegistry),
		websocketReg:       new(registry.WebSocketRegistry),
		riakReg:            new(registry.RiakRegistry),
		verifyReg:          new(registry.VerifyRegistry),
	}
}

func (a *Application) ArpcServerRegistry() reg.IRegistry[*arpc.Server] {
	return a.arpcServerReg
}

func (a *Application) ArpcClientRegistry() reg.IRegistry[*arpc.Client] {
	return a.arpcClientReg
}

func (a *Application) BotRegistry() reg.IRegistry[*telebot.Bot] {
	return a.botReg
}

func (a *Application) CacheRegistry() reg.IRegistry[cacheLib.ICache] {
	return a.cacheReg
}

func (a *Application) CasBinRegistry() reg.IRegistry[*casbin.SyncedEnforcer] {
	return a.casBinReg
}

func (a *Application) ConfigRegister() reg.IRegistry[*gcfg.Config] {
	return a.configReg
}

func (a *Application) Config(ctx context.Context, key string) *gvar.Var {
	r, err := a.configReg.Get("").Get(ctx, key)
	if err != nil {
		glog.Error(ctx, "get global config error:", err.Error())
		return gvar.New(nil)
	}
	return r
}

func (a *Application) CronRegistry() reg.IRegistry[cron.ICron] {
	return a.crontabReg
}

func (a *Application) GrpcRegistry() reg.IRegistry[*grpcx.GrpcServer] {
	return a.grpcReg
}

func (a *Application) GrpcConnRegistry() reg.IRegistry[*grpc.ClientConn] {
	return a.grpcConnReg
}

func (a *Application) JwtRegister() reg.IRegistry[*jwt.GfJWTMiddleware] {
	return a.jwtReg
}

func (a *Application) LanguageRegister() reg.IRegistry[*gi18n.Manager] {
	return a.languageReg
}

func (a *Application) Lang(ctx context.Context, langKey string) string {
	return a.languageReg.Get("").Translate(ctx, fmt.Sprintf(`{#%s}`, langKey))
}

func (a *Application) LockerRegistry() reg.IRegistry[lockerLib.ILocker] {
	return a.lockerReg
}

func (a *Application) MemoryTaskRegister() reg.IRegistry[task.MemoryService] {
	return a.memoryServiceReg
}

func (a *Application) MetricsRegister() reg.IRegistry[*metrics.Monitor] {
	return a.metricsReg
}

func (a *Application) MongoRegister() reg.IRegistry[*mongo.Client] {
	return a.mongoReg
}

func (a *Application) QueueRegistry() reg.IRegistry[queueLib.IQueue] {
	return a.queueReg
}

func (a *Application) RabbitTaskRegister() reg.IRegistry[task.RabbitMqService] {
	return a.rabbitMqServiceReg
}

func (a *Application) RocketTaskRegister() reg.IRegistry[task.RocketMqService] {
	return a.rocketMqServiceReg
}

func (a *Application) RiakRegister() reg.IRegistry[*goriak.Session] {
	return a.riakReg
}

func (a *Application) ServerRegistry() reg.IRegistry[*ghttp.Server] {
	return a.serverReg
}

func (a *Application) SenderRegistry() reg.IRegistry[send.ISender[send.ISendMsg]] {
	return a.senderReg
}

func (a *Application) StateRegistry() reg.IRegistry[bucket.IState] {
	return a.stateReg
}

func (a *Application) TaskRegister() reg.IRegistry[task.TasksService] {
	return a.taskServiceReg
}

func (a *Application) TusUploaderRegister() reg.IRegistry[*tus.Uploader] {
	return a.tusReg
}

func (a *Application) WebSocketRegister() reg.IRegistry[*ws.Instance] {
	return a.websocketReg
}

// GetQueueMessage 获取队列需要用的message
func (a *Application) GetQueueMessage(id, routingKey string, value map[string]interface{}) (messageLib.IMessage, error) {
	m := &message.Message{}
	m.SetId(id)
	m.SetRoutingKey(routingKey)
	m.SetValue(value)
	return m, nil
}

func (a *Application) VerifyRegistry() reg.IRegistry[*auth.Verifier] {
	return a.verifyReg
}

```
`sdk/send/send_message.go`:

```go
package send

import "fmt"

const DefaultTpl = "<b>%s</b> \n\n# Time: %s\n# Content: %s\n# Message: %s \n%s"

type Message struct {
	Template string `json:"template"`
	SrvName  string `json:"srv_name"`
	User     string `json:"user_id"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	Time     string `json:"time"`
	Msg      string `json:"msg"`
}

func (msg *Message) Format(level string) string {
	if msg.Template == "" {
		msg.Template = DefaultTpl
	}
	return fmt.Sprintf(msg.Template, msg.GetTitle(level), msg.GetTime(), msg.GetContent(), msg.GetMsg(), msg.GetUser())
}

func (msg *Message) GetTitle(level string) string {
	return fmt.Sprintf("[%s]%s: %s", msg.SrvName, level, msg.Title)
}

func (msg *Message) GetUser() string {
	return fmt.Sprintf("# Operator: %s", msg.User)
}

func (msg *Message) GetTime() string {
	return msg.Time
}

func (msg *Message) GetContent() string {
	return msg.Content
}

func (msg *Message) GetMsg() string {
	return msg.Msg
}

```
`sdk/send/send_multi.go`:

```go
package send

import (
	"context"
	"fmt"
	"github.com/mkrss/plus-core/core/v2/send"
)

const (
	Name = "MultiSend"
)

type MultiSend[T send.ISendMsg] struct {
	clients []send.ISender[T]
}

func NewMulti(c ...send.ISender[send.ISendMsg]) *MultiSend[send.ISendMsg] {
	return &MultiSend[send.ISendMsg]{clients: c}
}

func (t *MultiSend[T]) String() string {
	return Name
}

func (t *MultiSend[T]) Info(ctx context.Context, msg T) (err error) {
	for _, client := range t.clients {
		err = client.Info(ctx, msg)
		if err != nil {
			return fmt.Errorf("%s send error:%s", client.String(), err)
		}
	}
	return nil
}

func (t *MultiSend[T]) Warn(ctx context.Context, msg T) (err error) {
	for _, client := range t.clients {
		err = client.Warn(ctx, msg)
		if err != nil {
			return fmt.Errorf("%s send error:%s", client.String(), err)
		}
	}
	return nil
}

func (t *MultiSend[T]) Error(ctx context.Context, msg T) (err error) {
	for _, client := range t.clients {
		err = client.Error(ctx, msg)
		if err != nil {
			return fmt.Errorf("%s send error:%s", client.String(), err)
		}
	}
	return nil
}

```
`sdk/send/telegram/config.go`:

```go
package telegram

type GroupConf struct {
	ChatId int64 `yaml:"chatId" json:"chatId"`
}

type InfoConf GroupConf

type WarnConf GroupConf

type ErrorConf GroupConf

type SendConf struct {
	Group string    `yaml:"group" json:"group"`
	Info  InfoConf  `yaml:"info" json:"info"`
	Warn  WarnConf  `yaml:"warn" json:"warn"`
	Error ErrorConf `yaml:"error" json:"error"`
}

```
`sdk/send/telegram/telegram.go`:

```go
package telegram

import (
	"context"
	telebot "github.com/mkrss/gfbot"
	"github.com/mkrss/plus-core/core/v2/send"
)

const (
	Name = "Telegram"
)

type Telegram struct {
	Cfg    *SendConf    `json:"cfg"`
	Client *telebot.Bot `json:"client"`
}

func NewTelegram(cfg *SendConf, client *telebot.Bot) *Telegram {
	return &Telegram{
		Cfg:    cfg,
		Client: client,
	}
}

func (t *Telegram) String() string {
	return Name
}

func (t *Telegram) send(chatId int64, text string) (err error) {
	_, err = t.Client.Send(&telebot.User{ID: chatId}, text, &telebot.SendOptions{
		DisableWebPagePreview: true,
		ParseMode:             telebot.ModeHTML,
	})
	return err
}

func (t *Telegram) Info(ctx context.Context, msg send.ISendMsg) error {
	return t.send(t.Cfg.Info.ChatId, msg.Format("Info"))
}

func (t *Telegram) Warn(ctx context.Context, msg send.ISendMsg) error {
	return t.send(t.Cfg.Warn.ChatId, msg.Format("Warn"))
}

func (t *Telegram) Error(ctx context.Context, msg send.ISendMsg) error {
	return t.send(t.Cfg.Error.ChatId, msg.Format("Error"))
}

```
`sdk/task/memory/memory.go`:

```go
package memory

import (
	"context"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/core/v2/task"
	"github.com/mkrss/plus-core/sdk/v2"
	"github.com/mkrss/plus-core/sdk/v2/config"
)

const (
	SrvName      = "MemoryTask"
	DefaultQueue = "default"
)

var instMemory = tMemory{
	Routers: []task.MemoryTask{},
}

type tMemory struct {
	Queue   queue.IQueue
	Routers []task.MemoryTask
}

func Service() *tMemory {
	return &instMemory
}

func (t *tMemory) String() string {
	return SrvName
}

func (t *tMemory) AddTasks(tasks ...task.MemoryTask) task.MemoryService {
	t.Routers = tasks
	return t
}

func (t *tMemory) Start(ctx context.Context) {
	glog.Info(ctx, "MemoryMq task start ...")
	t.Queue = sdk.Runtime.QueueRegistry().Get(config.GetQueueName(config.MemoryQueueName, config.DefaultGroupName))
	if t.Queue != nil {
		for _, worker := range t.Routers {
			sp := worker.GetSpec()
			t.Queue.Consumer(ctx, sp.RoutingKey, worker.Handle)
		}
		go t.Queue.Run(ctx)
	} else {
		glog.Warning(ctx, "MemoryMq is nil ...")
	}
}

```
`sdk/task/nsq/nsq.go`:

```go
package nsq

import (
	"context"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/core/v2/task"
)

const (
	SrvName = "NsqTask"
)

var insNsq = tNsq{
	Routers: []task.NsqTask{},
}

type tNsq struct {
	Queue   queue.IQueue
	Routers []task.NsqTask
}

func Service() *tNsq {
	return &insNsq
}

func (t *tNsq) String() string {
	return SrvName
}

func (t *tNsq) AddTasks(tasks ...task.NsqTask) task.NsqService {
	t.Routers = tasks
	return t
}

func (t *tNsq) Start(ctx context.Context) {
	glog.Info(ctx, "RocketMq task start ...")
	t.Queue = nil // todo get rocketmq instance
	if t.Queue != nil {
		for _, worker := range t.Routers {
			spec := worker.GetSpec(ctx)
			if spec == nil {
				continue
			}
			// Consumer
			go t.Queue.Consumer(ctx, spec.QueueName, worker.Handle)
		}
	} else {
		glog.Warning(ctx, "RocketMq is nil ...")
	}
}

```
`sdk/task/rabbitmq/rabbitmq.go`:

```go
package rabbitmq

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/core/v2/task"
	"github.com/mkrss/plus-core/sdk/v2"
	"github.com/mkrss/plus-core/sdk/v2/config"
)

const (
	SrvName = "RabbitMqTask"
)

var insRabbitMq = tRabbitMq{
	Routers: []task.RabbitMqTask{},
	Queue:   map[string]queue.IQueue{},
}

type tRabbitMq struct {
	Routers []task.RabbitMqTask
	Queue   map[string]queue.IQueue
}

func Service() *tRabbitMq {
	return &insRabbitMq
}

func (t *tRabbitMq) String() string {
	return SrvName
}

func (t *tRabbitMq) AddTasks(tasks ...task.RabbitMqTask) task.RabbitMqService {
	t.Routers = tasks
	return t
}

func (t *tRabbitMq) Consumer(ctx context.Context, gName string, q queue.IQueue, spec *task.RabbitMqSpec, handle queue.ConsumerFunc) {
	glog.Info(ctx, fmt.Sprintf("task name: %s, use config group name: %s, Exchange: %s ExchangeType: %s QueueName: %s", spec.TaskName, gName, spec.Exchange, spec.ExchangeType, spec.QueueName))
	for i := 0; i < spec.ConsumerNum; i++ {
		var optFuncs []func(*queue.ConsumeOptions)
		optFuncs = append(optFuncs, queue.WithRabbitMqConsumeOptionsBindingRoutingKeys(spec.GetRoutingKeys()))
		optFuncs = append(optFuncs, queue.WithRabbitMqConsumeOptionsBindingExchangeName(spec.Exchange))
		optFuncs = append(optFuncs, queue.WithRabbitMqConsumeOptionsBindingExchangeType(spec.ExchangeType))
		optFuncs = append(optFuncs, queue.WithRabbitMqConsumeOptionsConcurrency(spec.CoroutineNum))
		optFuncs = append(optFuncs, queue.WithRabbitMqConsumeOptionsConsumerName(fmt.Sprintf("%s.%02d", spec.TaskName, i+1)))
		optFuncs = append(optFuncs, queue.WithRabbitMqConsumeOptionsConsumerAutoAck(spec.AutoAck))
		optFuncs = append(optFuncs, queue.WithRabbitMqConsumeOptionsQOSPrefetch(spec.Prefetch))
		optFuncs = append(optFuncs, queue.WithRabbitMqConsumeOptionsExchangePassive(spec.Passive))
		optFuncs = append(optFuncs, queue.WithRabbitMqConsumeOptionsExchangeDeclare(spec.Declare))
		optFuncs = append(optFuncs, queue.WithRabbitMqConsumeOptionsExchangeDurable(spec.Durable))
		// Consumer
		q.Consumer(ctx, spec.QueueName, handle, optFuncs...)
	}
}

func (t *tRabbitMq) AppendStart(ctx context.Context, Routers []task.RabbitMqTask) {
	var q queue.IQueue
	glog.Info(ctx, "RabbitMq task start ...")
	gName := config.DefaultGroupName
	// register task
	for _, worker := range Routers {
		spec := worker.GetSpec(ctx)
		if spec == nil {
			glog.Warning(ctx, "get tRabbitMq spec is nil ignore...")
			continue
		}
		if spec.Group != "" {
			gName = spec.Group
			if cQueue, ok := t.Queue[gName]; ok {
				t.Queue[gName] = cQueue
				q = cQueue
			} else {
				// get custom queue
				cQueue = sdk.Runtime.QueueRegistry().Get(config.GetQueueName(config.RabbitmqQueueName, gName)) // get rabbitmq instance
				if cQueue != nil {
					t.Queue[gName] = cQueue
					q = cQueue
				} else {
					glog.Warning(ctx, fmt.Sprintf("task name: %s, get queue %s config group is nil, use default config group. Exchange: %s ExchangeType: %s QueueName: %s", spec.TaskName, gName, spec.Exchange, spec.ExchangeType, spec.QueueName))
				}
			}
		} else {
			// use default queue
			if dQueue, ok := t.Queue[gName]; ok {
				q = dQueue
			} else {
				dQueue = sdk.Runtime.QueueRegistry().Get(config.GetQueueName(config.RabbitmqQueueName, gName)) // get rabbitmq instance
				if dQueue == nil {
					panic(gerror.New("sdk.Runtime.GetRabbitQueue default group is nil!"))
				}
				t.Queue[gName] = dQueue
				q = dQueue
			}
		}
		t.Consumer(ctx, gName, q, spec, worker.Handle)
	}
}

func (t *tRabbitMq) Start(ctx context.Context) {
	var q queue.IQueue
	glog.Info(ctx, "RabbitMq task start ...")
	gName := config.DefaultGroupName
	dQueue := sdk.Runtime.QueueRegistry().Get(config.GetQueueName(config.RabbitmqQueueName, gName)) // get rabbitmq instance
	if dQueue == nil {
		panic(gerror.New("sdk.Runtime.GetRabbitQueue default group is nil!"))
	}
	t.Queue[gName] = dQueue
	q = dQueue
	// register task
	for _, worker := range t.Routers {
		spec := worker.GetSpec(ctx)
		if spec == nil {
			glog.Warning(ctx, "get tRabbitMq spec is nil ignore...")
			continue
		}
		if spec.Group != "" {
			gName = spec.Group
			if cQueue, ok := t.Queue[gName]; ok {
				t.Queue[gName] = cQueue
				q = cQueue
			} else {
				// get custom queue
				cQueue = sdk.Runtime.QueueRegistry().Get(config.GetQueueName(config.RabbitmqQueueName, gName)) // get rabbitmq instance
				if cQueue != nil {
					t.Queue[gName] = cQueue
					q = cQueue
				} else {
					glog.Warning(ctx, fmt.Sprintf("task name: %s, get queue %s config group is nil, use default config group. Exchange: %s ExchangeType: %s QueueName: %s", spec.TaskName, gName, spec.Exchange, spec.ExchangeType, spec.QueueName))
				}
			}
			// use default queue
		}
		t.Consumer(ctx, gName, q, spec, worker.Handle)
	}
}

```
`sdk/task/rocketmq/rocketmq.go`:

```go
package rocketmq

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/core/v2/task"
	"github.com/mkrss/plus-core/sdk/v2"
	"github.com/mkrss/plus-core/sdk/v2/config"
)

const (
	SrvName = "RocketMqTask"
)

var insRocketmq = tRocketMq{
	Routers: []task.RocketMqTask{},
	Queue:   map[string]queue.IQueue{},
}

type tRocketMq struct {
	Routers []task.RocketMqTask
	Queue   map[string]queue.IQueue
}

func Service() *tRocketMq {
	return &insRocketmq
}

func (t *tRocketMq) String() string {
	return SrvName
}

func (t *tRocketMq) AddTasks(tasks ...task.RocketMqTask) task.RocketMqService {
	t.Routers = tasks
	return t
}

func (t *tRocketMq) Start(ctx context.Context) {
	var q queue.IQueue
	glog.Info(ctx, "RocketMq task start ...")
	gName := config.DefaultGroupName
	dQueue := sdk.Runtime.QueueRegistry().Get(config.GetQueueName(config.RocketQueueName, gName)) // get rocketmq instance
	if dQueue == nil {
		panic(gerror.New("sdk.Runtime.GetRocketQueue default group is nil!"))
	}
	t.Queue[gName] = dQueue
	q = dQueue
	for _, worker := range t.Routers {
		spec := worker.GetSpec(ctx)
		if spec == nil {
			glog.Warning(ctx, "get tRocketMq spec is nil ignore...")
			continue
		}
		if spec.GroupName != "" {
			gName = spec.GroupName
			if cQueue, ok := t.Queue[gName]; ok {
				t.Queue[gName] = cQueue
				q = cQueue
			} else {
				// get custom queue
				cQueue = sdk.Runtime.QueueRegistry().Get(config.GetQueueName(config.RocketQueueName, gName)) // get rabbitmq instance
				if cQueue != nil {
					t.Queue[gName] = cQueue
					q = cQueue
				} else {
					glog.Warning(ctx, fmt.Sprintf("task name: %s, get queue %s group is nil, use default queue.", spec.TaskName, gName))
				}
			}
			// use default queue
		}
		glog.Info(ctx, fmt.Sprintf("rocketmq task name: %s, use queue group name: %s", spec.TaskName, gName))
		for i := 0; i < spec.ConsumerNum; i++ {
			// Consumer
			q.Consumer(ctx, spec.TopicName, worker.Handle,
				queue.WithRocketMqGroupName(spec.GroupName),
				queue.WithRocketMqAutoCommit(spec.AutoCommit),
				queue.WithRocketMqMaxReconsumeTimes(spec.MaxReconsumeTimes),
			)
		}
	}
	go q.Run(ctx)
}

```
`sdk/task/task.go`:

```go
package task

import (
	"context"
	"github.com/mkrss/plus-core/core/v2/task"
)

const (
	SrvName = "TaskService"
)

var insService = tService{
	Services: []task.IService{},
}

type tService struct {
	Services []task.IService
}

func Services() *tService {
	return &insService
}

func (t *tService) String() string {
	return SrvName
}

func (t *tService) AddServices(services ...task.IService) task.TasksService {
	t.Services = services
	return t
}

func (t *tService) Start(ctx context.Context) {
	for _, service := range t.Services {
		service.Start(ctx)
	}
}

```
`utils/go.mod`:

```mod
module github.com/jxo-me/plus-core/utils

go 1.20

```