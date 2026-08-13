package rpc

import (
	"context"

	"campusmart/pkg/metainfo"

	"github.com/cloudwego/hertz/pkg/app"
)

// WithCaller 把网关鉴权后的身份塞进 Kitex metainfo，下游服务据此识别调用方。
// 下游永远看不到 JWT 本身。
func WithCaller(c context.Context, ctx *app.RequestContext) context.Context {
	userID, ok := userIDFromCtx(ctx)
	if !ok {
		return c
	}
	return metainfo.WithUser(c, userID, userNameFromCtx(ctx))
}

// 这两个 key 和 biz/middleware 里的一致，在这里重复定义是为了避免
// rpc 和 middleware 之间形成循环引用。
const (
	ctxKeyUserID   = "campusmart_user_id"
	ctxKeyUserName = "campusmart_user_name"
)

func userIDFromCtx(ctx *app.RequestContext) (int64, bool) {
	v, ok := ctx.Get(ctxKeyUserID)
	if !ok {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}

func userNameFromCtx(ctx *app.RequestContext) string {
	v, ok := ctx.Get(ctxKeyUserName)
	if !ok {
		return ""
	}
	name, _ := v.(string)
	return name
}
