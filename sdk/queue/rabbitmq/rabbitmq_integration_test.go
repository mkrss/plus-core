package rabbitmq

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/glog"
	messageLib "github.com/mkrss/plus-core/core/v2/message"
	queueLib "github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/sdk/v2/message"
	"github.com/mkrss/rabbitmq-go"
)

func TestRabbitMQAdapterIntegration(t *testing.T) {
	url := os.Getenv("PLUS_CORE_RABBITMQ_TEST_URL")
	if url == "" {
		t.Fatal("PLUS_CORE_RABBITMQ_TEST_URL is required; run tests/redis-sentinel/run-integration.sh")
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	client, err := NewRabbitMQ(ctx, url, 0, 0, nil, glog.New())
	if err != nil {
		t.Fatal(err)
	}
	client.PublisherOptions = &rabbitmq.PublisherOptions{ExchangeOptions: rabbitmq.ExchangeOptions{
		Kind:    "topic",
		Durable: true,
		Declare: true,
	}}
	t.Cleanup(func() { client.Shutdown(context.Background()) })

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	exchange := "plus-core.sdk.integration." + suffix
	queueName := "plus-core.sdk.integration." + suffix
	routingKey := "plus-core.sdk.integration.route." + suffix
	received := make(chan struct{}, 64)
	var handled atomic.Int32
	client.Consumer(ctx, queueName, func(_ context.Context, _ io.Writer, _ messageLib.IMessage) error {
		handled.Add(1)
		received <- struct{}{}
		return nil
	},
		queueLib.WithRabbitMqConsumeOptionsBindingExchangeName(exchange),
		queueLib.WithRabbitMqConsumeOptionsBindingExchangeType("topic"),
		queueLib.WithRabbitMqConsumeOptionsExchangeDeclare(true),
		queueLib.WithRabbitMqConsumeOptionsExchangeDurable(true),
		queueLib.WithRabbitMqConsumeOptionsConcurrency(8),
		queueLib.WithRabbitMqConsumeOptionsQOSPrefetch(64),
		queueLib.WithRabbitMqConsumeOptionsBindingRoutingKeys([]string{routingKey}),
	)

	// The first call uses an operation-scoped context. Canceling it after the
	// confirmed publish must not close the cached publisher or shared connection.
	firstCtx, cancelFirst := context.WithCancel(ctx)
	if err := client.Publish(firstCtx, &message.Message{
		Values:     map[string]any{"sequence": 0},
		RoutingKey: routingKey,
	}, queueLib.WithRabbitMqPublishOptionsExchange(exchange)); err != nil {
		cancelFirst()
		t.Fatalf("first publish: %v", err)
	}
	cancelFirst()

	const concurrentPublishes = 32
	var (
		wg   sync.WaitGroup
		errs = make(chan error, concurrentPublishes)
	)
	for i := 1; i <= concurrentPublishes; i++ {
		wg.Add(1)
		go func(sequence int) {
			defer wg.Done()
			publishCtx, cancelPublish := context.WithTimeout(ctx, 10*time.Second)
			defer cancelPublish()
			err := client.Publish(publishCtx, &message.Message{
				Values:     map[string]any{"sequence": sequence},
				RoutingKey: routingKey,
			}, queueLib.WithRabbitMqPublishOptionsExchange(exchange))
			if err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent publish: %v", err)
	}

	for i := 0; i < concurrentPublishes+1; i++ {
		select {
		case <-received:
		case <-time.After(15 * time.Second):
			t.Fatalf("received %d of %d messages", handled.Load(), concurrentPublishes+1)
		}
	}
	if got := handled.Load(); got != concurrentPublishes+1 {
		t.Fatalf("handled %d messages, want %d", got, concurrentPublishes+1)
	}

	// Exercise RPC client option forwarding and shutdown ownership.
	rpcQueue := "plus-core.sdk.rpc." + suffix
	serverConn, err := rabbitmq.NewConn(ctx, url, rabbitmq.WithConnectionOptionsLogging)
	if err != nil {
		t.Fatal(err)
	}
	server, err := rabbitmq.NewConsumer(ctx, serverConn, func(_ context.Context, rw *rabbitmq.ResponseWriter, d rabbitmq.Delivery) rabbitmq.Action {
		_, _ = rw.Write(append([]byte("reply:"), d.Body...))
		return rabbitmq.Ack
	}, rpcQueue, rabbitmq.WithConsumerOptionsQueueDurable, rabbitmq.WithConsumerOptionsQueueQuorum)
	if err != nil {
		_ = serverConn.Close(context.Background())
		t.Fatal(err)
	}
	t.Cleanup(func() {
		server.Close(context.Background())
		_ = serverConn.Close(context.Background())
	})
	rpcResponse, err := client.RpcRequest(ctx, rpcQueue, []byte("request"), queueLib.WithRabbitMqClientGroupName("integration-"+suffix))
	if err != nil {
		t.Fatalf("rpc request: %v", err)
	}
	if got, want := string(rpcResponse), "reply:request"; got != want {
		t.Fatalf("rpc response = %q, want %q", got, want)
	}
}
