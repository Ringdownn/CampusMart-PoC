package client

import (
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/mysql"

	"gorm.io/gorm"
)

var notificationDB *gorm.DB

const defaultDSN = "root:root@tcp(localhost:3306)/campusmart_notification?charset=utf8mb4&parseTime=True&loc=Local"

func MustInitMysql() {
	dsn := config.Env("NOTIFICATION_DB_DSN", defaultDSN)
	db, err := mysql.Open(dsn)
	if err != nil {
		panic("init notification mysql failed: " + err.Error())
	}
	notificationDB = db
	logs.Info("[notification-storage] mysql connected")
}

func DB() *gorm.DB {
	return notificationDB
}
