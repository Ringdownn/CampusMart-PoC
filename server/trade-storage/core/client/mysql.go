package client

import (
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/mysql"

	"gorm.io/gorm"
)

var tradeDB *gorm.DB

const defaultDSN = "root:root@tcp(localhost:3306)/campusmart_trade?charset=utf8mb4&parseTime=True&loc=Local"

func MustInitMysql() {
	dsn := config.Env("TRADE_DB_DSN", defaultDSN)
	db, err := mysql.Open(dsn)
	if err != nil {
		panic("init trade mysql failed: " + err.Error())
	}
	tradeDB = db
	logs.Info("[trade-storage] mysql connected")
}

func DB() *gorm.DB {
	return tradeDB
}
