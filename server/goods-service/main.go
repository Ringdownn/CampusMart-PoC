package main

import (
	"campusmart/goods-service/core/client"
	"campusmart/goods-service/core/rpc"
	goodsservice "campusmart/goods-service/kitex_gen/goods/goodsservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
)

const serviceName = "goods-service"

func init() {
	client.MustInitMinio()
	client.InitRabbitMQ()
	rpc.MustInitGoodsStorage()
	rpc.MustInitUserService()
	rpc.MustInitSearchService()
}

func main() {
	defer client.CloseRabbitMQ()

	port := config.EnvInt("PORT", 9002)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] build server options failed: %v", serviceName, err)
		panic(err)
	}

	svr := goodsservice.NewServer(new(GoodsServiceImpl), options...)
	logs.Info("[%s] serving on :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] server stopped: %v", serviceName, err)
	}
}
