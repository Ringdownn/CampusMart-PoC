package main

import (
	"context"

	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/trade-service/core/client"
	"campusmart/trade-service/core/events"
	"campusmart/trade-service/core/rpc"
	tradeservice "campusmart/trade-service/kitex_gen/trade/tradeservice"
)

const serviceName = "trade-service"

func init() {
	client.InitRabbitMQ()
	rpc.MustInitTradeStorage()
	rpc.MustInitGoodsService()
	rpc.MustInitPaymentService()
}

func main() {
	defer client.CloseRabbitMQ()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	events.StartConsumers(ctx)
	events.StartOutboxDispatcher(ctx)

	port := config.EnvInt("PORT", 9005)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] build server options failed: %v", serviceName, err)
		panic(err)
	}

	svr := tradeservice.NewServer(new(TradeServiceImpl), options...)
	logs.Info("[%s] serving on :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] server stopped: %v", serviceName, err)
	}
}
