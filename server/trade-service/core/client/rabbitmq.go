package client

import (
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/mq"
	"campusmart/trade-service/core/constdef"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	mqConn    *mq.Conn
	mqChannel *amqp.Channel
)

// InitRabbitMQ 声明与 gin 版完全相同的拓扑，保证已有绑定和在途消息继续可用：
//   - 延迟 exchange（direct）-> 带 TTL 的延迟队列，支付窗口结束后死信到超时 exchange
//   - 超时 exchange（topic）-> 超时队列，消费后自动取消订单
//   - 支付 exchange（topic）-> 已支付队列，消费后把订单标记为已支付
//   - 交易 exchange（topic）-> outbox 分发器的投递目标
func InitRabbitMQ() {
	conn, err := mq.Dial(config.LoadRabbitMQ())
	if err != nil {
		logs.Error("[trade-service] rabbitmq dial failed: %v", err)
		return
	}
	ch, err := conn.Channel()
	if err != nil {
		logs.Error("[trade-service] rabbitmq channel failed: %v", err)
		return
	}
	if err := declare(ch); err != nil {
		logs.Error("[trade-service] rabbitmq declare failed: %v", err)
		return
	}
	mqConn = conn
	mqChannel = ch
	logs.Info("[trade-service] rabbitmq ready")
}

func declare(ch *amqp.Channel) error {
	for _, name := range []string{constdef.TradeExchange, constdef.PaymentExchange, constdef.OrderTimeoutExchange} {
		if err := mq.DeclareTopicExchange(ch, name); err != nil {
			return err
		}
	}
	if err := mq.DeclareDirectExchange(ch, constdef.OrderDelayExchange); err != nil {
		return err
	}

	if _, err := ch.QueueDeclare(constdef.OrderDelayQueue, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange":    constdef.OrderTimeoutExchange,
		"x-dead-letter-routing-key": constdef.OrderTimeoutRoutingKey,
	}); err != nil {
		return err
	}
	if err := ch.QueueBind(constdef.OrderDelayQueue, constdef.OrderTimeoutRoutingKey, constdef.OrderDelayExchange, false, nil); err != nil {
		return err
	}

	if _, err := ch.QueueDeclare(constdef.OrderTimeoutQueue, true, false, false, false, nil); err != nil {
		return err
	}
	if err := ch.QueueBind(constdef.OrderTimeoutQueue, constdef.OrderTimeoutRoutingKey, constdef.OrderTimeoutExchange, false, nil); err != nil {
		return err
	}

	if _, err := ch.QueueDeclare(constdef.PaymentPaidQueue, true, false, false, false, nil); err != nil {
		return err
	}
	return ch.QueueBind(constdef.PaymentPaidQueue, constdef.PaymentPaidRoutingKey, constdef.PaymentExchange, false, nil)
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

// PayTimeoutMinutes 是买家的支付时限，超时订单自动取消。
func PayTimeoutMinutes() int {
	return config.EnvInt("PAY_TIMEOUT_MINUTES", 15)
}
