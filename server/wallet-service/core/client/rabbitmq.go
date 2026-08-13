package client

import (
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/mq"
	"campusmart/wallet-service/core/constdef"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	mqConn    *mq.Conn
	mqChannel *amqp.Channel
)

// InitRabbitMQ 声明钱包消费的两个队列：
// payment.paid（买家资金托管入账）和 trade.order.settled（卖家收入）。
func InitRabbitMQ() {
	conn, err := mq.Dial(config.LoadRabbitMQ())
	if err != nil {
		logs.Error("[wallet-service] rabbitmq dial failed: %v", err)
		return
	}
	ch, err := conn.Channel()
	if err != nil {
		logs.Error("[wallet-service] rabbitmq channel failed: %v", err)
		return
	}
	if err := declare(ch); err != nil {
		logs.Error("[wallet-service] rabbitmq declare failed: %v", err)
		return
	}
	mqConn = conn
	mqChannel = ch
	logs.Info("[wallet-service] rabbitmq ready")
}

func declare(ch *amqp.Channel) error {
	if err := mq.DeclareTopicExchange(ch, constdef.PaymentExchange); err != nil {
		return err
	}
	if err := mq.DeclareTopicExchange(ch, constdef.TradeExchange); err != nil {
		return err
	}

	if _, err := ch.QueueDeclare(constdef.PaymentPaidQueue, true, false, false, false, nil); err != nil {
		return err
	}
	if err := ch.QueueBind(constdef.PaymentPaidQueue, constdef.PaymentPaidRoutingKey, constdef.PaymentExchange, false, nil); err != nil {
		return err
	}

	if _, err := ch.QueueDeclare(constdef.OrderSettledQueue, true, false, false, false, nil); err != nil {
		return err
	}
	return ch.QueueBind(constdef.OrderSettledQueue, constdef.TradeSettledKey, constdef.TradeExchange, false, nil)
}

// MQChannel 在启动时连不上 broker 的情况下返回 nil。
func MQChannel() *amqp.Channel {
	return mqChannel
}

func CloseRabbitMQ() {
	if mqChannel != nil {
		_ = mqChannel.Close()
	}
	if mqConn != nil {
		_ = mqConn.Close()
	}
}
