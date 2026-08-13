package main

import (
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/wallet-storage/core/client"
	walletstorageservice "campusmart/wallet-storage/kitex_gen/wallet_storage/walletstorageservice"
)

const serviceName = "wallet-storage"

func init() {
	client.MustInitMysql()
}

func main() {
	port := config.EnvInt("PORT", 9107)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] build server options failed: %v", serviceName, err)
		panic(err)
	}

	svr := walletstorageservice.NewServer(new(WalletStorageServiceImpl), options...)
	logs.Info("[%s] serving on :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] server stopped: %v", serviceName, err)
	}
}
