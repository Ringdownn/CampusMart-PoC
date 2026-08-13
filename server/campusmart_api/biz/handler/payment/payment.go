// Package payment 提供 /app/alipay/**、/app/payments/** 以及支付宝回调路由。
package payment

import (
	"context"

	"campusmart/campusmart_api/biz/rpc"
	"campusmart/campusmart_api/biz/util"
	"campusmart/campusmart_api/kitex_gen/payment"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// BindBody 是 POST /app/alipay/bind/mock 的请求体。
type BindBody struct {
	AlipayUserID  string `json:"alipayUserId"`
	AlipayLoginID string `json:"alipayLoginId"`
	Nickname      string `json:"nickname"`
}

// BindMock 处理 POST /app/alipay/bind/mock。
func BindMock(c context.Context, ctx *app.RequestContext) {
	var body BindBody
	if err := ctx.BindJSON(&body); err != nil {
		util.Fail(ctx, werror.ParamsError)
		return
	}

	resp, err := rpc.PaymentCli.BindMock(rpc.WithCaller(c, ctx), &payment.BindMockReq{
		AlipayUserId:  body.AlipayUserID,
		AlipayLoginId: body.AlipayLoginID,
		Nickname:      body.Nickname,
	})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetBindInfo())
}

// GetBind 处理 GET /app/alipay/bind。
func GetBind(c context.Context, ctx *app.RequestContext) {
	resp, err := rpc.PaymentCli.GetBind(rpc.WithCaller(c, ctx))
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetBindInfo())
}

// Unbind 处理 DELETE /app/alipay/bind。
func Unbind(c context.Context, ctx *app.RequestContext) {
	resp, err := rpc.PaymentCli.Unbind(rpc.WithCaller(c, ctx))
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, true)
}

// InternalGetBind 处理 GET /internal/alipay/binds/:userId，供服务间调用。
// 保留这个路由是为了兼容旧的路由表。
func InternalGetBind(c context.Context, ctx *app.RequestContext) {
	userID, err := pathInt64(ctx, "userId")
	if err != nil {
		util.Fail(ctx, err)
		return
	}

	resp, rpcErr := rpc.PaymentCli.InternalGetBind(rpc.WithCaller(c, ctx), &payment.GetBindByUserReq{UserId: userID})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetBindInfo())
}

// PayAlipay 处理 POST /app/orders/:orderId/pay/alipay，
// 返回 Android SDK 提交给支付宝的签名订单串。
func PayAlipay(c context.Context, ctx *app.RequestContext) {
	orderID, err := pathInt64(ctx, "orderId")
	if err != nil {
		util.Fail(ctx, err)
		return
	}

	resp, rpcErr := rpc.PaymentCli.BuildAlipayOrderString(rpc.WithCaller(c, ctx), &payment.PayAlipayReq{OrderId: orderID})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetPayInfo())
}

// Notify 处理 POST /app/payments/alipay/notify。支付宝要求响应体是纯文本
// "success"（或 "fail"），不能是 JSON 信封，收不到就会一直重试。
func Notify(c context.Context, ctx *app.RequestContext) {
	params := map[string]string{}
	ctx.PostArgs().VisitAll(func(k, v []byte) {
		params[string(k)] = string(v)
	})
	// 有些沙箱环境会把回调参数放在 query string 里。
	ctx.QueryArgs().VisitAll(func(k, v []byte) {
		if _, exists := params[string(k)]; !exists {
			params[string(k)] = string(v)
		}
	})

	resp, err := rpc.PaymentCli.AlipayNotify(rpc.WithCaller(c, ctx), &payment.AlipayNotifyReq{
		Params:  params,
		RawBody: string(ctx.Request.Body()),
	})
	if err != nil {
		logs.CtxError(c, "[alipay notify] rpc failed: %v", err)
		ctx.String(consts.StatusOK, "fail")
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		logs.CtxWarn(c, "[alipay notify] rejected: %v", e)
		ctx.String(consts.StatusOK, "fail")
		return
	}
	if !resp.GetSuccess() {
		ctx.String(consts.StatusOK, "fail")
		return
	}
	ctx.String(consts.StatusOK, "success")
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
