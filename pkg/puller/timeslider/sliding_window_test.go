package timeslider

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testConfig() SlidingWindowConfig {
	return SlidingWindowConfig{WindowSize: 10 * time.Minute, Concurrency: 2, RetryPolicy: RetryPolicy{}, TimeoutPerWindow: time.Second}
}

func TestSlidingWindowRejectsInvalidBoundsAndConfig(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	valid := testConfig()
	cases := []struct {
		name       string
		start, end time.Time
		config     SlidingWindowConfig
	}{
		{"equal bounds", start, start, valid},
		{"reversed bounds", start.Add(time.Minute), start, valid},
		{"zero window", start, start.Add(time.Minute), func() SlidingWindowConfig { c := valid; c.WindowSize = 0; return c }()},
		{"zero concurrency", start, start.Add(time.Minute), func() SlidingWindowConfig { c := valid; c.Concurrency = 0; return c }()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := SlidingWindow(context.Background(), tc.start, tc.end, tc.config, func(context.Context, time.Time, time.Time) ([]interface{}, error) { return nil, nil })
			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestSlidingWindowIncludesPartialFinalWindow(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(25 * time.Minute)
	config := testConfig()
	config.Concurrency = 1
	var windows [][2]time.Time
	results, err := SlidingWindow(context.Background(), start, end, config, func(_ context.Context, from, to time.Time) ([]interface{}, error) {
		windows = append(windows, [2]time.Time{from, to})
		return []interface{}{from.Format(time.RFC3339)}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(windows) != 3 || len(results) != 3 {
		t.Fatalf("windows/results = %d/%d, want 3/3", len(windows), len(results))
	}
	if !windows[0][0].Equal(start) || !windows[0][1].Equal(start.Add(10*time.Minute)) || !windows[1][0].Equal(windows[0][1]) || !windows[1][1].Equal(start.Add(20*time.Minute)) || !windows[2][0].Equal(windows[1][1]) || !windows[2][1].Equal(end) {
		t.Fatalf("unexpected windows: %#v", windows)
	}
}

func TestSlidingWindowRetriesFailedWindow(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	config := testConfig()
	config.RetryPolicy = RetryPolicy{MaxRetries: 2}
	var calls atomic.Int32
	results, err := SlidingWindow(context.Background(), start, start.Add(time.Minute), config, func(context.Context, time.Time, time.Time) ([]interface{}, error) {
		if calls.Add(1) < 3 {
			return nil, errors.New("transient")
		}
		return []interface{}{"ok"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 || len(results) != 1 || results[0] != "ok" {
		t.Fatalf("calls/results = %d/%v, want 3/[ok]", calls.Load(), results)
	}
}

func TestSlidingWindowReturnsErrorAfterRetryLimit(t *testing.T) {
	config := testConfig()
	config.RetryPolicy = RetryPolicy{MaxRetries: 1}
	var calls atomic.Int32
	_, err := SlidingWindow(context.Background(), time.Now(), time.Now().Add(time.Minute), config, func(context.Context, time.Time, time.Time) ([]interface{}, error) {
		calls.Add(1)
		return nil, errors.New("permanent")
	})
	if err == nil || !strings.Contains(err.Error(), "permanent") {
		t.Fatalf("error=%v, want permanent failure", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("calls=%d, want 2", calls.Load())
	}
}

func TestSlidingWindowHonorsConcurrencyLimit(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	config := testConfig()
	config.WindowSize = time.Minute
	config.Concurrency = 2
	var active, maxActive atomic.Int32
	_, err := SlidingWindow(context.Background(), start, start.Add(6*time.Minute), config, func(context.Context, time.Time, time.Time) ([]interface{}, error) {
		current := active.Add(1)
		for {
			old := maxActive.Load()
			if current <= old || maxActive.CompareAndSwap(old, current) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		active.Add(-1)
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := maxActive.Load(); got < 2 || got > int32(config.Concurrency) {
		t.Fatalf("max concurrency=%d, want 2..%d", got, config.Concurrency)
	}
}

func TestSlidingWindowAggregatesMultipleFailures(t *testing.T) {
	config := testConfig()
	config.WindowSize = time.Minute
	config.Concurrency = 1
	_, err := SlidingWindow(context.Background(), time.Now(), time.Now().Add(2*time.Minute), config, func(_ context.Context, from, _ time.Time) ([]interface{}, error) {
		return nil, fmt.Errorf("failed at %s", from.Format(time.RFC3339))
	})
	if err == nil || !strings.Contains(err.Error(), "multiple errors:") {
		t.Fatalf("error=%v, want aggregated errors", err)
	}
}
