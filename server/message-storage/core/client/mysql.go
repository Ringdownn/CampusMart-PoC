package client

import (
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/mysql"

	"gorm.io/gorm"
)

var messageDB *gorm.DB

const defaultDSN = "root:root@tcp(localhost:3306)/campusmart_message?charset=utf8mb4&parseTime=True&loc=Local"

func MustInitMysql() {
	dsn := config.Env("MESSAGE_DB_DSN", defaultDSN)
	db, err := mysql.Open(dsn)
	if err != nil {
		panic("init message mysql failed: " + err.Error())
	}
	messageDB = db
	logs.Info("[message-storage] mysql connected")
}

func DB() *gorm.DB {
	return messageDB
}
