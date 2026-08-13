package constdef

const (
	FlowTypeWithdrawOut = "WITHDRAW_OUT"

	MessageWithdrawOK = "模拟提现成功"

	DefaultFlowLimit = 50

	// RabbitMQ 拓扑，与 gin 版实现保持一致。
	PaymentExchange       = "campusmart.payment.exchange"
	TradeExchange         = "campusmart.trade.exchange"
	PaymentPaidQueue      = "campusmart.wallet.payment.paid.queue"
	OrderSettledQueue     = "campusmart.wallet.order.settled.queue"
	PaymentPaidRoutingKey = "payment.paid"
	TradeSettledKey       = "trade.order.settled"
)
