// Package rpc 存放 BFF 调用各业务服务的 Kitex 客户端。
// 所有客户端在启动时构建一次，默认走 Nacos 服务发现；
// 本地运行时可以用 <SERVICE>_ADDR 环境变量指定固定的 host:port。
package rpc

import (
	"campusmart/campusmart_api/kitex_gen/goods/goodsservice"
	"campusmart/campusmart_api/kitex_gen/message/messageservice"
	"campusmart/campusmart_api/kitex_gen/notification/notificationservice"
	"campusmart/campusmart_api/kitex_gen/payment/paymentservice"
	"campusmart/campusmart_api/kitex_gen/search/searchservice"
	"campusmart/campusmart_api/kitex_gen/trade/tradeservice"
	"campusmart/campusmart_api/kitex_gen/user/userservice"
	"campusmart/campusmart_api/kitex_gen/wallet/walletservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
)

var (
	UserCli         userservice.Client
	GoodsCli        goodsservice.Client
	NotificationCli notificationservice.Client
	MessageCli      messageservice.Client
	TradeCli        tradeservice.Client
	PaymentCli      paymentservice.Client
	WalletCli       walletservice.Client
	SearchCli       searchservice.Client
)

// MustInit 构建所有下游客户端，配置有问题就直接启动失败，
// 避免起来之后一直返回 500。
func MustInit() {
	UserCli = mustUser()
	GoodsCli = mustGoods()
	NotificationCli = mustNotification()
	MessageCli = mustMessage()
	TradeCli = mustTrade()
	PaymentCli = mustPayment()
	WalletCli = mustWallet()
	SearchCli = mustSearch()
	logs.Info("[campusmart_api] all rpc clients ready")
}

func mustUser() userservice.Client {
	o, err := bootstrap.NewClientOptions("user-service", config.Env("USER_SERVICE_ADDR", ""))
	if err != nil {
		panic("init user-service client failed: " + err.Error())
	}
	cli, err := userservice.NewClient("user-service", o...)
	if err != nil {
		panic("init user-service client failed: " + err.Error())
	}
	return cli
}

func mustGoods() goodsservice.Client {
	o, err := bootstrap.NewClientOptions("goods-service", config.Env("GOODS_SERVICE_ADDR", ""))
	if err != nil {
		panic("init goods-service client failed: " + err.Error())
	}
	cli, err := goodsservice.NewClient("goods-service", o...)
	if err != nil {
		panic("init goods-service client failed: " + err.Error())
	}
	return cli
}

func mustNotification() notificationservice.Client {
	o, err := bootstrap.NewClientOptions("notification-service", config.Env("NOTIFICATION_SERVICE_ADDR", ""))
	if err != nil {
		panic("init notification-service client failed: " + err.Error())
	}
	cli, err := notificationservice.NewClient("notification-service", o...)
	if err != nil {
		panic("init notification-service client failed: " + err.Error())
	}
	return cli
}

func mustMessage() messageservice.Client {
	o, err := bootstrap.NewClientOptions("message-service", config.Env("MESSAGE_SERVICE_ADDR", ""))
	if err != nil {
		panic("init message-service client failed: " + err.Error())
	}
	cli, err := messageservice.NewClient("message-service", o...)
	if err != nil {
		panic("init message-service client failed: " + err.Error())
	}
	return cli
}

func mustTrade() tradeservice.Client {
	o, err := bootstrap.NewClientOptions("trade-service", config.Env("TRADE_SERVICE_ADDR", ""))
	if err != nil {
		panic("init trade-service client failed: " + err.Error())
	}
	cli, err := tradeservice.NewClient("trade-service", o...)
	if err != nil {
		panic("init trade-service client failed: " + err.Error())
	}
	return cli
}

func mustPayment() paymentservice.Client {
	o, err := bootstrap.NewClientOptions("payment-service", config.Env("PAYMENT_SERVICE_ADDR", ""))
	if err != nil {
		panic("init payment-service client failed: " + err.Error())
	}
	cli, err := paymentservice.NewClient("payment-service", o...)
	if err != nil {
		panic("init payment-service client failed: " + err.Error())
	}
	return cli
}

func mustWallet() walletservice.Client {
	o, err := bootstrap.NewClientOptions("wallet-service", config.Env("WALLET_SERVICE_ADDR", ""))
	if err != nil {
		panic("init wallet-service client failed: " + err.Error())
	}
	cli, err := walletservice.NewClient("wallet-service", o...)
	if err != nil {
		panic("init wallet-service client failed: " + err.Error())
	}
	return cli
}

func mustSearch() searchservice.Client {
	o, err := bootstrap.NewClientOptions("search-service", config.Env("SEARCH_SERVICE_ADDR", ""))
	if err != nil {
		panic("init search-service client failed: " + err.Error())
	}
	cli, err := searchservice.NewClient("search-service", o...)
	if err != nil {
		panic("init search-service client failed: " + err.Error())
	}
	return cli
}
