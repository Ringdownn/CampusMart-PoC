package constdef

import "time"

const (
	OrderStatusCreated   = "CREATED"
	OrderStatusPaid      = "PAID"
	OrderStatusSettled   = "SETTLED"
	OrderStatusCancelled = "CANCELLED"

	CancelReasonPayTimeout          = "PAY_TIMEOUT"
	CancelReasonCreatePaymentFailed = "CREATE_PAYMENT_FAILED"

	TimeLayout = "2006-01-02 15:04:05"
)

// RabbitMQ 拓扑，与 gin 版实现保持一致，保证已有绑定和在途消息继续可用。
const (
	TradeExchange          = "campusmart.trade.exchange"
	PaymentExchange        = "campusmart.payment.exchange"
	OrderDelayExchange     = "campusmart.trade.delay.exchange"
	OrderTimeoutExchange   = "campusmart.trade.timeout.exchange"
	OrderDelayQueue        = "campusmart.trade.order.payment.delay.queue"
	OrderTimeoutQueue      = "campusmart.trade.order.payment.timeout.queue"
	PaymentPaidQueue       = "campusmart.trade.payment.paid.queue"
	OrderTimeoutRoutingKey = "trade.order.payment.timeout"
	PaymentPaidRoutingKey  = "payment.paid"
)

// OutboxInterval 是把 trade_outbox 待发记录刷到 RabbitMQ 的间隔。
const OutboxInterval = 2 * time.Second
