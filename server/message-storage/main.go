package main

import (
	"campusmart/message-storage/core/client"
	messagestorageservice "campusmart/message-storage/kitex_gen/message_storage/messagestorageservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
)

const serviceName = "message-storage"

func init() {
	client.MustInitMysql()
}

func main() {
	port := config.EnvInt("PORT", 9104)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] build server options failed: %v", serviceName, err)
		panic(err)
	}

	svr := messagestorageservice.NewServer(new(MessageStorageServiceImpl), options...)
	logs.Info("[%s] serving on :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] server stopped: %v", serviceName, err)
	}
}
