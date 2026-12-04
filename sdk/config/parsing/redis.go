package parsing

import (
	"github.com/gogf/gf/v2/errors/gerror"
	cacheLib "github.com/mkrss/plus-core/core/v2/cache"
	lockerLib "github.com/mkrss/plus-core/core/v2/locker"
	redisCache "github.com/mkrss/plus-core/sdk/v2/cache/redis"
	redisLocker "github.com/mkrss/plus-core/sdk/v2/locker/redis"
	"github.com/redis/go-redis/v9"
)

// ParseRedisCacheWithClient wraps a caller-owned client so the cache can share
// its connection pool with other Redis components.
func ParseRedisCacheWithClient(client *redis.Client) (cacheLib.ICache, error) {
	if client == nil {
		return nil, gerror.New("redis client is nil")
	}
	return redisCache.NewRedisFromClient(client)
}

// ParseRedisLockerWithClient wraps a caller-owned client so the locker can
// share its connection pool with other Redis components.
func ParseRedisLockerWithClient(client *redis.Client) (lockerLib.ILocker, error) {
	if client == nil {
		return nil, gerror.New("redis client is nil")
	}
	return redisLocker.NewRedisWithClient(client), nil
}
