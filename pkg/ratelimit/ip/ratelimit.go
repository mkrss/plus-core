package ip

import (
	"hash/fnv"
	"sync"
	"time"

	"github.com/mkrss/plus-core/pkg/v2"
	"golang.org/x/time/rate"
)

const (
	defaultMaxEntries = 10000
	defaultEntryTTL   = 10 * time.Minute
)

// options of ip limiter.
type options struct {
	Bucket int `json:"bucket"`
	// refilled at rate “r” tokens per second.
	Limit rate.Limit `json:"limit"`
	// It implements a “token bucket” of size “b”
	Burst int `json:"burst"`
	// exclude ip list
	Exclude    []string      `json:"exclude"`
	MaxEntries int           `json:"maxEntries"`
	EntryTTL   time.Duration `json:"entryTTL"`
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

// WithMaxEntries bounds the total number of remembered IP addresses.
func WithMaxEntries(max int) Option {
	return func(o *options) { o.MaxEntries = max }
}

// WithEntryTTL expires an IP limiter after it has been idle for the given duration.
func WithEntryTTL(ttl time.Duration) Option {
	return func(o *options) { o.EntryTTL = ttl }
}

// Option is IpRateLimit option.
type Option func(*options)

// RateLimiter  ip rate limiter
type RateLimiter struct {
	ips          []*pkg.Bucket[*rate.Limiter]
	lastSeen     []map[string]time.Time
	maxPerBucket int
	opts         options
}

func NewRateLimiter(opts ...Option) *RateLimiter {
	opt := options{}
	for _, o := range opts {
		o(&opt)
	}
	opt.Exclude = append([]string(nil), opt.Exclude...)
	if opt.Bucket <= 0 {
		opt.Bucket = 1
	}
	if opt.MaxEntries <= 0 {
		opt.MaxEntries = defaultMaxEntries
	}
	if opt.EntryTTL <= 0 {
		opt.EntryTTL = defaultEntryTTL
	}
	buckets := make([]*pkg.Bucket[*rate.Limiter], opt.Bucket)
	lastSeen := make([]map[string]time.Time, opt.Bucket)
	for i := 0; i < opt.Bucket; i++ {
		buckets[i] = &pkg.Bucket[*rate.Limiter]{
			Mu:  &sync.RWMutex{},
			Idx: i,
			M:   make(map[string]*rate.Limiter),
		}
		lastSeen[i] = make(map[string]time.Time)
	}
	i := &RateLimiter{
		ips:          buckets,
		lastSeen:     lastSeen,
		maxPerBucket: (opt.MaxEntries + opt.Bucket - 1) / opt.Bucket,
		opts:         opt,
	}

	return i
}

// Set creates a new rate limiter and adds it to the ips map,
// using the IP address as the key
func (i *RateLimiter) Set(ip string) *rate.Limiter {
	return i.getLimiter(ip, true)
}

// Get returns the rate limiter for the provided IP address if it exists.
// Otherwise, calls AddIP to add IP address to the map
func (i *RateLimiter) Get(ip string) *rate.Limiter {
	return i.getLimiter(ip, false)
}

func (i *RateLimiter) getLimiter(ip string, replace bool) *rate.Limiter {
	index := i.hashIndex(ip)
	bucket := i.ips[index]
	bucket.Mu.Lock()
	defer bucket.Mu.Unlock()
	now := time.Now()
	if limiter, ok := bucket.M[ip]; ok {
		if now.Sub(i.lastSeen[index][ip]) <= i.opts.EntryTTL && !replace {
			i.lastSeen[index][ip] = now
			return limiter
		}
		delete(bucket.M, ip)
		delete(i.lastSeen[index], ip)
	}
	if len(bucket.M) >= i.maxPerBucket {
		for oldIP := range bucket.M {
			delete(bucket.M, oldIP)
			delete(i.lastSeen[index], oldIP)
			break
		}
	}
	limiter := rate.NewLimiter(i.opts.Limit, i.opts.Burst)
	bucket.M[ip] = limiter
	i.lastSeen[index][ip] = now
	return limiter
}

func (i *RateLimiter) GetExcludes() []string {
	return append([]string(nil), i.opts.Exclude...)
}

// getBucket 根据用户名计算哈希值并映射到桶索引
func (i *RateLimiter) getBucket(key string) *pkg.Bucket[*rate.Limiter] {
	index := i.hashIndex(key)
	return i.ips[index]
}

func (i *RateLimiter) hashIndex(key string) int {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(key))
	return int(hash.Sum32() % uint32(len(i.ips)))
}
