package main

import (
	"context"

	"campusmart/payment-service/core/client"
	"campusmart/payment-service/core/events"
	"campusmart/payment-service/core/rpc"
	paymentservice "campusmart/payment-service/kitex_gen/payment/paymentservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
)

const serviceName = "payment-service"

func init() {
	client.InitAlipay()
	client.InitRabbitMQ()
	rpc.MustInitPaymentStorage()
}

func main() {
	defer client.CloseRabbitMQ()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	events.StartOutboxDispatcher(ctx)

	port := config.EnvInt("PORT", 9006)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] build server options failed: %v", serviceName, err)
		panic(err)
	}

	svr := paymentservice.NewServer(new(PaymentServiceImpl), options...)
	logs.Info("[%s] serving on :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] server stopped: %v", serviceName, err)
	}
}
