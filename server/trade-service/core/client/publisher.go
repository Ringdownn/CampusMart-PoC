package client

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"campusmart/pkg/werror"
	"campusmart/trade-service/core/constdef"
	"campusmart/trade-service/core/model"

	amqp "github.com/rabbitmq/amqp091-go"
)

// PublishPaymentTimeout 把订单投进延迟队列并设置单条消息的 TTL。
// TTL 到期后 RabbitMQ 会把它死信到 timeout exchange，
// 超时消费者收到后取消这笔未支付的订单。
func PublishPaymentTimeout(ctx context.Context, orderID int64, orderNo string, delay time.Duration) error {
	ch := MQChannel()
	if ch == nil {
		return werror.ServiceError.WithCustomMessage("rabbitmq unavailable")
	}
	body, err := json.Marshal(model.PaymentTimeoutEvent{OrderID: orderID, OrderNo: orderNo})
	if err != nil {
		return err
	}
	return ch.PublishWithContext(ctx, constdef.OrderDelayExchange, constdef.OrderTimeoutRoutingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Expiration:   strconv.FormatInt(delay.Milliseconds(), 10),
		Body:         body,
	})
}
