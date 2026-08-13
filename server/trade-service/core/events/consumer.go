package events

import (
	"context"
	"encoding/json"

	"campusmart/pkg/logs"
	"campusmart/trade-service/core/client"
	"campusmart/trade-service/core/constdef"
	"campusmart/trade-service/core/model"
	"campusmart/trade-service/core/service"

	amqp "github.com/rabbitmq/amqp091-go"
)

// StartConsumers 接上超时队列和 payment.paid 队列。
// 两个处理逻辑在存储层都是幂等的，消息重投始终安全。
func StartConsumers(ctx context.Context) {
	ch := client.MQChannel()
	if ch == nil {
		logs.Error("[trade-service] rabbitmq unavailable, consumers disabled")
		return
	}

	timeoutMsgs, err := ch.Consume(constdef.OrderTimeoutQueue, "", false, false, false, false, nil)
	if err != nil {
		logs.Error("[trade-service] consume %s failed: %v", constdef.OrderTimeoutQueue, err)
		return
	}
	paidMsgs, err := ch.Consume(constdef.PaymentPaidQueue, "", false, false, false, false, nil)
	if err != nil {
		logs.Error("[trade-service] consume %s failed: %v", constdef.PaymentPaidQueue, err)
		return
	}

	go consumeTimeout(ctx, timeoutMsgs)
	go consumePaymentPaid(ctx, paidMsgs)
	logs.Info("[trade-service] consumers started")
}

func consumeTimeout(ctx context.Context, msgs <-chan amqp.Delivery) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-msgs:
			if !ok {
				return
			}
			var event model.PaymentTimeoutEvent
			if err := json.Unmarshal(msg.Body, &event); err != nil {
				// 解不出来的消息重试多少次都没用：直接 ack 丢弃。
				logs.CtxWarn(ctx, "[consumeTimeout] bad payload, dropping: %v", err)
				_ = msg.Ack(false)
				continue
			}
			if err := service.TimeoutCancel(ctx, event.OrderID); err != nil {
				logs.CtxError(ctx, "[consumeTimeout] cancel failed, orderID=%d, err=%v", event.OrderID, err)
				_ = msg.Nack(false, true)
				continue
			}
			_ = msg.Ack(false)
		}
	}
}

func consumePaymentPaid(ctx context.Context, msgs <-chan amqp.Delivery) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-msgs:
			if !ok {
				return
			}
			var event model.PaymentPaidEvent
			if err := json.Unmarshal(msg.Body, &event); err != nil {
				logs.CtxWarn(ctx, "[consumePaymentPaid] bad payload, dropping: %v", err)
				_ = msg.Ack(false)
				continue
			}
			if err := service.MarkPaid(ctx, event.OrderID, string(msg.Body)); err != nil {
				logs.CtxError(ctx, "[consumePaymentPaid] mark paid failed, orderID=%d, err=%v", event.OrderID, err)
				_ = msg.Nack(false, true)
				continue
			}
			_ = msg.Ack(false)
		}
	}
}
