package memory

import (
	"context"
	"testing"
	"time"
)

func TestMemory_Get(t *testing.T) {
	ctx := context.Background()
	cache := NewMemory()
	_ = cache.Set(ctx, "key", "value", 60)
	value, err := cache.Get(ctx, "key")
	if err != nil || value.String() != "value" {
		t.Fatalf("Get = %v, %v", value, err)
	}
}

func TestMemoryHashAndListOperations(t *testing.T) {
	ctx := context.Background()
	cache := NewMemory()
	if _, err := cache.HashSet(ctx, "profile", map[string]interface{}{"name": "Ada", "role": "admin"}); err != nil {
		t.Fatal(err)
	}
	if length, err := cache.HashLen(ctx, "profile"); err != nil || length != 2 {
		t.Fatalf("HashLen=%d, %v", length, err)
	}
	all, err := cache.HashGetAll(ctx, "profile")
	if err != nil || all.Map()["name"] != "Ada" {
		t.Fatalf("HashGetAll=%v, %v", all, err)
	}
	if err := cache.HashDel(ctx, "profile", "role"); err != nil {
		t.Fatal(err)
	}
	if length, err := cache.HashLen(ctx, "profile"); err != nil || length != 1 {
		t.Fatalf("HashLen after delete=%d, %v", length, err)
	}
	if _, err := cache.ListLPush(ctx, "jobs", "a", "b"); err != nil {
		t.Fatal(err)
	}
	values, err := cache.ListRange(ctx, "jobs", 0, -1)
	if err != nil || len(values) != 2 || values[0].String() != "b" || values[1].String() != "a" {
		t.Fatalf("ListRange=%v, %v", values, err)
	}
	popped, err := cache.ListRPop(ctx, "jobs")
	if err != nil || popped.String() != "a" {
		t.Fatalf("ListRPop=%v, %v", popped, err)
	}
}

func TestMemoryAtomicClaimAndCounterExpiry(t *testing.T) {
	ctx := context.Background()
	cache := NewMemory()
	claimed, err := cache.SetIfNotExist(ctx, "claim", 1, time.Minute)
	if err != nil || !claimed {
		t.Fatalf("first claim=%v, %v", claimed, err)
	}
	claimed, err = cache.SetIfNotExist(ctx, "claim", 1, time.Minute)
	if err != nil || claimed {
		t.Fatalf("second claim=%v, %v", claimed, err)
	}
	if err := cache.Set(ctx, "counter", 0, 1); err != nil {
		t.Fatal(err)
	}
	if value, err := cache.Increase(ctx, "counter"); err != nil || value != 1 {
		t.Fatalf("Increase=%d, %v", value, err)
	}
	if err := cache.Expire(ctx, "counter", time.Millisecond); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if _, err := cache.Get(ctx, "counter"); err == nil {
		t.Fatal("expected expired counter to be absent")
	}
}
