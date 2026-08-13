package client

import (
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/mysql"

	"gorm.io/gorm"
)

var userDB *gorm.DB

const defaultDSN = "root:root@tcp(localhost:3306)/campusmart_user?charset=utf8mb4&parseTime=True&loc=Local"

func MustInitMysql() {
	dsn := config.Env("USER_DB_DSN", defaultDSN)
	db, err := mysql.Open(dsn)
	if err != nil {
		panic("init user mysql failed: " + err.Error())
	}
	userDB = db
	logs.Info("[user-storage] mysql connected")
}

func DB() *gorm.DB {
	return userDB
}
