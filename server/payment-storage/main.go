package main

import (
	"campusmart/payment-storage/core/client"
	paymentstorageservice "campusmart/payment-storage/kitex_gen/payment_storage/paymentstorageservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
)

const serviceName = "payment-storage"

func init() {
	client.MustInitMysql()
}

func main() {
	port := config.EnvInt("PORT", 9106)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] build server options failed: %v", serviceName, err)
		panic(err)
	}

	svr := paymentstorageservice.NewServer(new(PaymentStorageServiceImpl), options...)
	logs.Info("[%s] serving on :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] server stopped: %v", serviceName, err)
	}
}
