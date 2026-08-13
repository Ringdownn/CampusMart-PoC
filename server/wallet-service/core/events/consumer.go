package events

import (
	"context"
	"encoding/json"

	"campusmart/pkg/logs"
	"campusmart/wallet-service/core/client"
	"campusmart/wallet-service/core/constdef"
	"campusmart/wallet-service/core/model"
	"campusmart/wallet-service/core/service"

	amqp "github.com/rabbitmq/amqp091-go"
)

// StartConsumers 订阅 payment.paid 和 trade.order.settled。
// 两个处理逻辑都靠 uk_order_flow_type 唯一索引保证幂等，消息重投是安全的。
func StartConsumers(ctx context.Context) {
	ch := client.MQChannel()
	if ch == nil {
		logs.Error("[wallet-service] rabbitmq unavailable, consumers disabled")
		return
	}

	paidMsgs, err := ch.Consume(constdef.PaymentPaidQueue, "", false, false, false, false, nil)
	if err != nil {
		logs.Error("[wallet-service] consume %s failed: %v", constdef.PaymentPaidQueue, err)
		return
	}
	settledMsgs, err := ch.Consume(constdef.OrderSettledQueue, "", false, false, false, false, nil)
	if err != nil {
		logs.Error("[wallet-service] consume %s failed: %v", constdef.OrderSettledQueue, err)
		return
	}

	go consumePaymentPaid(ctx, paidMsgs)
	go consumeOrderSettled(ctx, settledMsgs)
	logs.Info("[wallet-service] consumers started")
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
			err := service.HandlePaymentPaid(ctx, event.BuyerID, event.OrderID, event.OrderNo, event.Amount)
			if err != nil {
				logs.CtxError(ctx, "[consumePaymentPaid] failed, orderID=%d, err=%v", event.OrderID, err)
				_ = msg.Nack(false, true)
				continue
			}
			_ = msg.Ack(false)
		}
	}
}

func consumeOrderSettled(ctx context.Context, msgs <-chan amqp.Delivery) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-msgs:
			if !ok {
				return
			}
			var event model.OrderSettledEvent
			if err := json.Unmarshal(msg.Body, &event); err != nil {
				logs.CtxWarn(ctx, "[consumeOrderSettled] bad payload, dropping: %v", err)
				_ = msg.Ack(false)
				continue
			}
			err := service.HandleOrderSettled(ctx, event.SellerID, event.OrderID, event.OrderNo, event.Amount)
			if err != nil {
				logs.CtxError(ctx, "[consumeOrderSettled] failed, orderID=%d, err=%v", event.OrderID, err)
				_ = msg.Nack(false, true)
				continue
			}
			_ = msg.Ack(false)
		}
	}
}
