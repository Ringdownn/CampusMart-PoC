package model

// PaymentPaidEvent 是 trade 和 wallet 消费的 payment.paid 消息体。
type PaymentPaidEvent struct {
	EventID       string `json:"eventId"`
	OrderID       int64  `json:"orderId"`
	OrderNo       string `json:"orderNo"`
	PayNo         string `json:"payNo"`
	BuyerID       int64  `json:"buyerId"`
	Amount        string `json:"amount"`
	AlipayTradeNo string `json:"alipayTradeNo"`
}
