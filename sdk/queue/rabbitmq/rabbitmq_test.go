package rabbitmq

import (
	"testing"

	"github.com/mkrss/rabbitmq-go"
	amqp "github.com/rabbitmq/amqp091-go"
)

func TestMessageFromDeliveryDoesNotTreatDeliveryTagAsRetryCount(t *testing.T) {
	delivery := rabbitmq.Delivery{Delivery: amqp.Delivery{
		DeliveryTag: 37,
		Redelivered: true,
		Body:        []byte("payload"),
		RoutingKey:  "events.created",
		Exchange:    "events",
		MessageId:   "message-1",
	}}

	got := messageFromDelivery(delivery)
	if got.GetErrorCount() != 1 {
		t.Fatalf("redelivery error count = %d, want 1 (redelivery flag only)", got.GetErrorCount())
	}
	if got.GetRoutingKey() != "events.created" || got.GetExchange() != "events" || got.GetId() != "message-1" {
		t.Fatalf("message metadata was not preserved: %+v", got)
	}
}
