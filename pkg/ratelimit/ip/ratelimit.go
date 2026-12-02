package ip

import (
	"sync"

	"github.com/jxo-me/plus-core/pkg/v2"
	"golang.org/x/time/rate"
)

// options of ip limiter.
type options struct {
	Bucket int `json:"bucket"`
	// refilled at rate “r” tokens per second.
	Limit rate.Limit `json:"limit"`
	// It implements a “token bucket” of size “b”
	Burst int `json:"burst"`
	// exclude ip list
	Exclude []string `json:"exclude"`
}

// WithSecondLimit with Limit is represented as number of events per second.
func WithSecondLimit(perSecond rate.Limit) Option {
	return func(o *options) {
		o.Limit = perSecond
	}
}

// WithMaxQuota bursts of at most b tokens.
func WithMaxQuota(max int) Option {
	return func(o *options) {
		o.Burst = max
	}
}

// WithExcludes bursts of at most b tokens.
func WithExcludes(ips []string) Option {
	return func(o *options) {
		o.Exclude = ips
	}
}

// WithBucket max bucket num.
func WithBucket(size int) Option {
	return func(o *options) {
		o.Bucket = size
	}
}

// Option is IpRateLimit option.
type Option func(*options)

// RateLimiter  ip rate limiter
type RateLimiter struct {
	ips  []*pkg.Bucket[*rate.Limiter]
	opts options
}

func NewRateLimiter(opts ...Option) *RateLimiter {
	opt := options{}
	for _, o := range opts {
		o(&opt)
	}
	if opt.Bucket == 0 {
		opt.Bucket = 1
	}
	buckets := make([]*pkg.Bucket[*rate.Limiter], opt.Bucket)
	for i := 0; i < opt.Bucket; i++ {
		buckets[i] = &pkg.Bucket[*rate.Limiter]{
			Mu:  &sync.RWMutex{},
			Idx: i,
			M:   make(map[string]*rate.Limiter),
		}
	}
	i := &RateLimiter{
		ips:  buckets,
		opts: opt,
	}

	return i
}

// Set creates a new rate limiter and adds it to the ips map,
// using the IP address as the key
func (i *RateLimiter) Set(ip string) *rate.Limiter {
	limiter := rate.NewLimiter(i.opts.Limit, i.opts.Burst)
	bucket := i.getBucket(ip)
	bucket.Set(ip, limiter)

	return limiter
}

// Get returns the rate limiter for the provided IP address if it exists.
// Otherwise, calls AddIP to add IP address to the map
func (i *RateLimiter) Get(ip string) *rate.Limiter {
	bucket := i.getBucket(ip)
	if !bucket.Has(ip) {
		limiter := rate.NewLimiter(i.opts.Limit, i.opts.Burst)
		bucket.Set(ip, limiter)
		return limiter
	}

	return bucket.Get(ip)
}

func (i *RateLimiter) GetExcludes() []string {
	return i.opts.Exclude
}

// getBucket 根据用户名计算哈希值并映射到桶索引
func (i *RateLimiter) getBucket(key string) *pkg.Bucket[*rate.Limiter] {
	index := i.hashIndex(key)
	return i.ips[index]
}

func (i *RateLimiter) hashIndex(key string) int {
	hash := 0
	for _, ch := range key {
		hash = int(ch)
	}

	return hash % len(i.ips)
}
