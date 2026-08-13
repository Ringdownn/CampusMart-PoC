package util

import (
	"context"
	"math"

	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// Result 是 CampusMart 所有接口统一的响应信封，Android 客户端只认这三个字段。
type Result struct {
	Code    int32       `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// Page 复刻 MyBatis-Plus 的 IPage 结构，客户端仍按这个格式解析。
type Page struct {
	Records interface{} `json:"records"`
	Total   int64       `json:"total"`
	Size    int64       `json:"size"`
	Current int64       `json:"current"`
	Pages   int64       `json:"pages"`
}

func NewPage(records interface{}, total, size, current int64) Page {
	pages := int64(0)
	if size > 0 {
		pages = int64(math.Ceil(float64(total) / float64(size)))
	}
	return Page{Records: records, Total: total, Size: size, Current: current, Pages: pages}
}

// OK 返回 200，携带成功信封。
func OK(ctx *app.RequestContext, data interface{}) {
	ctx.JSON(consts.StatusOK, Result{
		Code:    werror.Success.StatusCode(),
		Message: werror.Success.Message(),
		Data:    data,
	})
}

// Fail 返回业务错误。HTTP 状态码仍是 200，因为原 Java 接口是靠响应体里的
// code 字段表达失败的，客户端也是这么判断的。
func Fail(ctx *app.RequestContext, err error) {
	e := werror.FromError(err)
	ctx.JSON(consts.StatusOK, Result{
		Code:    e.StatusCode(),
		Message: e.Message(),
		Data:    nil,
	})
}

// Unauthorized 是唯一使用真实 HTTP 状态码的场景，
// 与网关在令牌缺失或非法时的返回保持一致。
func Unauthorized(ctx *app.RequestContext) {
	ctx.JSON(consts.StatusUnauthorized, Result{
		Code:    werror.AppLoginAuth.StatusCode(),
		Message: werror.AppLoginAuth.Message(),
		Data:    nil,
	})
}

// Respond 是 handler 的统一收尾：成功写数据，失败写错误。
func Respond(_ context.Context, ctx *app.RequestContext, data interface{}, err error) {
	if err != nil {
		Fail(ctx, err)
		return
	}
	OK(ctx, data)
}
