package locker

import (
	"context"
	"github.com/go-redsync/redsync/v4"
)

type ILocker interface {
	String() string
	// Redis Sentinel-backed locks can be lost during asynchronous failover.
	// Protect correctness-critical writes with idempotency or fencing at the resource.
	Mutex(ctx context.Context, key string, options ...redsync.Option) *redsync.Mutex
}
