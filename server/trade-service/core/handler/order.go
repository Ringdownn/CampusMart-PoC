package handler

import (
	"context"

	"campusmart/pkg/metainfo"
	"campusmart/pkg/werror"
	"campusmart/trade-service/core/service"
	"campusmart/trade-service/kitex_gen/trade"
)

// currentUserID 读取 campusmart_api 放进 metainfo 的调用方身份。
func currentUserID(ctx context.Context) (int64, error) {
	userID, ok := metainfo.UserID(ctx)
	if !ok || userID <= 0 {
		return 0, werror.AppLoginAuth
	}
	return userID, nil
}

func CreateOrder(ctx context.Context, req *trade.CreateOrderReq) (*trade.CreateOrderResp, error) {
	buyerID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	order, err := service.CreateOrder(ctx, buyerID, req.GetGoodsId())
	if err != nil {
		return nil, err
	}
	return &trade.CreateOrderResp{Order: order}, nil
}

func BuyerOrders(ctx context.Context) (*trade.ListOrdersResp, error) {
	buyerID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	orders, err := service.ListBuyerOrders(ctx, buyerID)
	if err != nil {
		return nil, err
	}
	return &trade.ListOrdersResp{Orders: orders}, nil
}

func SellerOrders(ctx context.Context) (*trade.ListOrdersResp, error) {
	sellerID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	orders, err := service.ListSellerOrders(ctx, sellerID)
	if err != nil {
		return nil, err
	}
	return &trade.ListOrdersResp{Orders: orders}, nil
}

func LatestOrderByGoods(ctx context.Context, req *trade.ByGoodsReq) (*trade.GetOrderResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	order, err := service.LatestOrderByGoods(ctx, userID, req.GetGoodsId(), req.GetBuyerId(), req.GetSellerId())
	if err != nil {
		return nil, err
	}
	if order == nil {
		return &trade.GetOrderResp{Found: false}, nil
	}
	return &trade.GetOrderResp{Order: order, Found: true}, nil
}

func GetOrder(ctx context.Context, req *trade.OrderIDReq) (*trade.GetOrderResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	order, err := service.GetOrder(ctx, userID, req.GetOrderId())
	if err != nil {
		return nil, err
	}
	return &trade.GetOrderResp{Order: order, Found: true}, nil
}

func CancelOrder(ctx context.Context, req *trade.CancelReq) error {
	userID, err := currentUserID(ctx)
	if err != nil {
		return err
	}
	_, err = service.CancelOrder(ctx, userID, req.GetOrderId(), req.GetReason())
	return err
}

func ConfirmReceipt(ctx context.Context, req *trade.OrderIDReq) error {
	userID, err := currentUserID(ctx)
	if err != nil {
		return err
	}
	_, err = service.ConfirmReceipt(ctx, userID, req.GetOrderId())
	return err
}
