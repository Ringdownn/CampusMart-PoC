package rpc

import (
	"context"

	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
	"campusmart/trade-service/kitex_gen/trade"
	"campusmart/trade-service/kitex_gen/trade_storage"
	"campusmart/trade-service/kitex_gen/trade_storage/tradestorageservice"
)

var tradeStorageCli tradestorageservice.Client

func MustInitTradeStorage() {
	opts, err := bootstrap.NewClientOptions("trade-storage", config.Env("TRADE_STORAGE_ADDR", ""))
	if err != nil {
		panic("init trade-storage client failed: " + err.Error())
	}
	cli, err := tradestorageservice.NewClient("trade-storage", opts...)
	if err != nil {
		panic("init trade-storage client failed: " + err.Error())
	}
	tradeStorageCli = cli
	logs.Info("[trade-service] trade-storage client ready")
}

func CreateOrder(ctx context.Context, req *trade_storage.CreateOrderReq) (*trade.Order, error) {
	resp, err := tradeStorageCli.CreateOrder(ctx, req)
	if err != nil {
		logs.CtxError(ctx, "[CreateOrder] rpc failed, goodsID=%d, err=%v", req.GetGoodsId(), err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetOrder(), nil
}

// GetOrder 在订单不存在时返回 (nil, nil)。
func GetOrder(ctx context.Context, orderID int64) (*trade.Order, error) {
	resp, err := tradeStorageCli.GetByID(ctx, &trade_storage.GetByIDReq{OrderId: orderID})
	if err != nil {
		logs.CtxError(ctx, "[GetOrder] rpc failed, orderID=%d, err=%v", orderID, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	if !resp.GetFound() {
		return nil, nil
	}
	return resp.GetOrder(), nil
}

func ListByBuyer(ctx context.Context, buyerID int64) ([]*trade.Order, error) {
	resp, err := tradeStorageCli.ListByBuyer(ctx, &trade_storage.ListByBuyerReq{BuyerId: buyerID})
	if err != nil {
		logs.CtxError(ctx, "[ListByBuyer] rpc failed, buyerID=%d, err=%v", buyerID, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetOrders(), nil
}

func ListBySeller(ctx context.Context, sellerID int64) ([]*trade.Order, error) {
	resp, err := tradeStorageCli.ListBySeller(ctx, &trade_storage.ListBySellerReq{SellerId: sellerID})
	if err != nil {
		logs.CtxError(ctx, "[ListBySeller] rpc failed, sellerID=%d, err=%v", sellerID, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetOrders(), nil
}

// LatestByGoods 在没有对应订单时返回 (nil, nil)。
func LatestByGoods(ctx context.Context, goodsID, buyerID, sellerID int64) (*trade.Order, error) {
	resp, err := tradeStorageCli.LatestByGoods(ctx, &trade_storage.LatestByGoodsReq{
		GoodsId:  goodsID,
		BuyerId:  buyerID,
		SellerId: sellerID,
	})
	if err != nil {
		logs.CtxError(ctx, "[LatestByGoods] rpc failed, goodsID=%d, err=%v", goodsID, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	if !resp.GetFound() {
		return nil, nil
	}
	return resp.GetOrder(), nil
}

func CancelCreated(ctx context.Context, orderID int64, reason string) (*trade.Order, bool, error) {
	resp, err := tradeStorageCli.CancelCreated(ctx, &trade_storage.CancelReq{OrderId: orderID, Reason: reason})
	if err != nil {
		logs.CtxError(ctx, "[CancelCreated] rpc failed, orderID=%d, err=%v", orderID, err)
		return nil, false, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, false, err
	}
	return resp.GetOrder(), resp.GetUpdated(), nil
}

func MarkPaid(ctx context.Context, orderID int64, eventBody string) (bool, error) {
	resp, err := tradeStorageCli.MarkPaid(ctx, &trade_storage.MarkPaidReq{OrderId: orderID, EventBody: eventBody})
	if err != nil {
		logs.CtxError(ctx, "[MarkPaid] rpc failed, orderID=%d, err=%v", orderID, err)
		return false, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return false, err
	}
	return resp.GetUpdated(), nil
}

func SettlePaid(ctx context.Context, orderID int64, payload string) (*trade.Order, bool, error) {
	resp, err := tradeStorageCli.SettlePaid(ctx, &trade_storage.SettleReq{OrderId: orderID, Payload: payload})
	if err != nil {
		logs.CtxError(ctx, "[SettlePaid] rpc failed, orderID=%d, err=%v", orderID, err)
		return nil, false, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, false, err
	}
	return resp.GetOrder(), resp.GetUpdated(), nil
}

func ListPendingOutbox(ctx context.Context, limit int32) ([]*trade_storage.OutboxEvent, error) {
	resp, err := tradeStorageCli.ListPendingOutbox(ctx, &trade_storage.ListOutboxReq{Limit: limit})
	if err != nil {
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetEvents(), nil
}

func MarkOutboxSent(ctx context.Context, id int64) error {
	resp, err := tradeStorageCli.MarkOutboxSent(ctx, &trade_storage.OutboxIDReq{Id: id})
	if err != nil {
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}

func MarkOutboxFailed(ctx context.Context, id int64) error {
	resp, err := tradeStorageCli.MarkOutboxFailed(ctx, &trade_storage.OutboxIDReq{Id: id})
	if err != nil {
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}
