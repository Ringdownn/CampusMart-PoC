package handler

import (
	"context"

	"campusmart/payment-storage/core/constdef"
	"campusmart/payment-storage/core/model"
	"campusmart/payment-storage/core/service"
	"campusmart/payment-storage/kitex_gen/payment_storage"
)

func CreateOutbox(ctx context.Context, req *payment_storage.CreateOutboxReq) error {
	e := req.GetEvent()
	if e == nil {
		return nil
	}
	return service.CreateOutbox(ctx, &model.PaymentOutbox{
		EventID:    e.GetEventId(),
		EventType:  e.GetEventType(),
		RoutingKey: e.GetRoutingKey(),
		Payload:    e.GetPayload(),
		Status:     constdef.OutboxStatusNew,
	})
}

func ListPendingOutbox(ctx context.Context, req *payment_storage.ListOutboxReq) (*payment_storage.ListOutboxResp, error) {
	events, err := service.ListPendingOutbox(ctx, int(req.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := make([]*payment_storage.OutboxEvent, 0, len(events))
	for _, e := range events {
		out = append(out, &payment_storage.OutboxEvent{
			Id:         e.ID,
			EventId:    e.EventID,
			EventType:  e.EventType,
			RoutingKey: e.RoutingKey,
			Payload:    e.Payload,
		})
	}
	return &payment_storage.ListOutboxResp{Events: out}, nil
}

func MarkOutboxSent(ctx context.Context, req *payment_storage.OutboxIDReq) error {
	return service.MarkOutboxSent(ctx, req.GetId())
}

func MarkOutboxFailed(ctx context.Context, req *payment_storage.OutboxIDReq) error {
	return service.MarkOutboxFailed(ctx, req.GetId())
}
