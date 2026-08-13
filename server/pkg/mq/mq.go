package mq

import (
	"fmt"

	"campusmart/pkg/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Conn struct {
	*amqp.Connection
}

func Dial(cfg config.RabbitMQConfig) (*Conn, error) {
	c, err := amqp.Dial(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("rabbitmq dial: %w", err)
	}
	return &Conn{Connection: c}, nil
}

func (c *Conn) Channel() (*amqp.Channel, error) {
	return c.Connection.Channel()
}

const (
	IndexExchange   = "index_exchange"
	IndexUpdateBase = "index.update.base"
	IndexUpdateAI   = "index.update.ai"
	TaggingExchange = "tagging_exchange"
	TaggingTask     = "tagging.task"

	PaymentExchange = "campusmart.payment.exchange"
	PaymentPaidKey  = "payment.paid"
	TradeExchange   = "campusmart.trade.exchange"
	TradeSettledKey = "trade.order.settled"
)

func PublishJSON(ch *amqp.Channel, exchange, routingKey string, body []byte) error {
	return ch.Publish(exchange, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})
}

func DeclareDirectExchange(ch *amqp.Channel, name string) error {
	return ch.ExchangeDeclare(name, "direct", true, false, false, false, nil)
}

func DeclareTopicExchange(ch *amqp.Channel, name string) error {
	return ch.ExchangeDeclare(name, "topic", true, false, false, false, nil)
}
