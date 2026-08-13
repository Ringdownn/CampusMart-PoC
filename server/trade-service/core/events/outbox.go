package events

import (
	"context"
	"time"

	"campusmart/pkg/logs"
	"campusmart/trade-service/core/client"
	"campusmart/trade-service/core/constdef"
	"campusmart/trade-service/core/rpc"

	amqp "github.com/rabbitmq/amqp091-go"
)

const outboxBatchSize = 20

// StartOutboxDispatcher 轮询 trade_outbox 并把待发事件投到 trade exchange。
// 事件是在结算事务内写入的，所以这个循环才是
// trade.order.settled 至少投递一次的真正保证。
func StartOutboxDispatcher(ctx context.Context) {
	if client.MQChannel() == nil {
		logs.Error("[trade-service] rabbitmq unavailable, outbox dispatcher disabled")
		return
	}

	go func() {
		ticker := time.NewTicker(constdef.OutboxInterval)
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
	logs.Info("[trade-service] outbox dispatcher started")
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
		err := ch.PublishWithContext(ctx, constdef.TradeExchange, event.GetRoutingKey(), false, false, amqp.Publishing{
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
