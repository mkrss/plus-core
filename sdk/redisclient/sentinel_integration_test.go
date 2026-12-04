package redisclient_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-redsync/redsync/v4"
	"github.com/gogf/gf/v2/database/gredis"
	coreBucket "github.com/mkrss/plus-core/sdk/v2/bucket"
	"github.com/mkrss/plus-core/sdk/v2/config"
	"github.com/mkrss/plus-core/sdk/v2/config/parsing"
	"github.com/mkrss/plus-core/sdk/v2/redisclient"
	redis "github.com/redis/go-redis/v9"
)

func TestRedisSentinelIntegration(t *testing.T) {
	cfg := redisSentinelTestConfig(t)
	ctx := context.Background()
	keyPrefix := fmt.Sprintf("plus-core:sentinel-integration:%d", time.Now().UnixNano())

	client, err := redisclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	t.Cleanup(func() {
		_ = client.Del(ctx,
			keyPrefix+":native",
			keyPrefix+":hash",
			keyPrefix+":same-as-hash-field",
			keyPrefix+":failover",
			keyPrefix+":after-failover",
			keyPrefix+":lock",
			keyPrefix+":shared",
			keyPrefix+":shared-lock",
			keyPrefix+":native-after-failover",
			keyPrefix+":gf-after-failover",
			keyPrefix+":post-failover-lock",
		).Err()
	})
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("go-redis Sentinel client ping: %v", err)
	}
	assertBadRedisCredentialsFail(t, cfg)

	// Exercise the native cache parser, including DB selection and data-node auth.
	nativeCache, err := parsing.ParseRedisCache(cfg)
	if err != nil {
		t.Fatalf("parse native Redis cache: %v", err)
	}
	t.Cleanup(func() { _ = nativeCache.(io.Closer).Close() })
	nativeKey := keyPrefix + ":native"
	if err := nativeCache.Set(ctx, nativeKey, "native-ok", 60); err != nil {
		t.Fatalf("native cache SET: %v", err)
	}
	got, err := nativeCache.Get(ctx, nativeKey)
	if err != nil || got.String() != "native-ok" {
		t.Fatalf("native cache GET = %v, %v; want native-ok", got, err)
	}
	dbZeroConfig := *cfg
	dbZeroConfig.Db = 0
	dbZeroClient, err := redisclient.NewClient(&dbZeroConfig)
	if err != nil {
		t.Fatalf("create DB 0 Sentinel client: %v", err)
	}
	if err := dbZeroClient.Get(ctx, nativeKey).Err(); !errors.Is(err, redis.Nil) {
		_ = dbZeroClient.Close()
		t.Fatalf("GET key from DB 0 = %v; want redis.Nil", err)
	}
	_ = dbZeroClient.Close()

	// Exercise GoFrame gredis Sentinel discovery and confirm HashDel does not
	// consume an unrelated list element whose key equals the hash field.
	gfCache, err := parsing.ParseGredisCache(cfg)
	if err != nil {
		t.Fatalf("parse GoFrame Redis cache: %v", err)
	}
	t.Cleanup(func() { _ = gfCache.(io.Closer).Close() })
	hashKey := keyPrefix + ":hash"
	listKey := keyPrefix + ":same-as-hash-field"
	if _, err := gfCache.HashSet(ctx, hashKey, map[string]interface{}{listKey: "hash-value"}); err != nil {
		t.Fatalf("GoFrame cache HSET: %v", err)
	}
	if _, err := gfCache.ListLPush(ctx, listKey, "keep-me"); err != nil {
		t.Fatalf("GoFrame cache LPUSH: %v", err)
	}
	if err := gfCache.HashDel(ctx, hashKey, listKey); err != nil {
		t.Fatalf("GoFrame cache HDEL: %v", err)
	}
	listValues, err := gfCache.ListRange(ctx, listKey, 0, -1)
	if err != nil || len(listValues) != 1 || listValues[0].String() != "keep-me" {
		t.Fatalf("list after HDEL = %v, %v; want [keep-me]", listValues, err)
	}

	// Exercise the redsync adapter with the Sentinel-backed client.
	locker, err := parsing.ParseRedisLocker(cfg)
	if err != nil {
		t.Fatalf("parse Redis locker: %v", err)
	}
	t.Cleanup(func() { _ = locker.(io.Closer).Close() })
	mutex := locker.Mutex(ctx, keyPrefix+":lock", redsync.WithExpiry(5*time.Second), redsync.WithTries(1))
	if err := mutex.LockContext(ctx); err != nil {
		t.Fatalf("acquire Sentinel-backed lock: %v", err)
	}
	if owned, err := mutex.UnlockContext(ctx); err != nil || !owned {
		t.Fatalf("release Sentinel-backed lock = %v, %v; want true, nil", owned, err)
	}
	bucketMutex := locker.Mutex(ctx, keyPrefix+":lock")
	safeBucket := coreBucket.NewRedis(keyPrefix+":bucket", bucketMutex, client, true)
	if _, err := safeBucket.Set(ctx, "field", "bucket-value"); err != nil {
		t.Fatalf("safe Redis bucket SET: %v", err)
	}
	if value, err := safeBucket.Get(ctx, "field"); err != nil || value != "bucket-value" {
		t.Fatalf("safe Redis bucket GET = %q, %v; want bucket-value", value, err)
	}
	sharedCache, err := parsing.ParseRedisCacheWithClient(client)
	if err != nil {
		t.Fatalf("parse cache with shared client: %v", err)
	}
	sharedLocker, err := parsing.ParseRedisLockerWithClient(client)
	if err != nil {
		t.Fatalf("parse locker with shared client: %v", err)
	}
	if err := sharedCache.Set(ctx, keyPrefix+":shared", "shared-pool", 60); err != nil {
		t.Fatalf("write through shared cache: %v", err)
	}
	sharedMutex := sharedLocker.Mutex(ctx, keyPrefix+":shared-lock", redsync.WithTries(1))
	if err := sharedMutex.LockContext(ctx); err != nil {
		t.Fatalf("lock through shared client: %v", err)
	}
	if owned, err := sharedMutex.UnlockContext(ctx); err != nil || !owned {
		t.Fatalf("unlock through shared client = %v, %v; want true, nil", owned, err)
	}
	if err := sharedCache.(io.Closer).Close(); err != nil {
		t.Fatalf("close shared cache wrapper: %v", err)
	}
	if err := sharedLocker.(io.Closer).Close(); err != nil {
		t.Fatalf("close shared locker wrapper: %v", err)
	}
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("shared wrappers closed their caller-owned client: %v", err)
	}

	// Force a promotion after WAIT confirms the write has reached one replica.
	valueKey := keyPrefix + ":failover"
	if err := client.Set(ctx, valueKey, "replicated-value", 0).Err(); err != nil {
		t.Fatalf("write failover fixture: %v", err)
	}
	if replicas, err := client.Wait(ctx, 1, 5000).Result(); err != nil || replicas < 1 {
		t.Fatalf("WAIT replicas = %d, %v; want at least one replica", replicas, err)
	}

	sentinelAddrs := splitSentinelAddresses(cfg.Address)
	sentinel := redis.NewSentinelClient(&redis.Options{
		Addr:     sentinelAddrs[0],
		Password: cfg.SentinelPass,
	})
	t.Cleanup(func() { _ = sentinel.Close() })
	masterBefore, err := sentinel.GetMasterAddrByName(ctx, cfg.MasterName).Result()
	if err != nil {
		t.Fatalf("get current Sentinel master: %v", err)
	}
	if err := sentinel.Failover(ctx, cfg.MasterName).Err(); err != nil {
		t.Fatalf("request Sentinel failover: %v", err)
	}

	failoverCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	for {
		masterAfter, masterErr := sentinel.GetMasterAddrByName(failoverCtx, cfg.MasterName).Result()
		value, valueErr := client.Get(failoverCtx, valueKey).Result()
		if masterErr == nil && valueErr == nil && value == "replicated-value" && !sameAddress(masterBefore, masterAfter) {
			break
		}
		select {
		case <-failoverCtx.Done():
			t.Fatalf("Sentinel failover did not restore data access: master %v -> %v (err %v), GET %q (err %v)", masterBefore, masterAfter, masterErr, value, valueErr)
		case <-time.After(250 * time.Millisecond):
		}
	}
	if err := client.Set(failoverCtx, keyPrefix+":after-failover", "ok", time.Minute).Err(); err != nil {
		t.Fatalf("write after Sentinel failover: %v", err)
	}
	if err := nativeCache.Set(failoverCtx, keyPrefix+":native-after-failover", "native-ok", 60); err != nil {
		t.Fatalf("native cache write after Sentinel failover: %v", err)
	}
	if err := gfCache.Set(failoverCtx, keyPrefix+":gf-after-failover", "gredis-ok", 60); err != nil {
		t.Fatalf("GoFrame cache write after Sentinel failover: %v", err)
	}
	postFailoverMutex := locker.Mutex(failoverCtx, keyPrefix+":post-failover-lock", redsync.WithTries(1))
	if err := postFailoverMutex.LockContext(failoverCtx); err != nil {
		t.Fatalf("acquire lock after Sentinel failover: %v", err)
	}
	if owned, err := postFailoverMutex.UnlockContext(failoverCtx); err != nil || !owned {
		t.Fatalf("release lock after Sentinel failover = %v, %v; want true, nil", owned, err)
	}
}

func assertBadRedisCredentialsFail(t *testing.T, cfg *config.RedisOptions) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	wrongSentinelPassword := *cfg
	wrongSentinelPassword.SentinelPass += "-incorrect"
	client, err := redisclient.NewClient(&wrongSentinelPassword)
	if err != nil {
		t.Fatalf("create client with incorrect Sentinel password: %v", err)
	}
	if err := client.Ping(ctx).Err(); err == nil {
		_ = client.Close()
		t.Fatal("Sentinel accepted incorrect credentials")
	}
	_ = client.Close()

	wrongDataPassword := *cfg
	wrongDataPassword.Pass += "-incorrect"
	client, err = redisclient.NewClient(&wrongDataPassword)
	if err != nil {
		t.Fatalf("create client with incorrect data-node password: %v", err)
	}
	if err := client.Ping(ctx).Err(); err == nil {
		_ = client.Close()
		t.Fatal("Redis data node accepted incorrect credentials")
	}
	_ = client.Close()
}

func redisSentinelTestConfig(t *testing.T) *config.RedisOptions {
	t.Helper()
	addresses := strings.TrimSpace(os.Getenv("PLUS_CORE_REDIS_TEST_SENTINEL_ADDRS"))
	if addresses == "" {
		if os.Getenv("PLUS_CORE_REDIS_TEST_ADDR") != "" {
			t.Skip("set PLUS_CORE_REDIS_TEST_SENTINEL_ADDRS to run Sentinel integration tests")
		}
		t.Skip("set PLUS_CORE_REDIS_TEST_ADDR and PLUS_CORE_REDIS_TEST_SENTINEL_ADDRS to run Redis integration tests")
	}
	masterName := strings.TrimSpace(os.Getenv("PLUS_CORE_REDIS_TEST_MASTER_NAME"))
	if masterName == "" {
		masterName = "plus-core-test"
	}
	db := 0
	if rawDB := strings.TrimSpace(os.Getenv("PLUS_CORE_REDIS_TEST_DB")); rawDB != "" {
		var err error
		db, err = strconv.Atoi(rawDB)
		if err != nil {
			t.Fatalf("invalid PLUS_CORE_REDIS_TEST_DB: %v", err)
		}
	}
	return &config.RedisOptions{Config: gredis.Config{
		Address:      addresses,
		MasterName:   masterName,
		User:         os.Getenv("PLUS_CORE_REDIS_TEST_USERNAME"),
		Pass:         os.Getenv("PLUS_CORE_REDIS_TEST_PASSWORD"),
		SentinelUser: os.Getenv("PLUS_CORE_REDIS_TEST_SENTINEL_USERNAME"),
		SentinelPass: os.Getenv("PLUS_CORE_REDIS_TEST_SENTINEL_PASSWORD"),
		Db:           db,
		Protocol:     3,
		DialTimeout:  3 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		WaitTimeout:  3 * time.Second,
	}, PoolSize: 8}
}

func splitSentinelAddresses(addresses string) []string {
	parts := strings.Split(addresses, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			result = append(result, part)
		}
	}
	return result
}

func sameAddress(left, right []string) bool {
	return len(left) == 2 && len(right) == 2 && left[0] == right[0] && left[1] == right[1]
}
