package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/glog"
	messageLib "github.com/mkrss/plus-core/core/v2/message"
	queueLib "github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/sdk/v2/message"
	amqp "github.com/rabbitmq/amqp091-go"
)

func TestRabbitMQAdapterReconnectsAfterTransientNetworkLoss(t *testing.T) {
	brokerURL := integrationRabbitURL(t)
	proxy := startAMQPProxy(t, brokerURL)
	proxyURL, err := url.Parse(brokerURL)
	if err != nil {
		t.Fatal("parse broker URL")
	}
	proxyURL.Host = proxy.listener.Addr().String()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	client, err := NewRabbitMQ(ctx, proxyURL.String(), 1, 1, nil, glog.New())
	if err != nil {
		t.Fatal("create RabbitMQ SDK client")
	}
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	exchange := "plus-core.sdk.reconnect." + suffix
	queueName := "plus-core.sdk.reconnect." + suffix
	routingKey := "plus-core.sdk.reconnect.route." + suffix
	received := make(chan string, 4)
	client.Consumer(ctx, queueName, func(_ context.Context, _ io.Writer, msg messageLib.IMessage) error {
		var payload struct {
			Phase string `json:"phase"`
		}
		body, ok := msg.GetValue().([]byte)
		if !ok {
			return fmt.Errorf("unexpected RabbitMQ payload type %T", msg.GetValue())
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			return err
		}
		received <- payload.Phase
		return nil
	},
		queueLib.WithRabbitMqConsumeOptionsBindingExchangeName(exchange),
		queueLib.WithRabbitMqConsumeOptionsBindingExchangeType("direct"),
		queueLib.WithRabbitMqConsumeOptionsExchangeDeclare(true),
		queueLib.WithRabbitMqConsumeOptionsExchangeDurable(true),
		queueLib.WithRabbitMqConsumeOptionsBindingRoutingKeys([]string{routingKey}),
	)
	t.Cleanup(func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		client.Shutdown(shutdownCtx)
		deleteAMQPTopology(brokerURL, queueName, exchange)
		proxy.Close()
	})

	publishUntilDelivered(ctx, t, client, exchange, routingKey, "before-loss", received)
	initialConnections := proxy.upstreamConnections.Load()
	if initialConnections == 0 {
		t.Fatal("AMQP proxy did not establish an upstream connection")
	}

	proxy.setAvailable(false)
	// 保持入口不可用一段时间，让 SDK 的重连循环确认连接断开并开始重试。
	time.Sleep(1200 * time.Millisecond)
	proxy.setAvailable(true)

	reconnectDeadline := time.Now().Add(20 * time.Second)
	for proxy.upstreamConnections.Load() <= initialConnections && time.Now().Before(reconnectDeadline) {
		time.Sleep(100 * time.Millisecond)
	}
	if proxy.upstreamConnections.Load() <= initialConnections {
		t.Fatal("SDK did not reconnect through the restored AMQP endpoint")
	}
	publishUntilDelivered(ctx, t, client, exchange, routingKey, "after-reconnect", received)
}

func integrationRabbitURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("PLUS_CORE_RABBITMQ_TEST_URL")
	if url == "" {
		t.Fatal("PLUS_CORE_RABBITMQ_TEST_URL is required")
	}
	return url
}

func publishUntilDelivered(ctx context.Context, t *testing.T, client *RabbitMQ, exchange, routingKey, phase string, received <-chan string) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		publishCtx, cancel := context.WithTimeout(ctx, time.Second)
		err := client.Publish(publishCtx, &message.Message{
			Values:     map[string]any{"phase": phase},
			RoutingKey: routingKey,
		}, queueLib.WithRabbitMqPublishOptionsExchange(exchange))
		cancel()
		if err == nil {
			select {
			case got := <-received:
				if got == phase {
					return
				}
			case <-time.After(3 * time.Second):
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("SDK did not publish and consume phase %q before timeout", phase)
}

type amqpProxy struct {
	listener            net.Listener
	upstream            string
	available           atomic.Bool
	upstreamConnections atomic.Int64
	mu                  sync.Mutex
	connections         map[net.Conn]net.Conn
	closed              chan struct{}
	closeOnce           sync.Once
}

func startAMQPProxy(t *testing.T, brokerURL string) *amqpProxy {
	t.Helper()
	u, err := url.Parse(brokerURL)
	if err != nil {
		t.Fatal("parse broker URL for proxy")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal("start local AMQP proxy")
	}
	proxy := &amqpProxy{
		listener:    listener,
		upstream:    u.Host,
		connections: make(map[net.Conn]net.Conn),
		closed:      make(chan struct{}),
	}
	proxy.available.Store(true)
	go proxy.acceptLoop()
	t.Cleanup(proxy.Close)
	return proxy
}

func (proxy *amqpProxy) acceptLoop() {
	for {
		client, err := proxy.listener.Accept()
		if err != nil {
			select {
			case <-proxy.closed:
				return
			default:
				continue
			}
		}
		go proxy.handle(client)
	}
}

func (proxy *amqpProxy) handle(client net.Conn) {
	if !proxy.available.Load() {
		_ = client.Close()
		return
	}
	upstream, err := net.DialTimeout("tcp", proxy.upstream, 2*time.Second)
	if err != nil || !proxy.available.Load() {
		_ = client.Close()
		if upstream != nil {
			_ = upstream.Close()
		}
		return
	}
	proxy.mu.Lock()
	proxy.connections[client] = upstream
	proxy.mu.Unlock()
	proxy.upstreamConnections.Add(1)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); _, _ = io.Copy(upstream, client) }()
	go func() { defer wg.Done(); _, _ = io.Copy(client, upstream) }()
	wg.Wait()
	proxy.mu.Lock()
	delete(proxy.connections, client)
	proxy.mu.Unlock()
	_ = client.Close()
	_ = upstream.Close()
}

func (proxy *amqpProxy) setAvailable(available bool) {
	proxy.available.Store(available)
	if available {
		return
	}
	proxy.mu.Lock()
	defer proxy.mu.Unlock()
	for client, upstream := range proxy.connections {
		_ = client.Close()
		_ = upstream.Close()
	}
}

func (proxy *amqpProxy) Close() {
	proxy.closeOnce.Do(func() {
		close(proxy.closed)
		proxy.setAvailable(false)
		_ = proxy.listener.Close()
	})
}

func deleteAMQPTopology(brokerURL, queueName, exchange string) {
	conn, err := amqp.Dial(brokerURL)
	if err != nil {
		return
	}
	defer conn.Close()
	channel, err := conn.Channel()
	if err != nil {
		return
	}
	defer channel.Close()
	_, _ = channel.QueueDelete(queueName, false, false, false)
	_ = channel.ExchangeDelete(exchange, false, false)
}
