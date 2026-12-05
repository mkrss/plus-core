package memory

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"sync"
	"time"
)

// NewMemory memory模式
func NewMemory() *Memory {
	return &Memory{
		cache:      gcache.New(),
		lists:      make(map[string][]interface{}),
		hashFields: make(map[string]map[string]struct{}),
	}
}

type Memory struct {
	cache      *gcache.Cache
	listMu     sync.Mutex
	lists      map[string][]interface{}
	hashMu     sync.RWMutex
	hashFields map[string]map[string]struct{}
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
	value, err := m.cache.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if !m.cache.MustContains(ctx, key) {
		return nil, gerror.Newf("cache key %q not found", key)
	}
	return value, nil
}

func (m *Memory) Set(ctx context.Context, key string, val interface{}, expire int) error {
	return m.setItem(ctx, key, val, expire)
}

// SetIfNotExist atomically claims a key until duration expires.
func (m *Memory) SetIfNotExist(ctx context.Context, key string, val interface{}, duration time.Duration) (bool, error) {
	return m.cache.SetIfNotExist(ctx, key, val, duration)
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
		err = m.setItem(ctx, fmt.Sprintf("%s:%s", key, k), v, 0)
		if err != nil {
			continue
		}
		m.rememberHashField(key, k)
		n++
	}

	return n, err
}

func (m *Memory) HashMSet(ctx context.Context, key string, fields map[string]interface{}) error {
	var n int64
	var err error
	for k, v := range fields {
		err = m.setItem(ctx, fmt.Sprintf("%s:%s", key, k), v, 0)
		if err != nil {
			continue
		}
		m.rememberHashField(key, k)
		n++
	}
	return err
}

func (m *Memory) HashMGet(ctx context.Context, key string, fields ...string) (gvar.Vars, error) {
	var vars gvar.Vars
	for _, hk := range fields {
		v, err := m.getItem(ctx, fmt.Sprintf("%s:%s", key, hk))
		if err != nil || v == nil {
			return nil, err
		}
		vars = append(vars, v)
	}

	return vars, nil
}

func (m *Memory) HashVals(ctx context.Context, key string) (gvar.Vars, error) {
	all, err := m.HashGetAll(ctx, key)
	if err != nil {
		return nil, err
	}
	values := all.Map()
	vars := make(gvar.Vars, 0, len(values))
	for _, value := range values {
		vars = append(vars, g.NewVar(value))
	}
	return vars, nil
}

func (m *Memory) HashLen(ctx context.Context, key string) (int64, error) {
	m.hashMu.RLock()
	defer m.hashMu.RUnlock()
	return int64(len(m.hashFields[key])), nil
}

func (m *Memory) HashGetAll(ctx context.Context, key string) (*gvar.Var, error) {
	vals := make(map[string]interface{})
	m.hashMu.RLock()
	fields := make([]string, 0, len(m.hashFields[key]))
	for field := range m.hashFields[key] {
		fields = append(fields, field)
	}
	m.hashMu.RUnlock()
	for _, field := range fields {
		get, err := m.Get(ctx, fmt.Sprintf("%s:%s", key, field))
		if err != nil {
			return nil, err
		}
		vals[field] = get.Val()
	}
	return g.NewVar(vals), nil
}

func (m *Memory) HashDel(ctx context.Context, hk, key string) error {
	if err := m.del(ctx, fmt.Sprintf("%s:%s", hk, key)); err != nil {
		return err
	}
	m.hashMu.Lock()
	delete(m.hashFields[hk], key)
	if len(m.hashFields[hk]) == 0 {
		delete(m.hashFields, hk)
	}
	m.hashMu.Unlock()
	return nil
}

func (m *Memory) rememberHashField(hash, field string) {
	m.hashMu.Lock()
	defer m.hashMu.Unlock()
	if m.hashFields[hash] == nil {
		m.hashFields[hash] = make(map[string]struct{})
	}
	m.hashFields[hash][field] = struct{}{}
}

func (m *Memory) ListLPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	m.listMu.Lock()
	defer m.listMu.Unlock()
	list := m.lists[key]
	updated := make([]interface{}, 0, len(list)+len(values))
	for index := len(values) - 1; index >= 0; index-- {
		updated = append(updated, values[index])
	}
	updated = append(updated, list...)
	m.lists[key] = updated
	return int64(len(updated)), nil
}

func (m *Memory) ListRPop(ctx context.Context, key string, count ...int) (*gvar.Var, error) {
	m.listMu.Lock()
	defer m.listMu.Unlock()
	list := m.lists[key]
	if len(list) == 0 {
		return nil, gerror.Newf("cache list %q is empty", key)
	}
	if len(count) == 0 {
		value := list[len(list)-1]
		m.lists[key] = list[:len(list)-1]
		return g.NewVar(value), nil
	}
	n := count[0]
	if n < 0 {
		return nil, gerror.New("list pop count must not be negative")
	}
	if n > len(list) {
		n = len(list)
	}
	values := append([]interface{}(nil), list[len(list)-n:]...)
	m.lists[key] = list[:len(list)-n]
	return g.NewVar(values), nil
}

func (m *Memory) ListRange(ctx context.Context, key string, start, stop int64) (gvar.Vars, error) {
	m.listMu.Lock()
	defer m.listMu.Unlock()
	list := m.lists[key]
	length := int64(len(list))
	if start < 0 {
		start += length
	}
	if stop < 0 {
		stop += length
	}
	if start < 0 {
		start = 0
	}
	if stop >= length {
		stop = length - 1
	}
	if length == 0 || start >= length || stop < start {
		return gvar.Vars{}, nil
	}
	vars := make(gvar.Vars, 0, stop-start+1)
	for _, value := range list[start : stop+1] {
		vars = append(vars, g.NewVar(value))
	}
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
