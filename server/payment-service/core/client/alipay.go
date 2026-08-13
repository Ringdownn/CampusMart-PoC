package client

import (
	"campusmart/payment-service/core/client/alipay"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
)

var (
	alipayClient *alipay.Client
	alipayErr    error
	alipayAppID  string
)

// InitAlipay 构建沙箱客户端。不测支付的本地环境可以不配密钥，
// 此时 alipayErr 会在后续调用时以 werror.AlipayConfigError 暴露出来，
// 和 gin 版实现的处理方式一致。
func InitAlipay() {
	alipayAppID = config.Env("ALIPAY_APP_ID", "")
	alipayClient, alipayErr = alipay.NewClient(alipay.Config{
		AppID:         alipayAppID,
		AppPrivateKey: config.Env("ALIPAY_APP_PRIVATE_KEY", ""),
		AlipayKey:     config.Env("ALIPAY_PUBLIC_KEY", ""),
		NotifyURL:     config.Env("ALIPAY_NOTIFY_URL", "http://localhost:8080/app/payments/alipay/notify"),
		IsProduction:  config.EnvBool("ALIPAY_IS_PRODUCTION", false),
	})
	if alipayErr != nil {
		logs.Warn("[payment-service] alipay client unavailable: %v", alipayErr)
		return
	}
	logs.Info("[payment-service] alipay client ready")
}

// Alipay 同时返回客户端和初始化错误，让调用方能区分"没配置"和"运行时失败"。
func Alipay() (*alipay.Client, error) {
	return alipayClient, alipayErr
}

func AlipayAppID() string {
	return alipayAppID
}
