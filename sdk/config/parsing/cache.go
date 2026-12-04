package parsing

import (
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
	cacheLib "github.com/mkrss/plus-core/core/v2/cache"
	redisLib "github.com/mkrss/plus-core/sdk/v2/cache/gredis"
	"github.com/mkrss/plus-core/sdk/v2/cache/memory"
	redis2 "github.com/mkrss/plus-core/sdk/v2/cache/redis"
	"github.com/mkrss/plus-core/sdk/v2/config"
	"github.com/mkrss/plus-core/sdk/v2/redisclient"
)

func ParseRedisCache(cfg *config.RedisOptions) (cacheLib.ICache, error) {
	client, err := redisclient.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return redis2.NewRedisWithOwnedClient(client)
}

func ParseGredisCache(cfg *config.RedisOptions) (cacheLib.ICache, error) {
	if err := redisclient.ValidateConfig(cfg); err != nil {
		return nil, err
	}
	redis, err := gredis.New(&cfg.Config)
	if err != nil {
		return nil, err
	}
	r, err := redisLib.NewOwnedGredis(redis)
	if err != nil {
		return nil, err
	}

	return r, nil
}

func ParseMemoryCache(cfg *config.MemoryOptions) (cacheLib.ICache, error) {
	return memory.NewMemory(), nil
}
