package main

import (
	"context"

	"campusmart/trade-service/core/handler"
	"campusmart/trade-service/core/util"
	"campusmart/trade-service/kitex_gen/common"
	"campusmart/trade-service/kitex_gen/trade"
)

// TradeServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type TradeServiceImpl struct{}

func (s *TradeServiceImpl) CreateOrder(ctx context.Context, req *trade.CreateOrderReq) (*trade.CreateOrderResp, error) {
	resp, err := handler.CreateOrder(ctx, req)
	if resp == nil {
		resp = trade.NewCreateOrderResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeServiceImpl) BuyerOrders(ctx context.Context) (*trade.ListOrdersResp, error) {
	resp, err := handler.BuyerOrders(ctx)
	if resp == nil {
		resp = trade.NewListOrdersResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeServiceImpl) SellerOrders(ctx context.Context) (*trade.ListOrdersResp, error) {
	resp, err := handler.SellerOrders(ctx)
	if resp == nil {
		resp = trade.NewListOrdersResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeServiceImpl) LatestOrderByGoods(ctx context.Context, req *trade.ByGoodsReq) (*trade.GetOrderResp, error) {
	resp, err := handler.LatestOrderByGoods(ctx, req)
	if resp == nil {
		resp = trade.NewGetOrderResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeServiceImpl) GetOrder(ctx context.Context, req *trade.OrderIDReq) (*trade.GetOrderResp, error) {
	resp, err := handler.GetOrder(ctx, req)
	if resp == nil {
		resp = trade.NewGetOrderResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *TradeServiceImpl) CancelOrder(ctx context.Context, req *trade.CancelReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.CancelOrder(ctx, req)), nil
}

func (s *TradeServiceImpl) ConfirmReceipt(ctx context.Context, req *trade.OrderIDReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.ConfirmReceipt(ctx, req)), nil
}
