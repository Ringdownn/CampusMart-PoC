package client

import (
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/mysql"

	"gorm.io/gorm"
)

var walletDB *gorm.DB

const defaultDSN = "root:root@tcp(localhost:3306)/campusmart_wallet?charset=utf8mb4&parseTime=True&loc=Local"

func MustInitMysql() {
	dsn := config.Env("WALLET_DB_DSN", defaultDSN)
	db, err := mysql.Open(dsn)
	if err != nil {
		panic("init wallet mysql failed: " + err.Error())
	}
	walletDB = db
	logs.Info("[wallet-storage] mysql connected")
}

func DB() *gorm.DB {
	return walletDB
}
