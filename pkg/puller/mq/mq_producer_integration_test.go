package mq

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/mkrss/plus-core/pkg/v2/puller/model"
	"github.com/mkrss/rabbitmq-go"
)

func TestMQProducerPublishesCompensationMessage(t *testing.T) {
	url := os.Getenv("PLUS_CORE_RABBITMQ_TEST_URL")
	if url == "" {
		t.Fatal("PLUS_CORE_RABBITMQ_TEST_URL is required; run tests/puller/run-integration.sh")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	queueName := fmt.Sprintf("plus-core-test-%d", time.Now().UnixNano())
	conn, err := rabbitmq.NewConn(ctx, url)
	if err != nil {
		t.Fatalf("connect RabbitMQ: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	messages := make(chan model.CompensateMessage, 1)
	consumer, err := rabbitmq.NewConsumer(ctx, conn, func(_ context.Context, _ *rabbitmq.ResponseWriter, d rabbitmq.Delivery) rabbitmq.Action {
		var msg model.CompensateMessage
		if json.Unmarshal(d.Body, &msg) == nil {
			messages <- msg
		}
		return rabbitmq.Ack
	}, queueName,
		rabbitmq.WithConsumerOptionsRoutingKey(RoutingKeyPrefix+".TEST"),
		rabbitmq.WithConsumerOptionsExchangeName(ExchangeName),
		rabbitmq.WithConsumerOptionsExchangeKind(ExchangeType),
		rabbitmq.WithConsumerOptionsExchangeDeclare,
	)
	if err != nil {
		t.Fatalf("create consumer: %v", err)
	}
	consumerCtx, consumerCancel := context.WithCancel(ctx)
	defer consumerCancel()
	go func() {
		_ = consumer.Run(consumerCtx, func(_ context.Context, _ *rabbitmq.ResponseWriter, d rabbitmq.Delivery) rabbitmq.Action {
			var msg model.CompensateMessage
			if json.Unmarshal(d.Body, &msg) == nil {
				select {
				case messages <- msg:
				default:
				}
			}
			return rabbitmq.Ack
		})
	}()
	producer, err := NewMQProducer(ctx, url)
	if err != nil {
		t.Fatalf("create producer: %v", err)
	}
	t.Cleanup(func() { _ = producer.Close(context.Background()) })
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	end := start.Add(15 * time.Minute)
	if err := producer.PushCompensateTask(ctx, "TEST", start, end); err != nil {
		t.Fatalf("publish compensation: %v", err)
	}
	select {
	case got := <-messages:
		if got.Vendor != "TEST" || !got.Start.Equal(start) || !got.End.Equal(end) {
			t.Fatalf("message=%+v", got)
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for compensation message")
	}
	consumerCancel()
	consumer.Close(context.Background())
}
