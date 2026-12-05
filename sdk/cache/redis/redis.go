package redis

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/redis/go-redis/v9"
)

// NewRedis redis模式
func NewRedis(client *redis.Client, options *redis.Options) (*Redis, error) {
	ownsClient := false
	if client == nil {
		if options == nil {
			return nil, gerror.New("redis options are nil")
		}
		client = redis.NewClient(options)
		ownsClient = true
	}
	return newRedis(client, ownsClient)
}

// NewRedisFromClient wraps a shared client. The caller remains responsible for closing it.
func NewRedisFromClient(client *redis.Client) (*Redis, error) {
	return newRedis(client, false)
}

// NewRedisWithOwnedClient wraps a client and closes it when the cache is closed.
func NewRedisWithOwnedClient(client *redis.Client) (*Redis, error) {
	return newRedis(client, true)
}

func newRedis(client *redis.Client, ownsClient bool) (*Redis, error) {
	if client == nil {
		return nil, gerror.New("redis client is nil")
	}
	r := &Redis{
		client:     client,
		ownsClient: ownsClient,
	}
	err := r.connect()
	if err != nil {
		if ownsClient {
			_ = client.Close()
		}
		return nil, err
	}
	return r, nil
}

// Redis cache implement
type Redis struct {
	client     *redis.Client
	ownsClient bool
}

func (*Redis) String() string {
	return "redis"
}

// connect connect test
func (r *Redis) connect() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := r.client.Ping(ctx).Result()
	return err
}

// Close closes the Redis client when this cache owns it.
func (r *Redis) Close() error {
	if r.ownsClient {
		return r.client.Close()
	}
	return nil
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

// SetIfNotExist atomically claims a key until duration expires.
func (r *Redis) SetIfNotExist(ctx context.Context, key string, val interface{}, duration time.Duration) (bool, error) {
	return r.client.SetNX(ctx, key, val, duration).Result()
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
