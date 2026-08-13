package constdef

const (
	PaymentStatusWaitPay = "WAIT_PAY"
	PaymentStatusSuccess = "SUCCESS"
	PaymentStatusClosed  = "CLOSED"

	PaymentChannelAlipaySandbox = "ALIPAY_SANDBOX"

	OutboxStatusNew  = "NEW"
	OutboxStatusSent = "SENT"

	EventPaymentPaid = "payment.paid"
)
