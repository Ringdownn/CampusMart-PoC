package main

import (
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/user-storage/core/client"
	userstorageservice "campusmart/user-storage/kitex_gen/user_storage/userstorageservice"
)

const serviceName = "user-storage"

func init() {
	client.MustInitMysql()
}

func main() {
	port := config.EnvInt("PORT", 9101)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] build server options failed: %v", serviceName, err)
		panic(err)
	}

	svr := userstorageservice.NewServer(new(UserStorageServiceImpl), options...)
	logs.Info("[%s] serving on :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] server stopped: %v", serviceName, err)
	}
}
