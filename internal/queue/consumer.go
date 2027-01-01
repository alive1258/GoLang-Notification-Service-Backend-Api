package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

type HandlerFunc func(ctx context.Context, body []byte) error

type Consumer struct {
	ch       *amqp.Channel
	queue    string
	handler  HandlerFunc
	logger   *zap.Logger
}

func NewConsumer(conn *amqp.Connection, queue string, handler HandlerFunc, logger *zap.Logger) (*Consumer, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	if err := ch.Qos(20, 0, false); err != nil {
		return nil, err
	}
	return &Consumer{ch: ch, queue: queue, handler: handler, logger: logger}, nil
}

func (c *Consumer) Start(ctx context.Context) error {
	deliveries, err := c.ch.Consume(c.queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case d, ok := <-deliveries:
				if !ok {
					return
				}
				c.process(d)
			}
		}
	}()
	return nil
}

func (c *Consumer) process(d amqp.Delivery) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := c.handler(ctx, d.Body); err != nil {
		// Requeue with a delay to avoid tight loops
		time.Sleep(2 * time.Second)
		if nerr := d.Nack(false, true); nerr != nil {
			c.logger.Error("nack failed", zap.Error(nerr))
		}
		c.logger.Error("handler failed", zap.Error(err), zap.String("queue", c.queue))
		return
	}
	if err := d.Ack(false); err != nil {
		c.logger.Error("ack failed", zap.Error(err))
	}
}

// Helper used by worker
func DecodeJob(body []byte) (map[string]any, error) {
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, fmt.Errorf("decode job: %w", err)
	}
	return m, nil
}