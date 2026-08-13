// Package login 提供 /app/login、/app/register 和 /app/info 路由。
package login

import (
	"context"

	"campusmart/campusmart_api/biz/rpc"
	"campusmart/campusmart_api/biz/util"
	"campusmart/campusmart_api/kitex_gen/user"
	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
)

// GetCode 处理 GET /app/login/getCode?phone=...
func GetCode(c context.Context, ctx *app.RequestContext) {
	phone := ctx.Query("phone")
	if phone == "" {
		util.Fail(ctx, werror.AppLoginPhoneEmpty)
		return
	}

	resp, err := rpc.UserCli.GetCode(rpc.WithCaller(c, ctx), &user.GetCodeReq{Phone: phone})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, nil)
}

// LoginBody 是 POST /app/login 的请求体。
type LoginBody struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login 处理 POST /app/login，把 JWT 放在 data 字段返回。
func Login(c context.Context, ctx *app.RequestContext) {
	var body LoginBody
	if err := ctx.BindJSON(&body); err != nil {
		util.Fail(ctx, werror.ParamsError)
		return
	}

	resp, err := rpc.UserCli.Login(rpc.WithCaller(c, ctx), &user.LoginReq{
		Username: body.Username,
		Password: body.Password,
	})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetToken())
}

// RegisterBody 是 POST /app/register 的请求体。
type RegisterBody struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	Phone      int64  `json:"phone"`
	SchoolName string `json:"schoolName"`
	StudentID  int64  `json:"studentID"`
	Code       string `json:"code"`
}

// Register 处理 POST /app/register。
func Register(c context.Context, ctx *app.RequestContext) {
	var body RegisterBody
	if err := ctx.BindJSON(&body); err != nil {
		util.Fail(ctx, werror.ParamsError)
		return
	}

	resp, err := rpc.UserCli.Register(rpc.WithCaller(c, ctx), &user.RegisterReq{
		Username:   body.Username,
		Password:   body.Password,
		Phone:      body.Phone,
		SchoolName: body.SchoolName,
		StudentID:  body.StudentID,
		Code:       body.Code,
	})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, nil)
}

// Info 处理 GET /app/info，返回当前登录用户的信息。
func Info(c context.Context, ctx *app.RequestContext) {
	resp, err := rpc.UserCli.GetInfo(rpc.WithCaller(c, ctx))
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetUser())
}
