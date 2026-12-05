package mq

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/mkrss/plus-core/pkg/v2/puller/model"
	"log"
	"time"

	"github.com/mkrss/rabbitmq-go"
)

type MQProducer struct {
	conn     *rabbitmq.Conn
	client   *rabbitmq.Publisher
	exchange string
}

func Build() {

}

func NewMQProducer(ctx context.Context, url string) (*MQProducer, error) {
	conn, err := rabbitmq.NewConn(
		ctx,
		url,
		rabbitmq.WithConnectionOptionsLogging,
	)
	if err != nil {
		return nil, err
	}
	publisher, err := rabbitmq.NewPublisher(
		ctx,
		conn,
		rabbitmq.WithPublisherOptionsLogging,
		rabbitmq.WithPublisherOptionsExchangeName(ExchangeName),
		rabbitmq.WithPublisherOptionsExchangeKind(ExchangeType),
		rabbitmq.WithPublisherOptionsExchangeDeclare,
		rabbitmq.WithPublisherOptionsConfirm,
	)
	if err != nil {
		_ = conn.Close(context.Background())
		return nil, err
	}
	publisher.NotifyReturn(func(returned rabbitmq.Return) {
		log.Printf("rabbitmq returned unroutable message: exchange=%s routing_key=%s reply=%s", returned.Exchange, returned.RoutingKey, returned.ReplyText)
	})
	return &MQProducer{conn: conn, client: publisher, exchange: ExchangeName}, nil
}

func (p *MQProducer) PushCompensateTask(ctx context.Context, vendor string, start, end time.Time) error {
	msg := model.CompensateMessage{Vendor: vendor, Start: start, End: end}
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal compensate message: %w", err)
	}
	routingKey := fmt.Sprintf("%s.%s", RoutingKeyPrefix, vendor)
	confirms, err := p.client.PublishWithDeferredConfirmWithContext(ctx, payload, []string{routingKey},
		rabbitmq.WithPublishOptionsContentType("application/json"),
		rabbitmq.WithPublishOptionsMandatory,
		rabbitmq.WithPublishOptionsPersistentDelivery,
		rabbitmq.WithPublishOptionsExchange(p.exchange),
	)
	if err != nil {
		return err
	}
	for _, confirmation := range confirms {
		acked, err := confirmation.WaitContext(ctx)
		if err != nil {
			return err
		}
		if !acked {
			return fmt.Errorf("rabbitmq broker negatively acknowledged compensate message")
		}
	}
	return nil
}

func (p *MQProducer) Close(ctx context.Context) error {
	if p.client != nil {
		p.client.Close(ctx)
	}
	if p.conn != nil {
		err := p.conn.Close(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}
