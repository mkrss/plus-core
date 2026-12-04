package redis

import (
	"context"

	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	redisLib "github.com/redis/go-redis/v9"
)

// NewRedis 初始化locker
func NewRedis(c *redsync.Redsync) *Redis {
	return &Redis{
		client: c,
	}
}

type Redis struct {
	client *redsync.Redsync
	close  func() error
}

// NewRedisWithClient wraps a shared go-redis client. The caller retains ownership.
func NewRedisWithClient(client redisLib.UniversalClient) *Redis {
	return &Redis{client: redsync.New(goredis.NewPool(client))}
}

// NewRedisWithOwnedClient wraps a go-redis client and closes it with the locker.
func NewRedisWithOwnedClient(client redisLib.UniversalClient) *Redis {
	redisLocker := NewRedisWithClient(client)
	redisLocker.close = client.Close
	return redisLocker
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

// Close closes the wrapped go-redis client when this locker owns it.
func (r *Redis) Close() error {
	if r.close != nil {
		return r.close()
	}
	return nil
}
