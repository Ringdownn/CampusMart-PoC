package main

import (
	"context"

	"campusmart/campusmart_api/biz/handler/file"
	"campusmart/campusmart_api/biz/handler/goods"
	"campusmart/campusmart_api/biz/handler/login"
	"campusmart/campusmart_api/biz/handler/message"
	"campusmart/campusmart_api/biz/handler/notification"
	"campusmart/campusmart_api/biz/handler/payment"
	"campusmart/campusmart_api/biz/handler/search"
	"campusmart/campusmart_api/biz/handler/trade"
	"campusmart/campusmart_api/biz/handler/user"
	"campusmart/campusmart_api/biz/handler/wallet"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/cloudwego/hertz/pkg/route"
)

// customizeRegister 是手写路由表。路径、方法乃至那些历史怪癖
// （用 PUT 做删除、表单字段 GoodID 大写 G）都原样保留，
// 这样现有 Android 客户端不用做任何改动。
func customizeRegister(r *route.Engine) {
	registerLoginURL(r)
	registerUserURL(r)
	registerGoodsURL(r)
	registerInteractionURL(r)
	registerFileURL(r)
	registerMessageURL(r)
	registerNotificationURL(r)
	registerTradeURL(r)
	registerPaymentURL(r)
	registerWalletURL(r)
	registerSearchURL(r)
}

func registerLoginURL(r *route.Engine) {
	r.GET("/app/login/getCode", login.GetCode)
	r.POST("/app/login", login.Login)
	r.POST("/app/register", login.Register)
	r.GET("/app/info", login.Info)
}

func registerUserURL(r *route.Engine) {
	r.PUT("/app/user/updateUserInfoByID", user.UpdateInfo)
	r.GET("/app/user/avatar", user.Avatar)
}

func registerGoodsURL(r *route.Engine) {
	r.GET("/app/goods/page", goods.Page)
	r.GET("/app/goods/search", goods.Search)
	r.GET("/app/goods/poster", goods.Poster)
	r.GET("/app/goods/selectById", goods.SelectByID)
	r.POST("/app/goods/add", goods.Add)
	r.PUT("/app/goods/update", goods.Update)
	// 用 PUT 而不是 DELETE：Android 客户端就是这么发的。
	r.PUT("/app/goods/deleteById", goods.DeleteByID)
}

func registerInteractionURL(r *route.Engine) {
	r.POST("/app/like/toggle", goods.ToggleLike)
	r.GET("/app/like/count", goods.LikeCount)
	r.GET("/app/like/check", goods.LikeCheck)

	r.POST("/app/collection/toggle", goods.ToggleCollection)
	r.GET("/app/collection/count", goods.CollectionCount)
	r.GET("/app/collection/check", goods.CollectionCheck)
	r.GET("/app/collection/list", goods.CollectionList)
}

func registerFileURL(r *route.Engine) {
	r.POST("/app/goods/file/uploadGoodsPicture", file.UploadGoodsPicture)
	r.POST("/app/goods/file/uploadAvatar", file.UploadAvatar)
	r.GET("/app/files/*objectName", file.Serve)
}

func registerMessageURL(r *route.Engine) {
	r.GET("/app/messages/list", message.List)
	r.GET("/app/messages/recent", message.Recent)
	r.POST("/app/messages/send", message.Send)
}

func registerNotificationURL(r *route.Engine) {
	r.GET("/app/notifications/page", notification.Page)
}

func registerTradeURL(r *route.Engine) {
	r.POST("/app/orders", trade.Create)
	r.GET("/app/orders/buyer", trade.BuyerOrders)
	r.GET("/app/orders/seller", trade.SellerOrders)
	r.GET("/app/orders/by-goods", trade.ByGoods)
	r.GET("/app/orders/:orderId", trade.Get)
	r.POST("/app/orders/:orderId/cancel", trade.Cancel)
	r.POST("/app/orders/:orderId/confirm-receipt", trade.ConfirmReceipt)
	// 归属 payment-service，但路径挂在 orders 下面。
	r.POST("/app/orders/:orderId/pay/alipay", payment.PayAlipay)
}

func registerPaymentURL(r *route.Engine) {
	r.POST("/app/alipay/bind/mock", payment.BindMock)
	r.GET("/app/alipay/bind", payment.GetBind)
	r.DELETE("/app/alipay/bind", payment.Unbind)
	r.GET("/internal/alipay/binds/:userId", payment.InternalGetBind)
	r.POST("/app/payments/alipay/notify", payment.Notify)
}

func registerWalletURL(r *route.Engine) {
	r.GET("/app/wallet", wallet.Get)
	r.GET("/app/wallet/flows", wallet.Flows)
	r.POST("/app/wallet/withdraw", wallet.Withdraw)
}

func registerSearchURL(r *route.Engine) {
	r.POST("/api/query", search.Query)
	r.POST("/api/index", search.AddIndex)
	r.POST("/api/index/batch", search.BatchAddIndex)
	r.POST("/api/index/remove", search.RemoveIndex)
}

// health 由 router_gen.go 里的 register() 注册。
func health(_ context.Context, ctx *app.RequestContext) {
	ctx.JSON(consts.StatusOK, map[string]string{"status": "UP"})
}
