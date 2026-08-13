package main

import (
	"campusmart/goods-storage/core/client"
	goodsstorageservice "campusmart/goods-storage/kitex_gen/goods_storage/goodsstorageservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
)

const serviceName = "goods-storage"

func init() {
	client.MustInitMysql()
}

func main() {
	port := config.EnvInt("PORT", 9102)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] build server options failed: %v", serviceName, err)
		panic(err)
	}

	svr := goodsstorageservice.NewServer(new(GoodsStorageServiceImpl), options...)
	logs.Info("[%s] serving on :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] server stopped: %v", serviceName, err)
	}
}
