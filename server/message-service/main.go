package main

import (
	"context"
	"fmt"

	"campusmart/message-service/core/rpc"
	"campusmart/message-service/core/websocket"
	messageservice "campusmart/message-service/kitex_gen/message/messageservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	pkgredis "campusmart/pkg/redis"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	goredis "github.com/redis/go-redis/v9"
)

const serviceName = "message-service"

func init() {
	rpc.MustInitMessageStorage()
	rpc.MustInitUserService()
	rpc.MustInitGoodsService()
}

// main 在一个进程里跑两个 server：Hertz 承载有状态的 /ws 长连接（RPC 扛不了长连接），
// Kitex 承载消息类 RPC。网关把 /ws 反代到 Hertz 端口，其余走 BFF 调 Kitex 端口。
func main() {
	hub := websocket.NewHub()
	go hub.Run()

	// 配了 Redis 就走跨实例广播，多副本下消息才能送到连在别的实例上的用户；
	// 没配就是单实例模式，本地开发不需要额外依赖。
	fanout := websocket.NewFanout(newRedisClient(), hub)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go fanout.Run(ctx)

	go serveWebSocket(hub, fanout)

	port := config.EnvInt("PORT", 9004)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] 构建 server 选项失败: %v", serviceName, err)
		panic(err)
	}

	svr := messageservice.NewServer(new(MessageServiceImpl), options...)
	logs.Info("[%s] kitex 监听 :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] 服务退出: %v", serviceName, err)
	}
}

// newRedisClient 在未配置 REDIS_ADDR 时返回 nil，交由 NewFanout 退化成单实例模式。
func newRedisClient() *goredis.Client {
	if config.Env("REDIS_ADDR", "") == "" {
		return nil
	}
	return pkgredis.NewClient(config.LoadRedis())
}

func serveWebSocket(hub *websocket.Hub, fanout websocket.Fanout) {
	wsPort := config.EnvInt("WS_PORT", 8083)
	h := server.New(
		server.WithHostPorts(fmt.Sprintf(":%d", wsPort)),
		server.WithExitWaitTime(0),
	)

	h.GET("/ws", websocket.Handler(hub, fanout))
	h.GET("/health", func(_ context.Context, ctx *app.RequestContext) {
		ctx.JSON(consts.StatusOK, map[string]string{"status": "UP"})
	})

	logs.Info("[%s] websocket 监听 :%d", serviceName, wsPort)
	h.Spin()
}
