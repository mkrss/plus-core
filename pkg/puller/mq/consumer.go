package mq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"

	"github.com/mkrss/plus-core/pkg/v2/puller/model"
	"github.com/mkrss/rabbitmq-go"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	ExchangeType     = "topic"
	ExchangeName     = "puller.compensate.topic"
	DefaultQueueName = "puller.compensate.allVendor"
	RoutingKeyPrefix = "puller.compensate"
)

type MQConsumer struct {
	conn        *rabbitmq.Conn
	client      *rabbitmq.Consumer
	publisher   *rabbitmq.Publisher
	queue       string
	routingKeys []string
	retryPolicy RetryPolicy
	started     chan struct{}
	startOnce   sync.Once
}

func NewMQConsumer(ctx context.Context, url, queue string, vendorKeys []string) (*MQConsumer, error) {
	return NewMQConsumerWithRetryPolicy(ctx, url, queue, vendorKeys, DefaultRetryPolicy())
}

func NewMQConsumerWithRetryPolicy(ctx context.Context, url, queue string, vendorKeys []string, retryPolicy RetryPolicy) (*MQConsumer, error) {
	if err := retryPolicy.Validate(); err != nil {
		return nil, err
	}
	conn, err := rabbitmq.NewConn(ctx, url, rabbitmq.WithConnectionOptionsLogging)
	if err != nil {
		return nil, err
	}
	if err := declareRetryTopology(conn); err != nil {
		_ = conn.Close(context.Background())
		return nil, fmt.Errorf("declare rabbitmq retry topology: %w", err)
	}
	publisher, err := rabbitmq.NewPublisher(
		ctx,
		conn,
		rabbitmq.WithPublisherOptionsLogging,
		rabbitmq.WithPublisherOptionsConfirm,
	)
	if err != nil {
		_ = conn.Close(context.Background())
		return nil, fmt.Errorf("create rabbitmq retry publisher: %w", err)
	}
	publisher.NotifyReturn(func(returned rabbitmq.Return) {
		log.Printf("rabbitmq returned unroutable retry/dead-letter message: exchange=%s routing_key=%s reply=%s", returned.Exchange, returned.RoutingKey, returned.ReplyText)
	})
	if queue == "" {
		queue = DefaultQueueName
	}
	var routingKeys []string
	for _, vendor := range vendorKeys {
		routingKeys = append(routingKeys, fmt.Sprintf("%s.%s", RoutingKeyPrefix, vendor))
	}
	return &MQConsumer{
		conn:        conn,
		publisher:   publisher,
		queue:       queue,
		routingKeys: routingKeys,
		retryPolicy: retryPolicy,
		started:     make(chan struct{}),
	}, nil
}

func declareRetryTopology(conn *rabbitmq.Conn) error {
	channel, err := conn.GetNewChannel()
	if err != nil {
		return err
	}
	defer channel.Close()

	// Keep the existing main exchange's non-durable declaration compatible
	// with deployed brokers. The retry and dead-letter topology is durable.
	if err = channel.ExchangeDeclare(ExchangeName, ExchangeType, false, false, false, false, amqp.Table{}); err != nil {
		return err
	}
	if err = channel.ExchangeDeclare(RetryExchangeName, ExchangeType, true, false, false, false, amqp.Table{}); err != nil {
		return err
	}
	if _, err = channel.QueueDeclare(RetryQueueName, true, false, false, false, amqp.Table{
		"x-queue-type":           "quorum",
		"x-dead-letter-exchange": ExchangeName,
		"x-dead-letter-strategy": "at-least-once",
		"x-overflow":             "reject-publish",
	}); err != nil {
		return err
	}
	if err = channel.QueueBind(RetryQueueName, RoutingKeyPrefix+".#", RetryExchangeName, false, amqp.Table{}); err != nil {
		return err
	}
	if err = channel.ExchangeDeclare(DeadLetterExchangeName, ExchangeType, true, false, false, false, amqp.Table{}); err != nil {
		return err
	}
	if _, err = channel.QueueDeclare(DeadLetterQueueName, true, false, false, false, amqp.Table{
		"x-queue-type": "quorum",
	}); err != nil {
		return err
	}
	return channel.QueueBind(DeadLetterQueueName, RoutingKeyPrefix+".#", DeadLetterExchangeName, false, amqp.Table{})
}

func (c *MQConsumer) publishConfirmed(ctx context.Context, exchange, routingKey string, delivery rabbitmq.Delivery, headers rabbitmq.Table, expiration string) error {
	optionFuncs := []func(*rabbitmq.PublishOptions){
		rabbitmq.WithPublishOptionsExchange(exchange),
		rabbitmq.WithPublishOptionsContentType(delivery.ContentType),
		rabbitmq.WithPublishOptionsMessageID(delivery.MessageId),
		rabbitmq.WithPublishOptionsCorrelationID(delivery.CorrelationId),
		rabbitmq.WithPublishOptionsReplyTo(delivery.ReplyTo),
		rabbitmq.WithPublishOptionsType(delivery.Type),
		rabbitmq.WithPublishOptionsUserID(delivery.UserId),
		rabbitmq.WithPublishOptionsAppID(delivery.AppId),
		rabbitmq.WithPublishOptionsPriority(delivery.Priority),
		rabbitmq.WithPublishOptionsTimestamp(delivery.Timestamp),
		rabbitmq.WithPublishOptionsHeaders(headers),
		rabbitmq.WithPublishOptionsMandatory,
		rabbitmq.WithPublishOptionsPersistentDelivery,
	}
	if delivery.ContentEncoding != "" {
		optionFuncs = append(optionFuncs, rabbitmq.WithPublishOptionsContentEncoding(delivery.ContentEncoding))
	}
	if expiration != "" {
		optionFuncs = append(optionFuncs, rabbitmq.WithPublishOptionsExpiration(expiration))
	}
	confirms, err := c.publisher.PublishWithDeferredConfirmWithContext(ctx, delivery.Body, []string{routingKey}, optionFuncs...)
	if err != nil {
		return err
	}
	for _, confirmation := range confirms {
		acked, err := confirmation.WaitContext(ctx)
		if err != nil {
			return err
		}
		if !acked {
			return errors.New("rabbitmq broker negatively acknowledged retry/dead-letter message")
		}
	}
	return nil
}

func (c *MQConsumer) republishForRetry(ctx context.Context, delivery rabbitmq.Delivery, nextRetry int) error {
	headers := cloneHeaders(rabbitmq.Table(delivery.Headers))
	headers[RetryCountHeader] = int64(nextRetry)
	headers[FailureReasonHeader] = RetryReasonHandlerError
	delay := c.retryPolicy.delay(nextRetry)
	expiration := fmt.Sprintf("%d", max(int64(1), delay.Milliseconds()))
	return c.publishConfirmed(ctx, RetryExchangeName, delivery.RoutingKey, delivery, headers, expiration)
}

func (c *MQConsumer) republishToDeadLetter(ctx context.Context, delivery rabbitmq.Delivery, retryCount int, reason string) error {
	headers := cloneHeaders(rabbitmq.Table(delivery.Headers))
	headers[RetryCountHeader] = int64(retryCount)
	headers[FailureReasonHeader] = reason
	return c.publishConfirmed(ctx, DeadLetterExchangeName, delivery.RoutingKey, delivery, headers, "")
}

func (c *MQConsumer) StartConsuming(ctx context.Context, handler func(ctx context.Context, msg model.CompensateMessage) error) error {
	if handler == nil {
		return errors.New("compensation handler cannot be nil")
	}
	consumer, err := rabbitmq.NewConsumer(
		ctx,
		c.conn,
		func(ctx context.Context, _ *rabbitmq.ResponseWriter, d rabbitmq.Delivery) rabbitmq.Action {
			var msg model.CompensateMessage
			if err := json.Unmarshal(d.Body, &msg); err != nil {
				if publishErr := c.republishToDeadLetter(ctx, d, 0, RetryReasonInvalidJSON); publishErr != nil {
					log.Printf("dead-letter malformed compensation message: %v", publishErr)
					return rabbitmq.NackRequeue
				}
				log.Printf("dead-letter malformed compensation message: %v", err)
				return rabbitmq.Ack
			}
			retries, err := retryCount(rabbitmq.Table(d.Headers))
			if err != nil {
				if publishErr := c.republishToDeadLetter(ctx, d, 0, RetryReasonInvalidCount); publishErr != nil {
					log.Printf("dead-letter compensation message with invalid retry header: %v", publishErr)
					return rabbitmq.NackRequeue
				}
				return rabbitmq.Ack
			}
			if err := handler(ctx, msg); err != nil {
				if retries >= c.retryPolicy.MaxRetries {
					log.Printf("compensation handler exhausted retries: routing_key=%s retries=%d err=%v", d.RoutingKey, retries, err)
					if publishErr := c.republishToDeadLetter(ctx, d, retries, RetryReasonExhausted); publishErr != nil {
						log.Printf("dead-letter exhausted compensation message: %v", publishErr)
						return rabbitmq.NackRequeue
					}
					return rabbitmq.Ack
				}
				log.Printf("compensation handler failed; scheduling retry: routing_key=%s retry=%d/%d err=%v", d.RoutingKey, retries+1, c.retryPolicy.MaxRetries, err)
				if publishErr := c.republishForRetry(ctx, d, retries+1); publishErr != nil {
					log.Printf("schedule compensation retry: %v", publishErr)
					return rabbitmq.NackRequeue
				}
				return rabbitmq.Ack
			}
			return rabbitmq.Ack
		},
		c.queue,
		rabbitmq.WithConsumerOptionsRoutingKeys(c.routingKeys),
		rabbitmq.WithConsumerOptionsExchangeName(ExchangeName),
		rabbitmq.WithConsumerOptionsExchangeKind(ExchangeType),
		rabbitmq.WithConsumerOptionsExchangeDeclare,
		rabbitmq.WithConsumerOptionsQueueDurable,
		rabbitmq.WithConsumerOptionsQueueQuorum,
	)
	if err != nil {
		_ = c.conn.Close(context.Background())
		return err
	}
	c.client = consumer
	c.startOnce.Do(func() { close(c.started) })
	return consumer.Run(ctx, func(context.Context, *rabbitmq.ResponseWriter, rabbitmq.Delivery) rabbitmq.Action {
		return rabbitmq.Ack
	})
}

func (c *MQConsumer) Close(ctx context.Context) error {
	if c.client != nil {
		c.client.Close(ctx)
	}
	if c.publisher != nil {
		c.publisher.Close(ctx)
	}
	if c.conn != nil {
		return c.conn.Close(ctx)
	}
	return nil
}
