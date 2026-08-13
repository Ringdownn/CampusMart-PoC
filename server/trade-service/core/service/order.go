package service

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
	"campusmart/trade-service/core/client"
	"campusmart/trade-service/core/constdef"
	"campusmart/trade-service/core/model"
	"campusmart/trade-service/core/rpc"
	"campusmart/trade-service/kitex_gen/trade"
	"campusmart/trade-service/kitex_gen/trade_storage"
)

// CreateOrder 先通过 RPC 校验商品，创建订单，再创建对应的支付单。
// 支付单创建失败时把订单回滚成 CANCELLED，避免商品被一直占住。
func CreateOrder(ctx context.Context, buyerID, goodsID int64) (*trade.Order, error) {
	if buyerID <= 0 || goodsID <= 0 {
		return nil, werror.ParamsError
	}

	g, err := rpc.GetGoodsForOrder(ctx, goodsID)
	if err != nil {
		return nil, err
	}
	if g == nil || !g.Found {
		return nil, werror.GoodsNotFound
	}
	if g.PublishUserID == buyerID {
		return nil, werror.BuyOwnGoods
	}

	payTimeout := time.Duration(client.PayTimeoutMinutes()) * time.Minute
	order, err := rpc.CreateOrder(ctx, &trade_storage.CreateOrderReq{
		GoodsId:     goodsID,
		BuyerId:     buyerID,
		SellerId:    g.PublishUserID,
		Amount:      strconv.FormatInt(g.Price, 10) + ".00",
		OrderNo:     newOrderNo(),
		PayExpireAt: time.Now().Add(payTimeout).Format(constdef.TimeLayout),
	})
	if err != nil {
		return nil, err
	}

	if err := rpc.CreatePayment(ctx, order.GetOrderId(), order.GetOrderNo(), order.GetBuyerId(), order.GetAmount()); err != nil {
		if _, _, cancelErr := rpc.CancelCreated(ctx, order.GetOrderId(), constdef.CancelReasonCreatePaymentFailed); cancelErr != nil {
			logs.CtxError(ctx, "[CreateOrder] rollback cancel failed, orderID=%d, err=%v", order.GetOrderId(), cancelErr)
		}
		return nil, err
	}

	// 尽力而为：超时消息发丢了最多是订单不会自动取消，一直等买家操作。
	if err := client.PublishPaymentTimeout(ctx, order.GetOrderId(), order.GetOrderNo(), payTimeout); err != nil {
		logs.CtxWarn(ctx, "[CreateOrder] publish payment timeout failed, orderID=%d, err=%v", order.GetOrderId(), err)
	}
	return order, nil
}

// GetOrder 只允许买家或卖家查看订单。
func GetOrder(ctx context.Context, currentUserID, orderID int64) (*trade.Order, error) {
	order, err := rpc.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, werror.OrderNotFound
	}
	if order.GetBuyerId() != currentUserID && order.GetSellerId() != currentUserID {
		return nil, werror.OrderForbidden
	}
	return order, nil
}

func ListBuyerOrders(ctx context.Context, buyerID int64) ([]*trade.Order, error) {
	return rpc.ListByBuyer(ctx, buyerID)
}

func ListSellerOrders(ctx context.Context, sellerID int64) ([]*trade.Order, error) {
	return rpc.ListBySeller(ctx, sellerID)
}

// LatestOrderByGoods 供客户端决定商品详情页展示哪个操作按钮，
// 只有交易双方能查。
func LatestOrderByGoods(ctx context.Context, currentUserID, goodsID, buyerID, sellerID int64) (*trade.Order, error) {
	if currentUserID <= 0 || goodsID <= 0 || buyerID <= 0 || sellerID <= 0 {
		return nil, werror.ParamsError
	}
	if currentUserID != buyerID && currentUserID != sellerID {
		return nil, werror.OrderForbidden
	}
	return rpc.LatestByGoods(ctx, goodsID, buyerID, sellerID)
}

// CancelOrder 是买家主动取消未支付订单。
func CancelOrder(ctx context.Context, currentUserID, orderID int64, reason string) (*trade.Order, error) {
	order, err := rpc.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, werror.OrderNotFound
	}
	if order.GetBuyerId() != currentUserID {
		return nil, werror.OrderForbidden
	}
	if order.GetStatus() != constdef.OrderStatusCreated {
		return nil, werror.OrderNotCancelable
	}

	updatedOrder, updated, err := rpc.CancelCreated(ctx, orderID, reason)
	if err != nil {
		return nil, err
	}
	if updated {
		if err := rpc.ClosePayment(ctx, orderID); err != nil {
			logs.CtxWarn(ctx, "[CancelOrder] close payment failed, orderID=%d, err=%v", orderID, err)
		}
	}
	return updatedOrder, nil
}

// TimeoutCancel 由支付窗口到期后延迟队列的死信触发。
func TimeoutCancel(ctx context.Context, orderID int64) error {
	_, updated, err := rpc.CancelCreated(ctx, orderID, constdef.CancelReasonPayTimeout)
	if err != nil {
		return err
	}
	if updated {
		if err := rpc.ClosePayment(ctx, orderID); err != nil {
			logs.CtxWarn(ctx, "[TimeoutCancel] close payment failed, orderID=%d, err=%v", orderID, err)
		}
	}
	return nil
}

// MarkPaid 处理 payment.paid 事件，幂等性由存储层保证。
func MarkPaid(ctx context.Context, orderID int64, rawEvent string) error {
	_, err := rpc.MarkPaid(ctx, orderID, rawEvent)
	return err
}

// ConfirmReceipt 结算已支付订单，并通过事务型 outbox 投递 trade.order.settled，
// 保证给卖家入账的事件不会丢。
func ConfirmReceipt(ctx context.Context, currentUserID, orderID int64) (*trade.Order, error) {
	order, err := rpc.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, werror.OrderNotFound
	}
	if order.GetBuyerId() != currentUserID {
		return nil, werror.OrderForbidden
	}
	if order.GetStatus() != constdef.OrderStatusPaid {
		return nil, werror.OrderNotSettleable
	}

	payload, err := json.Marshal(model.OrderSettledEvent{
		EventID:   "trade-order-settled-" + order.GetOrderNo(),
		OrderID:   order.GetOrderId(),
		OrderNo:   order.GetOrderNo(),
		BuyerID:   order.GetBuyerId(),
		SellerID:  order.GetSellerId(),
		Amount:    order.GetAmount(),
		SettledAt: time.Now().Format(constdef.TimeLayout),
	})
	if err != nil {
		return nil, werror.ServiceError.WithCustomMessage(err.Error())
	}

	settled, updated, err := rpc.SettlePaid(ctx, orderID, string(payload))
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, werror.OrderNotSettleable
	}
	return settled, nil
}

func newOrderNo() string {
	now := time.Now()
	return "CM" + now.Format("20060102150405") + strconv.FormatInt(now.UnixNano()%1_000_000, 10)
}
