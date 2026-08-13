// Package trade 提供 /app/orders/** 路由。
package trade

import (
	"context"

	"campusmart/campusmart_api/biz/rpc"
	"campusmart/campusmart_api/biz/util"
	"campusmart/campusmart_api/kitex_gen/trade"
	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
)

// CreateBody 是 POST /app/orders 的请求体。
type CreateBody struct {
	GoodsID int64 `json:"goodsId"`
}

// Create 处理 POST /app/orders。
func Create(c context.Context, ctx *app.RequestContext) {
	var body CreateBody
	if err := ctx.BindJSON(&body); err != nil {
		util.Fail(ctx, werror.ParamsError)
		return
	}

	resp, err := rpc.TradeCli.CreateOrder(rpc.WithCaller(c, ctx), &trade.CreateOrderReq{GoodsId: body.GoodsID})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetOrder())
}

// BuyerOrders 处理 GET /app/orders/buyer。
func BuyerOrders(c context.Context, ctx *app.RequestContext) {
	resp, err := rpc.TradeCli.BuyerOrders(rpc.WithCaller(c, ctx))
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, orders(resp))
}

// SellerOrders 处理 GET /app/orders/seller。
func SellerOrders(c context.Context, ctx *app.RequestContext) {
	resp, err := rpc.TradeCli.SellerOrders(rpc.WithCaller(c, ctx))
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, orders(resp))
}

// ByGoods 处理 GET /app/orders/by-goods，没有对应订单时 data 返回 null。
func ByGoods(c context.Context, ctx *app.RequestContext) {
	goodsID, err := util.QueryInt64(ctx, "goodsId")
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	buyerID, err := util.QueryInt64(ctx, "buyerId")
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	sellerID, err := util.QueryInt64(ctx, "sellerId")
	if err != nil {
		util.Fail(ctx, err)
		return
	}

	resp, rpcErr := rpc.TradeCli.LatestOrderByGoods(rpc.WithCaller(c, ctx), &trade.ByGoodsReq{
		GoodsId:  goodsID,
		BuyerId:  buyerID,
		SellerId: sellerID,
	})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	if !resp.GetFound() {
		util.OK(ctx, nil)
		return
	}
	util.OK(ctx, resp.GetOrder())
}

// Get 处理 GET /app/orders/:orderId。
func Get(c context.Context, ctx *app.RequestContext) {
	orderID, err := pathInt64(ctx, "orderId")
	if err != nil {
		util.Fail(ctx, err)
		return
	}

	resp, rpcErr := rpc.TradeCli.GetOrder(rpc.WithCaller(c, ctx), &trade.OrderIDReq{OrderId: orderID})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetOrder())
}

// CancelBody 携带可选的取消原因。
type CancelBody struct {
	Reason string `json:"reason"`
}

// Cancel 处理 POST /app/orders/:orderId/cancel。
func Cancel(c context.Context, ctx *app.RequestContext) {
	orderID, err := pathInt64(ctx, "orderId")
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	var body CancelBody
	// 取消原因是可选的，请求体为空或格式不对都不算错误。
	_ = ctx.BindJSON(&body)

	resp, rpcErr := rpc.TradeCli.CancelOrder(rpc.WithCaller(c, ctx), &trade.CancelReq{
		OrderId: orderID,
		Reason:  body.Reason,
	})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, true)
}

// ConfirmReceipt 处理 POST /app/orders/:orderId/confirm-receipt。
func ConfirmReceipt(c context.Context, ctx *app.RequestContext) {
	orderID, err := pathInt64(ctx, "orderId")
	if err != nil {
		util.Fail(ctx, err)
		return
	}

	resp, rpcErr := rpc.TradeCli.ConfirmReceipt(rpc.WithCaller(c, ctx), &trade.OrderIDReq{OrderId: orderID})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, true)
}

func orders(resp *trade.ListOrdersResp) []*trade.Order {
	out := resp.GetOrders()
	if out == nil {
		return []*trade.Order{}
	}
	return out
}

func pathInt64(ctx *app.RequestContext, name string) (int64, error) {
	raw := ctx.Param(name)
	if raw == "" {
		return 0, werror.ParamsError.WithCustomMessage("missing path param: " + name)
	}
	var v int64
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return 0, werror.ParamsError.WithCustomMessage("invalid path param: " + name)
		}
		v = v*10 + int64(ch-'0')
	}
	return v, nil
}
