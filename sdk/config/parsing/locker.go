package parsing

import (
	lockerLib "github.com/mkrss/plus-core/core/v2/locker"
	"github.com/mkrss/plus-core/sdk/v2/config"
	redisLocker "github.com/mkrss/plus-core/sdk/v2/locker/redis"
	"github.com/mkrss/plus-core/sdk/v2/redisclient"
)

func ParseRedisLocker(cfg *config.RedisOptions) (lockerLib.ILocker, error) {
	client, err := redisclient.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return redisLocker.NewRedisWithOwnedClient(client), nil
}
