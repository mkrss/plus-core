package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/mkrss/rabbitmq-go"
)

const (
	defaultMaxConnections    = 1
	defaultReconnectInterval = 5
)

// ConnectionPool owns connection lifetimes and reuses rabbitmq-go Conn values.
// rabbitmq-go Conn is designed to be shared across publishers and consumers.
type ConnectionPool struct {
	mu                sync.Mutex
	connections       []*rabbitmq.Conn
	url               string
	maxConnections    int
	reconnectInterval int
	logger            rabbitmq.Logger
	config            rabbitmq.Config
	ctx               context.Context
	next              int
	closed            bool
}

func NewConnectionPool(ctx context.Context, url string, maxConnections, reconnectInterval int,
	logger rabbitmq.Logger, cfg *rabbitmq.Config) (*ConnectionPool, error) {
	if ctx == nil {
		return nil, errors.New("rabbitmq lifecycle context cannot be nil")
	}
	if url == "" {
		return nil, errors.New("rabbitmq URL cannot be empty")
	}
	if logger == nil {
		return nil, errors.New("rabbitmq logger cannot be nil")
	}
	if maxConnections == 0 {
		maxConnections = defaultMaxConnections
	}
	if maxConnections < 0 {
		return nil, errors.New("rabbitmq max connections must be positive")
	}
	if reconnectInterval == 0 {
		reconnectInterval = defaultReconnectInterval
	}
	if reconnectInterval < 0 {
		return nil, errors.New("rabbitmq reconnect interval must be positive")
	}

	pool := &ConnectionPool{
		connections:       make([]*rabbitmq.Conn, 0, maxConnections),
		url:               url,
		maxConnections:    maxConnections,
		reconnectInterval: reconnectInterval,
		logger:            logger,
		ctx:               ctx,
	}
	if cfg != nil {
		pool.config = *cfg
	}
	return pool, nil
}

// Context returns the service lifecycle context used to own pooled connections
// and long-lived publisher/RPC clients.
func (pool *ConnectionPool) Context() context.Context {
	return pool.ctx
}

// GetConnection returns a shared connection. The operation context is checked
// for cancellation, but does not own the connection's lifetime.
func (pool *ConnectionPool) GetConnection(ctx context.Context) (*rabbitmq.Conn, error) {
	if ctx == nil {
		return nil, errors.New("rabbitmq operation context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := pool.ctx.Err(); err != nil {
		return nil, fmt.Errorf("rabbitmq lifecycle stopped: %w", err)
	}

	pool.mu.Lock()
	defer pool.mu.Unlock()
	if pool.closed {
		return nil, errors.New("rabbitmq connection pool is closed")
	}
	if len(pool.connections) < pool.maxConnections {
		conn, err := rabbitmq.NewConn(
			pool.ctx,
			pool.url,
			rabbitmq.WithConnectionOptionsLogger(pool.logger),
			rabbitmq.WithConnectionOptionsConfig(pool.config),
			rabbitmq.WithConnectionOptionsReconnectInterval(time.Duration(pool.reconnectInterval)*time.Second),
		)
		if err != nil {
			return nil, err
		}
		pool.connections = append(pool.connections, conn)
		return conn, nil
	}

	conn := pool.connections[pool.next%len(pool.connections)]
	pool.next++
	return conn, nil
}

func (pool *ConnectionPool) Close(ctx context.Context) error {
	pool.mu.Lock()
	if pool.closed {
		pool.mu.Unlock()
		return nil
	}
	pool.closed = true
	connections := append([]*rabbitmq.Conn(nil), pool.connections...)
	pool.connections = nil
	pool.mu.Unlock()

	var closeErrors []error
	for _, conn := range connections {
		if err := conn.Close(ctx); err != nil {
			closeErrors = append(closeErrors, err)
		}
	}
	return errors.Join(closeErrors...)
}
