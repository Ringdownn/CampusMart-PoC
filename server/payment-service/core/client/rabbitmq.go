package client

import (
	"campusmart/payment-service/core/constdef"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/mq"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	mqConn    *mq.Conn
	mqChannel *amqp.Channel
)

// InitRabbitMQ 声明 outbox 分发器要投递的 payment exchange。
func InitRabbitMQ() {
	conn, err := mq.Dial(config.LoadRabbitMQ())
	if err != nil {
		logs.Error("[payment-service] rabbitmq dial failed: %v", err)
		return
	}
	ch, err := conn.Channel()
	if err != nil {
		logs.Error("[payment-service] rabbitmq channel failed: %v", err)
		return
	}
	if err := mq.DeclareTopicExchange(ch, constdef.PaymentExchange); err != nil {
		logs.Error("[payment-service] declare %s failed: %v", constdef.PaymentExchange, err)
		return
	}
	mqConn = conn
	mqChannel = ch
	logs.Info("[payment-service] rabbitmq ready")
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
