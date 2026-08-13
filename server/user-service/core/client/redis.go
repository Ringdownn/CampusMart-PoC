package client

import (
	goredis "github.com/redis/go-redis/v9"

	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	pkgredis "campusmart/pkg/redis"
)

var redisClient *goredis.Client

func MustInitRedis() {
	redisClient = pkgredis.NewClient(config.LoadRedis())
	logs.Info("[user-service] redis client ready")
}

func Redis() *goredis.Client {
	return redisClient
}
