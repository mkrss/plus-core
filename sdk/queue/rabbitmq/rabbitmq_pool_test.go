package rabbitmq

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/os/glog"
)

func TestNewConnectionPoolDefaultsAndValidates(t *testing.T) {
	logger := glog.New()
	pool, err := NewConnectionPool(context.Background(), "amqp://guest:guest@localhost:5672/", 0, 0, logger, nil)
	if err != nil {
		t.Fatalf("NewConnectionPool() error = %v", err)
	}
	if pool.maxConnections != defaultMaxConnections {
		t.Fatalf("maxConnections = %d, want %d", pool.maxConnections, defaultMaxConnections)
	}
	if pool.reconnectInterval != defaultReconnectInterval {
		t.Fatalf("reconnectInterval = %d, want %d", pool.reconnectInterval, defaultReconnectInterval)
	}

	cases := []struct {
		name              string
		ctx               context.Context
		url               string
		maxConnections    int
		reconnectInterval int
	}{
		{name: "nil lifecycle context", url: "amqp://localhost", maxConnections: 1, reconnectInterval: 1},
		{name: "empty url", ctx: context.Background(), maxConnections: 1, reconnectInterval: 1},
		{name: "negative max connections", ctx: context.Background(), url: "amqp://localhost", maxConnections: -1, reconnectInterval: 1},
		{name: "negative reconnect interval", ctx: context.Background(), url: "amqp://localhost", maxConnections: 1, reconnectInterval: -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewConnectionPool(tc.ctx, tc.url, tc.maxConnections, tc.reconnectInterval, logger, nil)
			if err == nil {
				t.Fatal("NewConnectionPool() expected an error")
			}
		})
	}
	if _, err := NewConnectionPool(context.Background(), "amqp://localhost", 1, 1, nil, nil); err == nil {
		t.Fatal("NewConnectionPool() accepted a nil logger")
	}
}

func TestConnectionPoolRejectsCanceledLifecycleContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	pool, err := NewConnectionPool(ctx, "amqp://guest:guest@localhost:5672/", 1, 1, glog.New(), nil)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if _, err := pool.GetConnection(context.Background()); err == nil {
		t.Fatal("GetConnection() with canceled lifecycle context succeeded")
	}
}

func TestConnectionPoolRejectsCanceledContextsAndClose(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	pool, err := NewConnectionPool(ctx, "amqp://guest:guest@localhost:5672/", 1, 1, glog.New(), nil)
	if err != nil {
		t.Fatal(err)
	}

	opCtx, cancelOperation := context.WithCancel(context.Background())
	cancelOperation()
	if _, err := pool.GetConnection(opCtx); err == nil {
		t.Fatal("GetConnection() with canceled operation context succeeded")
	}

	if err := pool.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.GetConnection(context.Background()); err == nil {
		t.Fatal("GetConnection() after Close() succeeded")
	}
	cancel()
}
