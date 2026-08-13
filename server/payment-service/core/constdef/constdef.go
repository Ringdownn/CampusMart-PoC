package constdef

const (
	PaymentStatusWaitPay = "WAIT_PAY"
	PaymentStatusSuccess = "SUCCESS"
	PaymentStatusClosed  = "CLOSED"

	PaymentChannelAlipaySandbox = "ALIPAY_SANDBOX"

	TradeStatusSuccess  = "TRADE_SUCCESS"
	TradeStatusFinished = "TRADE_FINISHED"

	EventPaymentPaid = "payment.paid"

	PaymentExchange = "campusmart.payment.exchange"

	SubjectPrefix = "CampusMart订单-"
	OrderBody     = "CampusMart校园交易订单"

	OutboxInterval = 2
)
