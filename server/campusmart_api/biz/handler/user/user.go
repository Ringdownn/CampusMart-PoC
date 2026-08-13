// Package user 提供 /app/user/** 路由。
package user

import (
	"context"

	"campusmart/campusmart_api/biz/rpc"
	"campusmart/campusmart_api/biz/util"
	"campusmart/campusmart_api/kitex_gen/common"
	"campusmart/campusmart_api/kitex_gen/user"
	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
)

// UpdateInfo 处理 PUT /app/user/updateUserInfoByID。
// 用户 ID 一律取自鉴权身份，绝不采信请求体里的值。
func UpdateInfo(c context.Context, ctx *app.RequestContext) {
	var body common.User
	if err := ctx.BindJSON(&body); err != nil {
		util.Fail(ctx, werror.ParamsError)
		return
	}

	resp, err := rpc.UserCli.UpdateUserInfo(rpc.WithCaller(c, ctx), &user.UpdateUserReq{User: &body})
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

// Avatar 处理 GET /app/user/avatar?id=...，返回存储的原始对象名而非公网 URL，
// 保持与历史行为一致。
func Avatar(c context.Context, ctx *app.RequestContext) {
	id, err := util.QueryInt64(ctx, "id")
	if err != nil {
		util.Fail(ctx, err)
		return
	}

	resp, rpcErr := rpc.UserCli.GetAvatar(rpc.WithCaller(c, ctx), &user.GetAvatarReq{Id: id})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetAvatarURL())
}
