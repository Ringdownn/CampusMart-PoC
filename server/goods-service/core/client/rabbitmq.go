package client

import (
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/mq"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	mqConn    *mq.Conn
	mqChannel *amqp.Channel
)

// InitRabbitMQ 建连并声明索引 exchange。broker 挂掉不能阻止服务启动：
// 建索引本来就是尽力而为，和原 Java 服务用 RabbitTemplate 发送时的语义一致。
func InitRabbitMQ() {
	conn, err := mq.Dial(config.LoadRabbitMQ())
	if err != nil {
		logs.Error("[goods-service] rabbitmq dial failed, indexing disabled: %v", err)
		return
	}
	ch, err := conn.Channel()
	if err != nil {
		logs.Error("[goods-service] rabbitmq channel failed, indexing disabled: %v", err)
		return
	}
	if err := mq.DeclareDirectExchange(ch, mq.IndexExchange); err != nil {
		logs.Error("[goods-service] declare %s failed: %v", mq.IndexExchange, err)
		return
	}
	mqConn = conn
	mqChannel = ch
	logs.Info("[goods-service] rabbitmq ready")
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
