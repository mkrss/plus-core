package ip

import (
	"sync"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

func TestRateLimiterAppliesPerIPQuota(t *testing.T) {
	limiter := NewRateLimiter(WithSecondLimit(rate.Limit(0)), WithMaxQuota(1), WithBucket(4))
	first := limiter.Get("192.0.2.1")
	if !first.Allow() {
		t.Fatal("first request should have one burst token")
	}
	if first.Allow() {
		t.Fatal("second request should be rate limited")
	}
	if other := limiter.Get("192.0.2.2"); !other.Allow() {
		t.Fatal("a different IP should have an independent bucket")
	}
	if limiter.Get("192.0.2.1") != first {
		t.Fatal("Get should preserve an active IP limiter")
	}
}

func TestRateLimiterBoundsEntriesAndCopiesExclusions(t *testing.T) {
	excluded := []string{"127.0.0.1"}
	limiter := NewRateLimiter(WithBucket(1), WithMaxEntries(1), WithEntryTTL(time.Minute), WithExcludes(excluded))
	excluded[0] = "changed"
	if got := limiter.GetExcludes(); len(got) != 1 || got[0] != "127.0.0.1" {
		t.Fatalf("exclusions=%v", got)
	}
	limiter.Set("ip-one")
	limiter.Set("ip-two")
	limiter.ips[0].Mu.Lock()
	count := len(limiter.ips[0].M)
	limiter.ips[0].Mu.Unlock()
	if count != 1 {
		t.Fatalf("stored IP entries=%d, want max 1", count)
	}
}

func TestRateLimiterConcurrentAccess(t *testing.T) {
	limiter := NewRateLimiter(WithBucket(8), WithMaxEntries(128), WithSecondLimit(100), WithMaxQuota(10))
	var wg sync.WaitGroup
	for n := 0; n < 100; n++ {
		wg.Add(1)
		go func(n int) { defer wg.Done(); ip := "192.0.2." + string(rune('a'+n%20)); limiter.Get(ip).Allow() }(n)
	}
	wg.Wait()
	for _, bucket := range limiter.ips {
		bucket.Mu.Lock()
		count := len(bucket.M)
		bucket.Mu.Unlock()
		if count > limiter.maxPerBucket {
			t.Fatalf("bucket entry count %d exceeds cap %d", count, limiter.maxPerBucket)
		}
	}
}
