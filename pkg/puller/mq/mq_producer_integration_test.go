package mq

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mkrss/plus-core/pkg/v2/puller/model"
	"github.com/mkrss/rabbitmq-go"
	amqp "github.com/rabbitmq/amqp091-go"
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
		rabbitmq.WithConsumerOptionsQueueDurable,
		rabbitmq.WithConsumerOptionsQueueQuorum,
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
	t.Cleanup(func() {
		consumer.Close(context.Background())
		deleteRabbitTestQueue(url, queueName)
	})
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
}

func TestMQConsumerInvokesStartConsumingHandler(t *testing.T) {
	url := os.Getenv("PLUS_CORE_RABBITMQ_TEST_URL")
	if url == "" {
		t.Fatal("PLUS_CORE_RABBITMQ_TEST_URL is required; run tests/puller/run-integration.sh")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	queueName := fmt.Sprintf("plus-core-consumer-test-%d", time.Now().UnixNano())
	consumer, err := NewMQConsumer(ctx, url, queueName, []string{"HANDLER"})
	if err != nil {
		t.Fatalf("create consumer: %v", err)
	}
	t.Cleanup(func() {
		consumer.Close(context.Background())
		deleteRabbitTestQueue(url, queueName)
	})

	received := make(chan model.CompensateMessage, 1)
	consumerErr := make(chan error, 1)
	go func() {
		consumerErr <- consumer.StartConsuming(ctx, func(_ context.Context, msg model.CompensateMessage) error {
			received <- msg
			return nil
		})
	}()
	select {
	case <-consumer.started:
	case <-ctx.Done():
		t.Fatal("consumer did not start")
	}

	producer, err := NewMQProducer(ctx, url)
	if err != nil {
		t.Fatalf("create producer: %v", err)
	}
	t.Cleanup(func() { _ = producer.Close(context.Background()) })
	start := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	end := start.Add(2 * time.Minute)
	if err := producer.PushCompensateTask(ctx, "HANDLER", start, end); err != nil {
		t.Fatalf("publish compensation: %v", err)
	}
	select {
	case got := <-received:
		if got.Vendor != "HANDLER" || !got.Start.Equal(start) || !got.End.Equal(end) {
			t.Fatalf("handler received %+v", got)
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for consumer handler")
	}

	cancel()
	select {
	case err := <-consumerErr:
		if err != context.Canceled && err != context.DeadlineExceeded {
			t.Fatalf("StartConsuming() error = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("StartConsuming did not stop after context cancellation")
	}
}

func TestMQConsumerStopsAfterMaxRetriesAndPublishesToDLQ(t *testing.T) {
	url := os.Getenv("PLUS_CORE_RABBITMQ_TEST_URL")
	if url == "" {
		t.Fatal("PLUS_CORE_RABBITMQ_TEST_URL is required; run tests/puller/run-integration.sh")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	vendor := fmt.Sprintf("RETRY%d", time.Now().UnixNano())
	queueName := fmt.Sprintf("plus-core-retry-test-%d", time.Now().UnixNano())
	consumer, err := NewMQConsumerWithRetryPolicy(ctx, url, queueName, []string{vendor}, RetryPolicy{
		MaxRetries: 2, InitialDelay: 20 * time.Millisecond, MaxDelay: 40 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("create retry consumer: %v", err)
	}
	t.Cleanup(func() {
		consumer.Close(context.Background())
		deleteRabbitTestQueue(url, queueName)
	})

	dlqConn, err := rabbitmq.NewConn(ctx, url)
	if err != nil {
		t.Fatalf("connect DLQ observer: %v", err)
	}
	t.Cleanup(func() { _ = dlqConn.Close(context.Background()) })
	dlqMessages := make(chan rabbitmq.Delivery, 1)
	dlqQueueName := fmt.Sprintf("plus-core-dlq-observer-%d", time.Now().UnixNano())
	dlqConsumer, err := rabbitmq.NewConsumer(ctx, dlqConn, func(_ context.Context, _ *rabbitmq.ResponseWriter, d rabbitmq.Delivery) rabbitmq.Action {
		select {
		case dlqMessages <- d:
		default:
		}
		return rabbitmq.Ack
	}, dlqQueueName,
		rabbitmq.WithConsumerOptionsQueueDurable,
		rabbitmq.WithConsumerOptionsQueueQuorum,
		rabbitmq.WithConsumerOptionsRoutingKey(RoutingKeyPrefix+"."+vendor),
		rabbitmq.WithConsumerOptionsExchangeName(DeadLetterExchangeName),
		rabbitmq.WithConsumerOptionsExchangeKind(ExchangeType),
		rabbitmq.WithConsumerOptionsExchangeDurable,
		rabbitmq.WithConsumerOptionsExchangeDeclare,
	)
	if err != nil {
		t.Fatalf("create DLQ observer: %v", err)
	}
	t.Cleanup(func() {
		dlqConsumer.Close(context.Background())
		deleteRabbitTestQueue(url, dlqQueueName)
	})
	dlqCtx, dlqCancel := context.WithCancel(ctx)
	defer dlqCancel()
	go func() {
		_ = dlqConsumer.Run(dlqCtx, func(context.Context, *rabbitmq.ResponseWriter, rabbitmq.Delivery) rabbitmq.Action {
			return rabbitmq.Ack
		})
	}()

	var attempts atomic.Int32
	consumerCtx, consumerCancel := context.WithCancel(ctx)
	defer consumerCancel()
	consumerErr := make(chan error, 1)
	go func() {
		consumerErr <- consumer.StartConsuming(consumerCtx, func(context.Context, model.CompensateMessage) error {
			attempts.Add(1)
			return fmt.Errorf("temporary backend failure")
		})
	}()
	select {
	case <-consumer.started:
	case <-ctx.Done():
		t.Fatal("retry consumer did not start")
	}

	producer, err := NewMQProducer(ctx, url)
	if err != nil {
		t.Fatalf("create producer: %v", err)
	}
	t.Cleanup(func() { _ = producer.Close(context.Background()) })
	if err := producer.PushCompensateTask(ctx, vendor, time.Now().Add(-time.Minute), time.Now()); err != nil {
		t.Fatalf("publish compensation: %v", err)
	}
	select {
	case deadLetter := <-dlqMessages:
		if got := attempts.Load(); got != 3 {
			t.Fatalf("handler attempts = %d, want initial delivery plus 2 retries", got)
		}
		if got := deadLetter.Headers[RetryCountHeader]; got != int64(2) {
			t.Fatalf("DLQ retry count = %#v, want int64(2)", got)
		}
		if got := deadLetter.Headers[FailureReasonHeader]; got != RetryReasonExhausted {
			t.Fatalf("DLQ failure reason = %#v, want %q", got, RetryReasonExhausted)
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for exhausted message in DLQ")
	}

	malformedPublishConn, err := rabbitmq.NewConn(ctx, url)
	if err != nil {
		t.Fatalf("connect malformed-message publisher: %v", err)
	}
	defer malformedPublishConn.Close(context.Background())
	malformedPublisher, err := rabbitmq.NewPublisher(ctx, malformedPublishConn,
		rabbitmq.WithPublisherOptionsExchangeName(ExchangeName),
		rabbitmq.WithPublisherOptionsExchangeKind(ExchangeType),
		rabbitmq.WithPublisherOptionsExchangeDeclare,
		rabbitmq.WithPublisherOptionsConfirm,
	)
	if err != nil {
		t.Fatalf("create malformed-message publisher: %v", err)
	}
	defer malformedPublisher.Close(context.Background())
	confirms, err := malformedPublisher.PublishWithDeferredConfirmWithContext(ctx, []byte("{"), []string{RoutingKeyPrefix + "." + vendor},
		rabbitmq.WithPublishOptionsExchange(ExchangeName),
		rabbitmq.WithPublishOptionsMandatory,
		rabbitmq.WithPublishOptionsPersistentDelivery,
	)
	if err != nil {
		t.Fatalf("publish malformed compensation: %v", err)
	}
	for _, confirmation := range confirms {
		acked, err := confirmation.WaitContext(ctx)
		if err != nil || !acked {
			t.Fatalf("malformed-message publish confirmation: acked=%v err=%v", acked, err)
		}
	}
	select {
	case deadLetter := <-dlqMessages:
		if got := deadLetter.Headers[FailureReasonHeader]; got != RetryReasonInvalidJSON {
			t.Fatalf("malformed message DLQ reason = %#v, want %q", got, RetryReasonInvalidJSON)
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for malformed message in DLQ")
	}
	consumerCancel()
	select {
	case err := <-consumerErr:
		if err != context.Canceled && err != context.DeadlineExceeded {
			t.Fatalf("StartConsuming() error = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("StartConsuming did not stop after context cancellation")
	}
}

func deleteRabbitTestQueue(url, queueName string) {
	conn, err := amqp.Dial(url)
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
}
