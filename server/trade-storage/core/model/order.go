package model

import (
	"time"

	"campusmart/trade-storage/kitex_gen/trade"
)

const timeLayout = "2006-01-02 15:04:05"

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(timeLayout)
}

func formatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return formatTime(*t)
}

// Order 映射 campusmart_trade 库的 orders 表。
type Order struct {
	ID           int64      `gorm:"column:id;primaryKey;autoIncrement"`
	OrderNo      string     `gorm:"column:order_no"`
	GoodsID      int64      `gorm:"column:goods_id"`
	BuyerID      int64      `gorm:"column:buyer_id"`
	SellerID     int64      `gorm:"column:seller_id"`
	Amount       string     `gorm:"column:amount;type:decimal(10,2)"`
	Status       string     `gorm:"column:status"`
	PayExpireAt  time.Time  `gorm:"column:pay_expire_at"`
	PaidAt       *time.Time `gorm:"column:paid_at"`
	SettledAt    *time.Time `gorm:"column:settled_at"`
	CancelledAt  *time.Time `gorm:"column:cancelled_at"`
	CancelReason string     `gorm:"column:cancel_reason"`
	CreateTime   time.Time  `gorm:"column:create_time;autoCreateTime"`
	UpdateTime   time.Time  `gorm:"column:update_time;autoUpdateTime"`
	IsDeleted    int        `gorm:"column:is_deleted;default:0"`
}

func (Order) TableName() string { return "orders" }

func (o *Order) ToThrift() *trade.Order {
	if o == nil {
		return nil
	}
	return &trade.Order{
		OrderId:      o.ID,
		OrderNo:      o.OrderNo,
		GoodsId:      o.GoodsID,
		BuyerId:      o.BuyerID,
		SellerId:     o.SellerID,
		Amount:       o.Amount,
		Status:       o.Status,
		PayExpireAt:  formatTime(o.PayExpireAt),
		PaidAt:       formatTimePtr(o.PaidAt),
		SettledAt:    formatTimePtr(o.SettledAt),
		CancelledAt:  formatTimePtr(o.CancelledAt),
		CancelReason: o.CancelReason,
		CreateTime:   formatTime(o.CreateTime),
		UpdateTime:   formatTime(o.UpdateTime),
	}
}

// OrderEvent 映射审计表 order_events。
type OrderEvent struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement"`
	OrderID    int64     `gorm:"column:order_id"`
	OrderNo    string    `gorm:"column:order_no"`
	FromStatus string    `gorm:"column:from_status"`
	ToStatus   string    `gorm:"column:to_status"`
	EventType  string    `gorm:"column:event_type"`
	EventBody  string    `gorm:"column:event_body"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime"`
}

func (OrderEvent) TableName() string { return "order_events" }

// TradeOutbox 映射 trade_outbox 表，用于可靠投递事件。
type TradeOutbox struct {
	ID          int64      `gorm:"column:id;primaryKey;autoIncrement"`
	EventID     string     `gorm:"column:event_id"`
	EventType   string     `gorm:"column:event_type"`
	RoutingKey  string     `gorm:"column:routing_key"`
	Payload     string     `gorm:"column:payload"`
	Status      string     `gorm:"column:status;default:NEW"`
	RetryCount  int        `gorm:"column:retry_count;default:0"`
	NextRetryAt *time.Time `gorm:"column:next_retry_at"`
	CreateTime  time.Time  `gorm:"column:create_time;autoCreateTime"`
	UpdateTime  time.Time  `gorm:"column:update_time;autoUpdateTime"`
}

func (TradeOutbox) TableName() string { return "trade_outbox" }

func ParseTime(v string) (time.Time, error) {
	return time.ParseInLocation(timeLayout, v, time.Local)
}
