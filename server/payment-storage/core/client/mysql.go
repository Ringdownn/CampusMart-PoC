package client

import (
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/mysql"

	"gorm.io/gorm"
)

var paymentDB *gorm.DB

const defaultDSN = "root:root@tcp(localhost:3306)/campusmart_payment?charset=utf8mb4&parseTime=True&loc=Local"

func MustInitMysql() {
	dsn := config.Env("PAYMENT_DB_DSN", defaultDSN)
	db, err := mysql.Open(dsn)
	if err != nil {
		panic("init payment mysql failed: " + err.Error())
	}
	paymentDB = db
	logs.Info("[payment-storage] mysql connected")
}

func DB() *gorm.DB {
	return paymentDB
}
