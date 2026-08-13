package client

import (
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/mysql"

	"gorm.io/gorm"
)

var goodsDB *gorm.DB

const defaultDSN = "root:root@tcp(localhost:3306)/campusmart_goods?charset=utf8mb4&parseTime=True&loc=Local"

func MustInitMysql() {
	dsn := config.Env("GOODS_DB_DSN", defaultDSN)
	db, err := mysql.Open(dsn)
	if err != nil {
		panic("init goods mysql failed: " + err.Error())
	}
	goodsDB = db
	logs.Info("[goods-storage] mysql connected")
}

func DB() *gorm.DB {
	return goodsDB
}
