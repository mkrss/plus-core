package cache

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/mkrss/plus-core/core/v2/cache"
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

// Close forwards the close operation to the wrapped cache when it owns resources.
func (e *Cache) Close() error {
	if closer, ok := e.store.(io.Closer); ok {
		return closer.Close()
	}
	return nil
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

// SetIfNotExist atomically sets a value when the key is absent. Stores that do
// not implement this capability return an error instead of falling back to a
// racy Get followed by Set.
func (e *Cache) SetIfNotExist(ctx context.Context, key string, val interface{}, duration time.Duration) (bool, error) {
	if e.store == nil {
		return false, fmt.Errorf("cache store is nil")
	}
	store, ok := e.store.(interface {
		SetIfNotExist(context.Context, string, interface{}, time.Duration) (bool, error)
	})
	if !ok {
		return false, fmt.Errorf("cache store %q does not support atomic SetIfNotExist", e.store.String())
	}
	return store.SetIfNotExist(ctx, e.getPrefixKey(key), val, duration)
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
