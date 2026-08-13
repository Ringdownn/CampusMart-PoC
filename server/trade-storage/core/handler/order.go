package handler

import (
	"context"

	"campusmart/pkg/werror"
	"campusmart/trade-storage/core/model"
	"campusmart/trade-storage/core/service"
	"campusmart/trade-storage/kitex_gen/trade"
	"campusmart/trade-storage/kitex_gen/trade_storage"
)

func CreateOrder(ctx context.Context, req *trade_storage.CreateOrderReq) (*trade_storage.CreateOrderResp, error) {
	payExpireAt, err := model.ParseTime(req.GetPayExpireAt())
	if err != nil {
		return nil, werror.ParamsError.WithCustomMessage("invalid payExpireAt: " + req.GetPayExpireAt())
	}
	o := &model.Order{
		OrderNo:     req.GetOrderNo(),
		GoodsID:     req.GetGoodsId(),
		BuyerID:     req.GetBuyerId(),
		SellerID:    req.GetSellerId(),
		Amount:      req.GetAmount(),
		PayExpireAt: payExpireAt,
	}
	created, err := service.CreateOrder(ctx, o)
	if err != nil {
		return nil, err
	}
	return &trade_storage.CreateOrderResp{Order: created.ToThrift()}, nil
}

func GetByID(ctx context.Context, req *trade_storage.GetByIDReq) (*trade_storage.GetOrderResp, error) {
	o, err := service.GetByID(ctx, req.GetOrderId())
	if err != nil {
		return nil, err
	}
	if o == nil {
		return &trade_storage.GetOrderResp{Found: false}, nil
	}
	return &trade_storage.GetOrderResp{Order: o.ToThrift(), Found: true}, nil
}

func ListByBuyer(ctx context.Context, req *trade_storage.ListByBuyerReq) (*trade_storage.ListOrdersResp, error) {
	list, err := service.ListByBuyer(ctx, req.GetBuyerId())
	if err != nil {
		return nil, err
	}
	return &trade_storage.ListOrdersResp{Orders: toThriftList(list)}, nil
}

func ListBySeller(ctx context.Context, req *trade_storage.ListBySellerReq) (*trade_storage.ListOrdersResp, error) {
	list, err := service.ListBySeller(ctx, req.GetSellerId())
	if err != nil {
		return nil, err
	}
	return &trade_storage.ListOrdersResp{Orders: toThriftList(list)}, nil
}

func LatestByGoods(ctx context.Context, req *trade_storage.LatestByGoodsReq) (*trade_storage.GetOrderResp, error) {
	o, err := service.LatestByGoods(ctx, req.GetGoodsId(), req.GetBuyerId(), req.GetSellerId())
	if err != nil {
		return nil, err
	}
	if o == nil {
		return &trade_storage.GetOrderResp{Found: false}, nil
	}
	return &trade_storage.GetOrderResp{Order: o.ToThrift(), Found: true}, nil
}

func CancelCreated(ctx context.Context, req *trade_storage.CancelReq) (*trade_storage.CancelResp, error) {
	o, updated, err := service.CancelCreated(ctx, req.GetOrderId(), req.GetReason())
	if err != nil {
		return nil, err
	}
	return &trade_storage.CancelResp{Order: toThriftOrNil(o), Updated: updated}, nil
}

func MarkPaid(ctx context.Context, req *trade_storage.MarkPaidReq) (*trade_storage.MarkPaidResp, error) {
	o, updated, err := service.MarkPaid(ctx, req.GetOrderId(), req.GetEventBody())
	if err != nil {
		return nil, err
	}
	return &trade_storage.MarkPaidResp{Order: toThriftOrNil(o), Updated: updated}, nil
}

func SettlePaid(ctx context.Context, req *trade_storage.SettleReq) (*trade_storage.SettleResp, error) {
	o, updated, err := service.SettlePaid(ctx, req.GetOrderId(), req.GetPayload())
	if err != nil {
		return nil, err
	}
	return &trade_storage.SettleResp{Order: toThriftOrNil(o), Updated: updated}, nil
}

func ListPendingOutbox(ctx context.Context, req *trade_storage.ListOutboxReq) (*trade_storage.ListOutboxResp, error) {
	events, err := service.ListPendingOutbox(ctx, int(req.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := make([]*trade_storage.OutboxEvent, 0, len(events))
	for _, e := range events {
		out = append(out, &trade_storage.OutboxEvent{
			Id:         e.ID,
			EventId:    e.EventID,
			EventType:  e.EventType,
			RoutingKey: e.RoutingKey,
			Payload:    e.Payload,
			Status:     e.Status,
		})
	}
	return &trade_storage.ListOutboxResp{Events: out}, nil
}

func MarkOutboxSent(ctx context.Context, req *trade_storage.OutboxIDReq) error {
	return service.MarkOutboxSent(ctx, req.GetId())
}

func MarkOutboxFailed(ctx context.Context, req *trade_storage.OutboxIDReq) error {
	return service.MarkOutboxFailed(ctx, req.GetId())
}

func toThriftList(list []*model.Order) []*trade.Order {
	out := make([]*trade.Order, 0, len(list))
	for _, o := range list {
		out = append(out, o.ToThrift())
	}
	return out
}

func toThriftOrNil(o *model.Order) *trade.Order {
	if o == nil {
		return nil
	}
	return o.ToThrift()
}
