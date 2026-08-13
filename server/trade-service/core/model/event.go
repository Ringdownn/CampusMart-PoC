package model

// PaymentPaidEvent 是 payment-service 发出的 payment.paid 消息体。
type PaymentPaidEvent struct {
	EventID       string `json:"eventId"`
	OrderID       int64  `json:"orderId"`
	OrderNo       string `json:"orderNo"`
	PayNo         string `json:"payNo"`
	BuyerID       int64  `json:"buyerId"`
	Amount        string `json:"amount"`
	AlipayTradeNo string `json:"alipayTradeNo"`
}

// OrderSettledEvent 是 wallet-service 消费的 trade.order.settled 消息体。
type OrderSettledEvent struct {
	EventID   string `json:"eventId"`
	OrderID   int64  `json:"orderId"`
	OrderNo   string `json:"orderNo"`
	BuyerID   int64  `json:"buyerId"`
	SellerID  int64  `json:"sellerId"`
	Amount    string `json:"amount"`
	SettledAt string `json:"settledAt"`
}

// PaymentTimeoutEvent 先进延迟队列，支付窗口到期后经死信 exchange 回到超时队列。
type PaymentTimeoutEvent struct {
	OrderID int64  `json:"orderId"`
	OrderNo string `json:"orderNo"`
}
