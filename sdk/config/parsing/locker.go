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
