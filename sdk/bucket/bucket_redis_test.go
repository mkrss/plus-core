package bucket

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/redis/go-redis/v9"
)

type Item struct {
	ActiveT      int64  `json:"active_t"`
	AgentID      int64  `json:"agent_id"`
	Chips        int64  `json:"chips"`
	Chips2SQLT   int64  `json:"chips2sql_t"`
	ChipsChangeT int64  `json:"chips_change_t"`
	UserTag      string `json:"user_tag"`
}

type redisTestValue struct {
	Table string
	Key   string
	Val   string
}

func newRedisTestClient(t *testing.T) *redis.Client {
	t.Helper()
	addr := strings.TrimSpace(os.Getenv("PLUS_CORE_REDIS_TEST_ADDR"))
	if addr == "" {
		t.Fatal("PLUS_CORE_REDIS_TEST_ADDR is required; run tests/redis-sentinel/run-integration.sh")
	}
	db := 0
	if rawDB := os.Getenv("PLUS_CORE_REDIS_TEST_DB"); rawDB != "" {
		parsedDB, err := strconv.Atoi(rawDB)
		if err != nil {
			t.Fatalf("invalid PLUS_CORE_REDIS_TEST_DB: %v", err)
		}
		db = parsedDB
	}
	var client *redis.Client
	if sentinelAddrs := splitAddresses(os.Getenv("PLUS_CORE_REDIS_TEST_SENTINEL_ADDRS")); len(sentinelAddrs) > 0 {
		masterName := strings.TrimSpace(os.Getenv("PLUS_CORE_REDIS_TEST_MASTER_NAME"))
		if masterName == "" {
			masterName = "plus-core-test"
		}
		client = redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:       masterName,
			SentinelAddrs:    sentinelAddrs,
			SentinelUsername: os.Getenv("PLUS_CORE_REDIS_TEST_SENTINEL_USERNAME"),
			SentinelPassword: os.Getenv("PLUS_CORE_REDIS_TEST_SENTINEL_PASSWORD"),
			Username:         os.Getenv("PLUS_CORE_REDIS_TEST_USERNAME"),
			Password:         os.Getenv("PLUS_CORE_REDIS_TEST_PASSWORD"),
			DB:               db,
			Protocol:         3,
		})
	} else {
		client = redis.NewClient(&redis.Options{
			Addr:     addr,
			Username: os.Getenv("PLUS_CORE_REDIS_TEST_USERNAME"),
			Password: os.Getenv("PLUS_CORE_REDIS_TEST_PASSWORD"),
			DB:       db,
		})
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func splitAddresses(addresses string) []string {
	parts := strings.Split(addresses, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			result = append(result, part)
		}
	}
	return result
}

func newRedisTestTable(t *testing.T, client *redis.Client) string {
	t.Helper()
	table := fmt.Sprintf("plus-core:test:%s:%d", t.Name(), time.Now().UnixNano())
	t.Cleanup(func() { _ = client.Del(context.Background(), table).Err() })
	return table
}

func TestSet(t *testing.T) {
	client := newRedisTestClient(t)
	table := newRedisTestTable(t, client)
	sync := redsync.New(goredis.NewPool(client))
	item := Item{
		ActiveT:      1701245434,
		AgentID:      3540,
		Chips:        100000,
		Chips2SQLT:   1701244586,
		ChipsChangeT: 1701245440,
		UserTag:      "g2gCbQAAABgyMDIzMTEyOTA0MTA0MDI5NzY1MzA5NTRhBA==",
	}
	item1 := Item{AgentID: 3540}
	var tests = []redisTestValue{
		{Table: table, Key: "123456", Val: gconv.String(item)},
		{Table: table, Key: "123457", Val: gconv.String(item1)},
	}
	seedRedisTestValues(t, client, table, tests)
	for i, test := range tests {
		key := fmt.Sprintf("%s:%d", test.Table, i)
		r := NewRedis(test.Table, sync.NewMutex(key, redsync.WithRetryDelay(60*time.Second)), client, false)
		ctx := context.Background()
		set, err := r.Set(ctx, test.Key, test.Val)
		if err != nil {
			t.Error(`r.Set fail`, test.Table, test.Key, test.Val, err.Error())
		}
		t.Log("set result:", set)
		val, err := r.Get(ctx, test.Key)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}
		if test.Val != val {
			t.Error(`get result fail`, test.Val, val)
		}
		var res Item
		err = json.Unmarshal([]byte(val), &res)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}
		t.Log("json.Unmarshal result:", res.AgentID)
	}
}

func TestGet(t *testing.T) {
	client := newRedisTestClient(t)
	table := newRedisTestTable(t, client)
	sync := redsync.New(goredis.NewPool(client))
	item := Item{
		ActiveT:      1701245434,
		AgentID:      3540,
		Chips:        100000,
		Chips2SQLT:   1701244586,
		ChipsChangeT: 1701245440,
		UserTag:      "g2gCbQAAABgyMDIzMTEyOTA0MTA0MDI5NzY1MzA5NTRhBA==",
	}
	item1 := Item{AgentID: 3540}
	var tests = []redisTestValue{
		{Table: table, Key: "123456", Val: gconv.String(item)},
		{Table: table, Key: "123457", Val: gconv.String(item1)},
	}
	seedRedisTestValues(t, client, table, tests)
	for i, test := range tests {
		key := fmt.Sprintf("%s:%d", test.Table, i)
		r := NewRedis(test.Table, sync.NewMutex(key, redsync.WithRetryDelay(60*time.Second)), client, false)
		ctx := context.Background()
		val, err := r.Get(ctx, test.Key)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}
		if test.Val != val {
			t.Error(`get result fail`, test.Val, val)
		}
		var res Item
		err = json.Unmarshal([]byte(val), &res)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}
		t.Log("json.Unmarshal result:", res.AgentID)
	}
}

func TestHas(t *testing.T) {
	client := newRedisTestClient(t)
	table := newRedisTestTable(t, client)
	sync := redsync.New(goredis.NewPool(client))
	item := Item{
		ActiveT:      1701245434,
		AgentID:      3540,
		Chips:        100000,
		Chips2SQLT:   1701244586,
		ChipsChangeT: 1701245440,
		UserTag:      "g2gCbQAAABgyMDIzMTEyOTA0MTA0MDI5NzY1MzA5NTRhBA==",
	}
	item1 := Item{AgentID: 3540}
	var tests = []redisTestValue{
		{Table: table, Key: "123456", Val: gconv.String(item)},
		{Table: table, Key: "123457", Val: gconv.String(item1)},
	}
	seedRedisTestValues(t, client, table, tests)
	for i, test := range tests {
		key := fmt.Sprintf("%s:%d", test.Table, i)
		r := NewRedis(test.Table, sync.NewMutex(key, redsync.WithRetryDelay(60*time.Second)), client, false)
		ctx := context.Background()
		val, err := r.Has(ctx, test.Key)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}

		t.Log("r.Has result:", val)
	}
}

func TestDel(t *testing.T) {
	client := newRedisTestClient(t)
	table := newRedisTestTable(t, client)
	sync := redsync.New(goredis.NewPool(client))
	item := Item{
		ActiveT:      1701245434,
		AgentID:      3540,
		Chips:        100000,
		Chips2SQLT:   1701244586,
		ChipsChangeT: 1701245440,
		UserTag:      "g2gCbQAAABgyMDIzMTEyOTA0MTA0MDI5NzY1MzA5NTRhBA==",
	}
	item1 := Item{AgentID: 3540}
	var tests = []redisTestValue{
		{Table: table, Key: "123456", Val: gconv.String(item)},
		{Table: table, Key: "123457", Val: gconv.String(item1)},
	}
	seedRedisTestValues(t, client, table, tests)
	for i, test := range tests {
		key := fmt.Sprintf("%s:%d", test.Table, i)
		r := NewRedis(test.Table, sync.NewMutex(key, redsync.WithRetryDelay(60*time.Second)), client, false)
		ctx := context.Background()
		val, err := r.Del(ctx, test.Key)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}

		t.Log("r.Del result:", val)
	}
}

func TestLen(t *testing.T) {
	client := newRedisTestClient(t)
	table := newRedisTestTable(t, client)
	sync := redsync.New(goredis.NewPool(client))
	item := Item{
		ActiveT:      1701245434,
		AgentID:      3540,
		Chips:        100000,
		Chips2SQLT:   1701244586,
		ChipsChangeT: 1701245440,
		UserTag:      "g2gCbQAAABgyMDIzMTEyOTA0MTA0MDI5NzY1MzA5NTRhBA==",
	}
	item1 := Item{AgentID: 3540}
	var tests = []redisTestValue{
		{Table: table, Key: "123456", Val: gconv.String(item)},
		{Table: table, Key: "123457", Val: gconv.String(item1)},
	}
	seedRedisTestValues(t, client, table, tests)
	for i, test := range tests {
		key := fmt.Sprintf("%s:%d", test.Table, i)
		r := NewRedis(test.Table, sync.NewMutex(key, redsync.WithRetryDelay(60*time.Second)), client, false)
		ctx := context.Background()
		val, err := r.Len(ctx)
		if err != nil {
			t.Error(`r.Get fail`, test.Table, test.Key, test.Val, err.Error())
		}

		t.Log("r.Len result:", val)
	}
}

func seedRedisTestValues(t *testing.T, client *redis.Client, table string, values []redisTestValue) {
	t.Helper()
	ctx := context.Background()
	for _, value := range values {
		if err := client.HSet(ctx, table, value.Key, value.Val).Err(); err != nil {
			t.Fatalf("seed Redis integration test data: %v", err)
		}
	}
}
