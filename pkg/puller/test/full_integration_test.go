package test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/mkrss/plus-core/pkg/v2/puller/adapter"
	"github.com/mkrss/plus-core/pkg/v2/puller/cursor"
	"github.com/mkrss/plus-core/pkg/v2/puller/dispatcher"
	"github.com/mkrss/plus-core/pkg/v2/puller/mq"
	"github.com/mkrss/plus-core/pkg/v2/puller/scheduler"
	"github.com/mkrss/plus-core/pkg/v2/puller/worker"
)

type memoryCursor struct {
	mu       sync.Mutex
	lastTime time.Time
}

func (c *memoryCursor) GetLastPullTime(context.Context, string) (time.Time, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastTime, nil
}
func (c *memoryCursor) UpdatePullTime(_ context.Context, _ string, t time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastTime = t
	return nil
}

type recordingAdapter struct {
	mu      sync.Mutex
	windows [][2]time.Time
}

func (a *recordingAdapter) Pull(_ context.Context, start, end time.Time) ([]interface{}, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.windows = append(a.windows, [2]time.Time{start, end})
	return []interface{}{"record"}, nil
}

type failingAdapter struct{}

func (failingAdapter) Pull(context.Context, time.Time, time.Time) ([]interface{}, error) {
	return nil, context.DeadlineExceeded
}

type recordingProducer struct {
	mu    sync.Mutex
	calls int
}

func (p *recordingProducer) PushCompensateTask(context.Context, string, time.Time, time.Time) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	return nil
}

var _ cursor.CursorRepo = (*memoryCursor)(nil)
var _ adapter.VendorPullAdapter = (*recordingAdapter)(nil)
var _ mq.Producer = (*recordingProducer)(nil)

func TestFullPullFlow(t *testing.T) {
	ctx := context.Background()
	initial := time.Now().UTC().Add(-25 * time.Minute).Truncate(time.Minute)
	cursors := &memoryCursor{lastTime: initial}
	vendorAdapter := &recordingAdapter{}
	dispatch := dispatcher.NewDispatcher()
	dispatch.Register("TEST", vendorAdapter)
	producer := &recordingProducer{}
	service := &scheduler.Scheduler{Dispatcher: dispatch, CursorRepo: cursors, Worker: worker.NewPullWorker(dispatch, producer)}
	if err := service.RunVendorPull(ctx, "TEST"); err != nil {
		t.Fatalf("RunVendorPull returned error: %v", err)
	}
	vendorAdapter.mu.Lock()
	windows := append([][2]time.Time(nil), vendorAdapter.windows...)
	vendorAdapter.mu.Unlock()
	if len(windows) == 0 {
		t.Fatal("expected at least one pull window")
	}
	for i, window := range windows {
		if !window[0].Before(window[1]) {
			t.Errorf("window %d has invalid bounds: %s .. %s", i, window[0], window[1])
		}
		if i > 0 && !windows[i-1][1].Equal(window[0]) {
			t.Errorf("window %d starts at %s, previous window ended at %s", i, window[0], windows[i-1][1])
		}
	}
	cursors.mu.Lock()
	persisted := cursors.lastTime
	cursors.mu.Unlock()
	if !persisted.Equal(windows[len(windows)-1][1]) {
		t.Errorf("cursor = %s, want final window end %s", persisted, windows[len(windows)-1][1])
	}
	producer.mu.Lock()
	compensationCalls := producer.calls
	producer.mu.Unlock()
	if compensationCalls != 0 {
		t.Errorf("compensation called %d times on successful flow, want 0", compensationCalls)
	}
}

func TestPullWorkerSchedulesCompensationOnAdapterFailure(t *testing.T) {
	dispatch := dispatcher.NewDispatcher()
	dispatch.Register("FAIL", failingAdapter{})
	producer := &recordingProducer{}
	pullWorker := worker.NewPullWorker(dispatch, producer)
	if err := pullWorker.PullOneWindow(context.Background(), "FAIL", time.Now().Add(-time.Minute), time.Now()); err == nil {
		t.Fatal("expected adapter failure")
	}
	producer.mu.Lock()
	compensationCalls := producer.calls
	producer.mu.Unlock()
	if compensationCalls != 1 {
		t.Errorf("compensation calls = %d, want 1", compensationCalls)
	}
}
