package main

import (
	"github.com/cloudwego/hertz/pkg/route"
)

// register 是路由注册的唯一入口：基础路由放这里，业务路由都在 router.go。
func register(r *route.Engine) {
	customizeRegister(r)

	r.GET("/health", health)
	r.GET("/ping", health)
}
