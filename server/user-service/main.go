package main

import (
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/user-service/core/client"
	"campusmart/user-service/core/rpc"
	userservice "campusmart/user-service/kitex_gen/user/userservice"
)

const serviceName = "user-service"

func init() {
	client.MustInitRedis()
	client.MustInitMinio()
	rpc.MustInitUserStorage()
}

func main() {
	port := config.EnvInt("PORT", 9001)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] build server options failed: %v", serviceName, err)
		panic(err)
	}

	svr := userservice.NewServer(new(UserServiceImpl), options...)
	logs.Info("[%s] serving on :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] server stopped: %v", serviceName, err)
	}
}
