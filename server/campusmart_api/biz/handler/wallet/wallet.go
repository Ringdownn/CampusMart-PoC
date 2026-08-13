// Package wallet 提供 /app/wallet/** 路由。
package wallet

import (
	"context"

	"campusmart/campusmart_api/biz/rpc"
	"campusmart/campusmart_api/biz/util"
	"campusmart/campusmart_api/kitex_gen/wallet"
	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
)

// Get 处理 GET /app/wallet。
func Get(c context.Context, ctx *app.RequestContext) {
	resp, err := rpc.WalletCli.GetWallet(rpc.WithCaller(c, ctx))
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetWallet())
}

// Flows 处理 GET /app/wallet/flows?limit=
func Flows(c context.Context, ctx *app.RequestContext) {
	limit := util.QueryInt64Default(ctx, "limit", 50)
	resp, err := rpc.WalletCli.ListFlows(rpc.WithCaller(c, ctx), &wallet.ListFlowsReq{Limit: int32(limit)})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	flows := resp.GetFlows()
	if flows == nil {
		flows = []*wallet.WalletFlow{}
	}
	util.OK(ctx, flows)
}

// WithdrawBody 是 POST /app/wallet/withdraw 的请求体。
type WithdrawBody struct {
	Amount string `json:"amount"`
}

// Withdraw 处理 POST /app/wallet/withdraw。
func Withdraw(c context.Context, ctx *app.RequestContext) {
	var body WithdrawBody
	if err := ctx.BindJSON(&body); err != nil {
		util.Fail(ctx, werror.ParamsError)
		return
	}

	resp, err := rpc.WalletCli.Withdraw(rpc.WithCaller(c, ctx), &wallet.WithdrawReq{Amount: body.Amount})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetWithdrawInfo())
}
