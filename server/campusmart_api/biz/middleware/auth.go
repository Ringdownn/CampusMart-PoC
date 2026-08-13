// Package middleware 存放 BFF 这一层的请求过滤器。
//
// 这里不校验令牌真伪：边缘网关（OpenResty）已经验过 JWT 的签名和过期，
// 并注入了 X-User-Id / X-User-Name。本层只判断调用方有没有权限做这件事，
// 并把身份通过 Kitex metainfo 继续往下传。
package middleware

import (
	"context"
	"strconv"
	"strings"

	"campusmart/campusmart_api/biz/util"
	"campusmart/pkg/logs"

	"github.com/cloudwego/hertz/pkg/app"
)

const (
	HeaderUserID   = "X-User-Id"
	HeaderUserName = "X-User-Name"

	ctxKeyUserID   = "campusmart_user_id"
	ctxKeyUserName = "campusmart_user_name"
)

// publicPaths 是无需身份即可访问的路径，与网关白名单保持一致。
// 真正的拦截点在网关，这里是纵深防御。
var publicPaths = []string{
	"/app/login",
	"/app/register",
	"/app/goods/page",
	"/app/goods/search",
	"/app/goods/selectById",
	"/app/files",
	"/app/messages/list",
	"/app/messages/recent",
	"/app/payments/alipay/notify",
	"/api/",
	"/health",
	"/ping",
}

func isPublic(path string) bool {
	for _, p := range publicPaths {
		if path == p || strings.HasPrefix(path, p+"/") || (strings.HasSuffix(p, "/") && strings.HasPrefix(path, p)) {
			return true
		}
	}
	return false
}

// Auth 要求所有非公开路由都带 X-User-Id，并把身份存进请求上下文。
func Auth() app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		path := string(ctx.Path())

		userID, ok := parseUserID(ctx)
		if ok {
			ctx.Set(ctxKeyUserID, userID)
			ctx.Set(ctxKeyUserName, string(ctx.GetHeader(HeaderUserName)))
		}

		if isPublic(path) {
			ctx.Next(c)
			return
		}
		if !ok {
			logs.CtxWarn(c, "[Auth] missing %s for %s", HeaderUserID, path)
			util.Unauthorized(ctx)
			ctx.Abort()
			return
		}
		ctx.Next(c)
	}
}

// RequireRole 是 RBAC 的预留钩子。CampusMart 目前没有角色表，
// 所有登录用户都隐式是 "user"；等 user 服务能返回角色后在这里接上即可。
func RequireRole(roles ...string) app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		if _, ok := UserID(ctx); !ok {
			util.Unauthorized(ctx)
			ctx.Abort()
			return
		}
		if len(roles) == 0 {
			ctx.Next(c)
			return
		}
		for _, role := range roles {
			if role == RoleUser {
				ctx.Next(c)
				return
			}
		}
		logs.CtxWarn(c, "[RequireRole] role check failed for %s, required=%v", string(ctx.Path()), roles)
		util.Unauthorized(ctx)
		ctx.Abort()
	}
}

// RoleUser 是目前唯一存在的角色。
const RoleUser = "user"

func parseUserID(ctx *app.RequestContext) (int64, bool) {
	raw := strings.TrimSpace(string(ctx.GetHeader(HeaderUserID)))
	if raw == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// UserID 返回已鉴权的调用方 ID，没有则返回 false。
func UserID(ctx *app.RequestContext) (int64, bool) {
	v, ok := ctx.Get(ctxKeyUserID)
	if !ok {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}

// UserName 返回已鉴权调用方的用户名，可能为空。
func UserName(ctx *app.RequestContext) string {
	v, ok := ctx.Get(ctxKeyUserName)
	if !ok {
		return ""
	}
	name, _ := v.(string)
	return name
}
