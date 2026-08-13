package middleware

import (
	"context"
	"time"

	"campusmart/pkg/logs"

	"github.com/cloudwego/hertz/pkg/app"
)

// AccessLog 每个请求打一行日志，记录状态码和耗时。
func AccessLog() app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		start := time.Now()
		ctx.Next(c)
		logs.CtxInfo(c, "[access] %s %s status=%d cost=%s",
			string(ctx.Method()), string(ctx.Path()), ctx.Response.StatusCode(), time.Since(start))
	}
}

// Recovery 把 panic 转成 500，避免单个 handler 出错拖垮整个进程。
func Recovery() app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		defer func() {
			if r := recover(); r != nil {
				logs.CtxError(c, "[panic] %s %s recovered: %v", string(ctx.Method()), string(ctx.Path()), r)
				ctx.AbortWithStatus(500)
			}
		}()
		ctx.Next(c)
	}
}
