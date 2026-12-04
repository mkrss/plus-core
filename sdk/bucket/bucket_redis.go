package bucket

import (
	"context"
	"time"

	"github.com/go-redsync/redsync/v4"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/redis/go-redis/v9"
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
	if b.Mu == nil {
		return gerror.New("safe Redis bucket requires a mutex")
	}
	return b.Mu.LockContext(ctx)
}

// Unlock releases the Redis bucket lock. Use UnlockWithError when the caller
// needs to observe release failures.
func (b *Redis) Unlock(ctx context.Context) {
	_ = b.UnlockWithError(ctx)
}

// UnlockWithError releases the Redis bucket lock and reports whether the lock
// was still owned by this client.
func (b *Redis) UnlockWithError(ctx context.Context) error {
	if b.Mu == nil {
		return gerror.New("safe Redis bucket requires a mutex")
	}
	owned, err := b.Mu.UnlockContext(ctx)
	if err != nil {
		return err
	}
	if !owned {
		return gerror.New("Redis bucket lock is no longer owned")
	}
	return nil
}

func (b *Redis) Set(ctx context.Context, field string, value string) (count int64, err error) {
	release, err := b.lock(ctx)
	if err != nil {
		return 0, err
	}
	defer mergeUnlockError(&err, release)

	return b.Store.HSet(ctx, b.Table, field, value).Result()
}

func (b *Redis) Del(ctx context.Context, field string) (count int64, err error) {
	release, err := b.lock(ctx)
	if err != nil {
		return 0, err
	}
	defer mergeUnlockError(&err, release)

	return b.Store.HDel(ctx, b.Table, field).Result()
}

func (b *Redis) Get(ctx context.Context, field string) (value string, err error) {
	release, err := b.lock(ctx)
	if err != nil {
		return "", err
	}
	defer mergeUnlockError(&err, release)

	return b.Store.HGet(ctx, b.Table, field).Result()
}

func (b *Redis) Len(ctx context.Context) (length int64, err error) {
	release, err := b.lock(ctx)
	if err != nil {
		return 0, err
	}
	defer mergeUnlockError(&err, release)

	return b.Store.HLen(ctx, b.Table).Result()
}

func (b *Redis) Has(ctx context.Context, field string) (exists bool, err error) {
	release, err := b.lock(ctx)
	if err != nil {
		return false, err
	}
	defer mergeUnlockError(&err, release)

	return b.Store.HExists(ctx, b.Table, field).Result()
}

func (b *Redis) All(ctx context.Context) (values map[string]string, err error) {
	release, err := b.lock(ctx)
	if err != nil {
		return nil, err
	}
	defer mergeUnlockError(&err, release)

	return b.Store.HGetAll(ctx, b.Table).Result()
}

func (b *Redis) lock(ctx context.Context) (func() error, error) {
	if !b.Safe {
		return func() error { return nil }, nil
	}
	if b.Mu == nil {
		return nil, gerror.New("safe Redis bucket requires a mutex")
	}
	if err := b.Lock(ctx); err != nil {
		return nil, err
	}
	return func() error {
		unlockCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		return b.UnlockWithError(unlockCtx)
	}, nil
}

func mergeUnlockError(err *error, release func() error) {
	if releaseErr := release(); *err == nil && releaseErr != nil {
		*err = releaseErr
	}
}
