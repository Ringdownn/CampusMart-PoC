package main

import (
	"context"

	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/wallet-service/core/client"
	"campusmart/wallet-service/core/events"
	"campusmart/wallet-service/core/rpc"
	walletservice "campusmart/wallet-service/kitex_gen/wallet/walletservice"
)

const serviceName = "wallet-service"

func init() {
	client.InitRabbitMQ()
	rpc.MustInitWalletStorage()
}

func main() {
	defer client.CloseRabbitMQ()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	events.StartConsumers(ctx)

	port := config.EnvInt("PORT", 9007)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] build server options failed: %v", serviceName, err)
		panic(err)
	}

	svr := walletservice.NewServer(new(WalletServiceImpl), options...)
	logs.Info("[%s] serving on :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] server stopped: %v", serviceName, err)
	}
}
