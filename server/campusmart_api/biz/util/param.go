package util

import (
	"strconv"

	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
)

const (
	// DefaultCurrent 和 DefaultSize 与原 controller 的默认值一致。
	DefaultCurrent = 1
	DefaultSize    = 10
)

// QueryInt64 读取必填的 int64 查询参数。
func QueryInt64(ctx *app.RequestContext, name string) (int64, error) {
	raw := ctx.Query(name)
	if raw == "" {
		return 0, werror.ParamsError.WithCustomMessage("missing query param: " + name)
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, werror.ParamsError.WithCustomMessage("invalid query param: " + name)
	}
	return v, nil
}

// QueryInt64Default 读取可选的 int64 查询参数。
func QueryInt64Default(ctx *app.RequestContext, name string, def int64) int64 {
	raw := ctx.Query(name)
	if raw == "" {
		return def
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return def
	}
	return v
}

// PageParams 读取 current/size 分页参数，缺省时套用历史默认值。
func PageParams(ctx *app.RequestContext) (current, size int64) {
	current = QueryInt64Default(ctx, "current", DefaultCurrent)
	size = QueryInt64Default(ctx, "size", DefaultSize)
	if current <= 0 {
		current = DefaultCurrent
	}
	if size <= 0 {
		size = DefaultSize
	}
	return current, size
}
