package main

import (
	"campusmart/notification-service/core/rpc"
	notificationservice "campusmart/notification-service/kitex_gen/notification/notificationservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
)

const serviceName = "notification-service"

func init() {
	rpc.MustInitNotificationStorage()
}

func main() {
	port := config.EnvInt("PORT", 9003)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] build server options failed: %v", serviceName, err)
		panic(err)
	}

	svr := notificationservice.NewServer(new(NotificationServiceImpl), options...)
	logs.Info("[%s] serving on :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] server stopped: %v", serviceName, err)
	}
}
