package model

import (
	"time"

	"campusmart/wallet-storage/kitex_gen/wallet"
)

const timeLayout = "2006-01-02 15:04:05"

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(timeLayout)
}

// UserWallet 映射 campusmart_wallet 库的 user_wallets 表。
type UserWallet struct {
	ID              int64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserID          int64     `gorm:"column:user_id"`
	AvailableAmount string    `gorm:"column:available_amount;type:decimal(10,2)"`
	FrozenAmount    string    `gorm:"column:frozen_amount;type:decimal(10,2)"`
	CreateTime      time.Time `gorm:"column:create_time;autoCreateTime"`
	UpdateTime      time.Time `gorm:"column:update_time;autoUpdateTime"`
	IsDeleted       int       `gorm:"column:is_deleted;default:0"`
}

func (UserWallet) TableName() string { return "user_wallets" }

func (w *UserWallet) ToThrift() *wallet.Wallet {
	if w == nil {
		return nil
	}
	return &wallet.Wallet{
		Id:              w.ID,
		UserId:          w.UserID,
		AvailableAmount: w.AvailableAmount,
		FrozenAmount:    w.FrozenAmount,
		CreateTime:      formatTime(w.CreateTime),
		UpdateTime:      formatTime(w.UpdateTime),
	}
}

// WalletFlow 映射流水表 wallet_flows。
type WalletFlow struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserID       int64     `gorm:"column:user_id"`
	OrderID      *int64    `gorm:"column:order_id"`
	OrderNo      *string   `gorm:"column:order_no"`
	FlowNo       string    `gorm:"column:flow_no"`
	FlowType     string    `gorm:"column:flow_type"`
	Amount       string    `gorm:"column:amount;type:decimal(10,2)"`
	BalanceAfter string    `gorm:"column:balance_after;type:decimal(10,2)"`
	Remark       string    `gorm:"column:remark"`
	CreateTime   time.Time `gorm:"column:create_time;autoCreateTime"`
	IsDeleted    int       `gorm:"column:is_deleted;default:0"`
}

func (WalletFlow) TableName() string { return "wallet_flows" }

func (f *WalletFlow) ToThrift() *wallet.WalletFlow {
	if f == nil {
		return nil
	}
	out := &wallet.WalletFlow{
		Id:           f.ID,
		UserId:       f.UserID,
		FlowNo:       f.FlowNo,
		FlowType:     f.FlowType,
		Amount:       f.Amount,
		BalanceAfter: f.BalanceAfter,
		Remark:       f.Remark,
		CreateTime:   formatTime(f.CreateTime),
	}
	if f.OrderID != nil {
		out.OrderId = *f.OrderID
	}
	if f.OrderNo != nil {
		out.OrderNo = *f.OrderNo
	}
	return out
}
