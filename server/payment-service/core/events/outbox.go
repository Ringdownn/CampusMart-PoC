package events

import (
	"context"
	"time"

	"campusmart/payment-service/core/client"
	"campusmart/payment-service/core/constdef"
	"campusmart/payment-service/core/rpc"
	"campusmart/pkg/logs"

	amqp "github.com/rabbitmq/amqp091-go"
)

const outboxBatchSize = 20

// StartOutboxDispatcher 轮询 payment_outbox 并把待发事件投到 payment exchange。
// outbox 记录是在结算支付的同一次调用里写入的，所以这个循环
// 才是 payment.paid 至少投递一次给 trade 和 wallet 的保证。
func StartOutboxDispatcher(ctx context.Context) {
	if client.MQChannel() == nil {
		logs.Error("[payment-service] rabbitmq unavailable, outbox dispatcher disabled")
		return
	}

	go func() {
		ticker := time.NewTicker(constdef.OutboxInterval * time.Second)
		defer ticker.Stop()

		dispatch(ctx)
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				dispatch(ctx)
			}
		}
	}()
	logs.Info("[payment-service] outbox dispatcher started")
}

func dispatch(ctx context.Context) {
	ch := client.MQChannel()
	if ch == nil {
		return
	}

	events, err := rpc.ListPendingOutbox(ctx, outboxBatchSize)
	if err != nil {
		logs.CtxError(ctx, "[dispatch] list outbox failed: %v", err)
		return
	}

	for _, event := range events {
		err := ch.PublishWithContext(ctx, constdef.PaymentExchange, event.GetRoutingKey(), false, false, amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			MessageId:    event.GetEventId(),
			Type:         event.GetEventType(),
			Timestamp:    time.Now(),
			Body:         []byte(event.GetPayload()),
		})
		if err != nil {
			logs.CtxError(ctx, "[dispatch] publish %s failed: %v", event.GetEventId(), err)
			if markErr := rpc.MarkOutboxFailed(ctx, event.GetId()); markErr != nil {
				logs.CtxError(ctx, "[dispatch] mark failed for %s: %v", event.GetEventId(), markErr)
			}
			continue
		}
		if err := rpc.MarkOutboxSent(ctx, event.GetId()); err != nil {
			logs.CtxError(ctx, "[dispatch] mark sent for %s failed: %v", event.GetEventId(), err)
		}
	}
}
