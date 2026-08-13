package client

import (
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	pkgminio "campusmart/pkg/minio"
)

var (
	minioClient   *pkgminio.Client
	publicBaseURL string
)

func MustInitMinio() {
	cli, err := pkgminio.New(config.LoadMinio())
	if err != nil {
		panic("init minio failed: " + err.Error())
	}
	minioClient = cli
	publicBaseURL = config.Env("APP_PUBLIC_BASE_URL", "")
	logs.Info("[goods-service] minio client ready")
}

func Minio() *pkgminio.Client {
	return minioClient
}

// PublicBaseURL 是拼接 /app/files/** 地址时用的对外域名。
func PublicBaseURL() string {
	return publicBaseURL
}
