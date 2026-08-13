package main

import (
	"context"

	"campusmart/trade-storage/core/handler"
	"campusmart/trade-storage/core/util"
	"campusmart/trade-storage/kitex_gen/common"
	"campusmart/trade-storage/kitex_gen/trade_storage"
)

// TradeStorageServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type TradeStorageServiceImpl struct{}

func (s *TradeStorageServiceImpl) CreateOrder(ctx context.Context, req *trade_storage.CreateOrderReq) (*trade_storage.CreateOrderResp, error) {
	resp, err := handler.CreateOrder(ctx, req)
	if resp == nil {
		resp = trade_storage.NewCreateOrderResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeStorageServiceImpl) GetByID(ctx context.Context, req *trade_storage.GetByIDReq) (*trade_storage.GetOrderResp, error) {
	resp, err := handler.GetByID(ctx, req)
	if resp == nil {
		resp = trade_storage.NewGetOrderResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeStorageServiceImpl) ListByBuyer(ctx context.Context, req *trade_storage.ListByBuyerReq) (*trade_storage.ListOrdersResp, error) {
	resp, err := handler.ListByBuyer(ctx, req)
	if resp == nil {
		resp = trade_storage.NewListOrdersResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeStorageServiceImpl) ListBySeller(ctx context.Context, req *trade_storage.ListBySellerReq) (*trade_storage.ListOrdersResp, error) {
	resp, err := handler.ListBySeller(ctx, req)
	if resp == nil {
		resp = trade_storage.NewListOrdersResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeStorageServiceImpl) LatestByGoods(ctx context.Context, req *trade_storage.LatestByGoodsReq) (*trade_storage.GetOrderResp, error) {
	resp, err := handler.LatestByGoods(ctx, req)
	if resp == nil {
		resp = trade_storage.NewGetOrderResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeStorageServiceImpl) CancelCreated(ctx context.Context, req *trade_storage.CancelReq) (*trade_storage.CancelResp, error) {
	resp, err := handler.CancelCreated(ctx, req)
	if resp == nil {
		resp = trade_storage.NewCancelResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeStorageServiceImpl) MarkPaid(ctx context.Context, req *trade_storage.MarkPaidReq) (*trade_storage.MarkPaidResp, error) {
	resp, err := handler.MarkPaid(ctx, req)
	if resp == nil {
		resp = trade_storage.NewMarkPaidResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeStorageServiceImpl) SettlePaid(ctx context.Context, req *trade_storage.SettleReq) (*trade_storage.SettleResp, error) {
	resp, err := handler.SettlePaid(ctx, req)
	if resp == nil {
		resp = trade_storage.NewSettleResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeStorageServiceImpl) ListPendingOutbox(ctx context.Context, req *trade_storage.ListOutboxReq) (*trade_storage.ListOutboxResp, error) {
	resp, err := handler.ListPendingOutbox(ctx, req)
	if resp == nil {
		resp = trade_storage.NewListOutboxResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeStorageServiceImpl) MarkOutboxSent(ctx context.Context, req *trade_storage.OutboxIDReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.MarkOutboxSent(ctx, req)), nil
}

func (s *TradeStorageServiceImpl) MarkOutboxFailed(ctx context.Context, req *trade_storage.OutboxIDReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.MarkOutboxFailed(ctx, req)), nil
}
