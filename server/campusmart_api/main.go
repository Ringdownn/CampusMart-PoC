// campusmart_api 是 Hertz BFF：对客户端终结 HTTP，校验调用方带着边缘网关
// 已经鉴过权的身份，然后分发到各个 Kitex 业务服务。
//
// 鉴权分工：OpenResty 网关负责验 JWT 签名与过期并注入 X-User-Id；
// 本进程从不解析 JWT，只做授权判断，并把身份通过 Kitex metainfo 往下传。
package main

import (
	"fmt"

	"campusmart/campusmart_api/biz/middleware"
	"campusmart/campusmart_api/biz/rpc"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"

	"github.com/cloudwego/hertz/pkg/app/server"
)

const serviceName = "campusmart_api"

// maxRequestBodySize 与 spring.servlet.multipart.max-request-size（20MB）
// 以及 nginx 的 client_max_body_size 保持一致。
const maxRequestBodySize = 20 << 20

func main() {
	logs.SetLevel(config.Env("LOG_LEVEL", "info"))
	rpc.MustInit()

	port := config.EnvInt("PORT", 8888)
	h := server.New(
		server.WithHostPorts(fmt.Sprintf(":%d", port)),
		server.WithMaxRequestBodySize(maxRequestBodySize),
	)

	h.Use(
		middleware.Recovery(),
		middleware.AccessLog(),
		middleware.CORS(),
		middleware.Auth(),
	)

	register(h.Engine)

	logs.Info("[%s] serving on :%d", serviceName, port)
	h.Spin()
}
