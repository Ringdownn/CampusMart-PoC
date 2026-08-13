package redis

import (
	"context"
	"time"

	"campusmart/pkg/config"

	goredis "github.com/redis/go-redis/v9"
)

const (
	AppLoginPrefix        = "app:login:"
	AppLoginCodeTTLSec    = 600
	AppLoginCodeResendSec = 60
)

func NewClient(cfg config.RedisConfig) *goredis.Client {
	return goredis.NewClient(&goredis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
}

func SetCode(ctx context.Context, c *goredis.Client, phone, code string) error {
	return c.Set(ctx, AppLoginPrefix+phone, code, time.Duration(AppLoginCodeTTLSec)*time.Second).Err()
}

func GetCode(ctx context.Context, c *goredis.Client, phone string) (string, error) {
	return c.Get(ctx, AppLoginPrefix+phone).Result()
}

func CanResend(ctx context.Context, c *goredis.Client, phone string) (bool, error) {
	key := AppLoginPrefix + phone
	ttl, err := c.TTL(ctx, key).Result()
	if err != nil {
		return false, err
	}
	if ttl < 0 {
		return true, nil
	}
	elapsed := time.Duration(AppLoginCodeTTLSec)*time.Second - ttl
	return elapsed >= time.Duration(AppLoginCodeResendSec)*time.Second, nil
}
