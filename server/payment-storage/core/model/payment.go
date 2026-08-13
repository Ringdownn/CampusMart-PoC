package model

import (
	"time"

	"campusmart/payment-storage/kitex_gen/payment"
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

// Payment 映射 campusmart_payment 库的 payments 表。
type Payment struct {
	ID            int64      `gorm:"column:id;primaryKey;autoIncrement"`
	OrderID       int64      `gorm:"column:order_id"`
	OrderNo       string     `gorm:"column:order_no"`
	PayNo         string     `gorm:"column:pay_no"`
	BuyerID       int64      `gorm:"column:buyer_id"`
	Amount        string     `gorm:"column:amount;type:decimal(10,2)"`
	Channel       string     `gorm:"column:channel"`
	Status        string     `gorm:"column:status"`
	AlipayTradeNo string     `gorm:"column:alipay_trade_no"`
	NotifyBody    string     `gorm:"column:notify_body"`
	PaidAt        *time.Time `gorm:"column:paid_at"`
	ClosedAt      *time.Time `gorm:"column:closed_at"`
	CreateTime    time.Time  `gorm:"column:create_time;autoCreateTime"`
	UpdateTime    time.Time  `gorm:"column:update_time;autoUpdateTime"`
	IsDeleted     int        `gorm:"column:is_deleted;default:0"`
}

func (Payment) TableName() string { return "payments" }

func (p *Payment) ToThrift() *payment.Payment {
	if p == nil {
		return nil
	}
	return &payment.Payment{
		Id:            p.ID,
		OrderId:       p.OrderID,
		OrderNo:       p.OrderNo,
		PayNo:         p.PayNo,
		BuyerId:       p.BuyerID,
		Amount:        p.Amount,
		Channel:       p.Channel,
		Status:        p.Status,
		AlipayTradeNo: p.AlipayTradeNo,
		PaidAt:        formatTimePtr(p.PaidAt),
		ClosedAt:      formatTimePtr(p.ClosedAt),
		CreateTime:    formatTime(p.CreateTime),
		UpdateTime:    formatTime(p.UpdateTime),
	}
}

func PaymentFromThrift(p *payment.Payment) *Payment {
	if p == nil {
		return nil
	}
	return &Payment{
		ID:            p.Id,
		OrderID:       p.OrderId,
		OrderNo:       p.OrderNo,
		PayNo:         p.PayNo,
		BuyerID:       p.BuyerId,
		Amount:        p.Amount,
		Channel:       p.Channel,
		Status:        p.Status,
		AlipayTradeNo: p.AlipayTradeNo,
	}
}

// PaymentOutbox 映射 payment_outbox 表，用于可靠投递事件。
type PaymentOutbox struct {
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

func (PaymentOutbox) TableName() string { return "payment_outbox" }

// AlipayAccountBind 映射 alipay_account_binds 表。
type AlipayAccountBind struct {
	ID            int64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserID        int64     `gorm:"column:user_id"`
	AlipayUserID  string    `gorm:"column:alipay_user_id"`
	AlipayLoginID string    `gorm:"column:alipay_login_id"`
	Nickname      string    `gorm:"column:nickname"`
	BindTime      time.Time `gorm:"column:bind_time"`
	CreateTime    time.Time `gorm:"column:create_time;autoCreateTime"`
	UpdateTime    time.Time `gorm:"column:update_time;autoUpdateTime"`
	IsDeleted     int       `gorm:"column:is_deleted;default:0"`
}

func (AlipayAccountBind) TableName() string { return "alipay_account_binds" }

func (b *AlipayAccountBind) ToThrift() *payment.AlipayBind {
	if b == nil {
		return nil
	}
	return &payment.AlipayBind{
		Id:            b.ID,
		UserId:        b.UserID,
		AlipayUserId:  b.AlipayUserID,
		AlipayLoginId: b.AlipayLoginID,
		Nickname:      b.Nickname,
		BindTime:      formatTime(b.BindTime),
	}
}

func BindFromThrift(b *payment.AlipayBind) *AlipayAccountBind {
	if b == nil {
		return nil
	}
	return &AlipayAccountBind{
		UserID:        b.UserId,
		AlipayUserID:  b.AlipayUserId,
		AlipayLoginID: b.AlipayLoginId,
		Nickname:      b.Nickname,
		BindTime:      time.Now(),
	}
}
