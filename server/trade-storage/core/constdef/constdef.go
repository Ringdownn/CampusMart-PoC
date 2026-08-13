package constdef

const (
	OrderStatusCreated   = "CREATED"
	OrderStatusPaid      = "PAID"
	OrderStatusSettled   = "SETTLED"
	OrderStatusCancelled = "CANCELLED"

	OutboxStatusNew  = "NEW"
	OutboxStatusSent = "SENT"

	EventOrderCreated   = "order.created"
	EventOrderCancelled = "order.cancelled"
	EventPaymentPaid    = "payment.paid"
	EventOrderSettled   = "trade.order.settled"
)

// ActiveOrderStatuses 列出会阻止同一商品再次下单的状态。
// orders 表上的 uk_active_goods 唯一索引在数据库层面强制这一点。
var ActiveOrderStatuses = []string{OrderStatusCreated, OrderStatusPaid, OrderStatusSettled}
