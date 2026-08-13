package config

import (
	"os"
	"strconv"
	"strings"
)

func Env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func EnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func EnvBool(key string, def bool) bool {
	v := strings.ToLower(os.Getenv(key))
	if v == "" {
		return def
	}
	return v == "1" || v == "true" || v == "yes"
}

type NacosConfig struct {
	ServerAddr string
	Namespace  string
	Group      string
	Enabled    bool
}

func LoadNacos() NacosConfig {
	return NacosConfig{
		ServerAddr: Env("NACOS_SERVER_ADDR", "localhost:8848"),
		Namespace:  Env("NACOS_NAMESPACE", "campusmart"),
		Group:      Env("NACOS_GROUP", "DEFAULT_GROUP"),
		Enabled:    EnvBool("NACOS_REGISTER_ENABLED", true),
	}
}

type MySQLConfig struct {
	DSN string
}

func LoadMySQL(envKey, def string) MySQLConfig {
	return MySQLConfig{DSN: Env(envKey, def)}
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

func LoadRedis() RedisConfig {
	return RedisConfig{
		Addr:     Env("REDIS_ADDR", "localhost:6379"),
		Password: Env("REDIS_PASSWORD", ""),
		DB:       EnvInt("REDIS_DB", 0),
	}
}

type RabbitMQConfig struct {
	URL string
}

func LoadRabbitMQ() RabbitMQConfig {
	return RabbitMQConfig{
		URL: Env("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
	}
}

type MinioConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
}

func LoadMinio() MinioConfig {
	return MinioConfig{
		Endpoint:  Env("MINIO_ENDPOINT", "localhost:9000"),
		AccessKey: Env("MINIO_ACCESS_KEY", "minioadmin"),
		SecretKey: Env("MINIO_SECRET_KEY", "minioadmin"),
		Bucket:    Env("MINIO_BUCKET", "campusmart"),
		UseSSL:    EnvBool("MINIO_USE_SSL", false),
	}
}
