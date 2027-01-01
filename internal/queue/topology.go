package queue

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	ExchangeNotifications = "notifications"
	QueueEmail            = "notifications.email"
	QueueSMS              = "notifications.sms"
	QueuePush             = "notifications.push"
	QueueDLQ              = "notifications.dlq"
	RoutingKeyEmail       = "notification.email"
	RoutingKeySMS         = "notification.sms"
	RoutingKeyPush        = "notification.push"
)

func DeclareTopology(ch *amqp.Channel, exchange string) error {
	if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}
	queues := []struct {
		name, key string
	}{
		{QueueEmail, RoutingKeyEmail},
		{QueueSMS, RoutingKeySMS},
		{QueuePush, RoutingKeyPush},
	}
	for _, q := range queues {
		if _, err := ch.QueueDeclare(q.name, true, false, false, false, amqp.Table{
			"x-dead-letter-exchange":    exchange,
			"x-dead-letter-routing-key": "notification.dlq",
		}); err != nil {
			return err
		}
		if err := ch.QueueBind(q.name, q.key, exchange, false, nil); err != nil {
			return err
		}
	}
	_, err := ch.QueueDeclare(QueueDLQ, true, false, false, false, nil)
	if err != nil {
		return err
	}
	return ch.QueueBind(QueueDLQ, "notification.dlq", exchange, false, nil)
}

// keep context import used
var _ = context.Background