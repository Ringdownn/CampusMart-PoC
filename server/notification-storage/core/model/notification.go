package model

import (
	"time"

	"campusmart/notification-storage/kitex_gen/common"
)

const timeLayout = "2006-01-02 15:04:05"

// Notification 映射 campusmart_notification 库的 notification 表。
type Notification struct {
	NotificationID      int64      `gorm:"column:notificationID;primaryKey;autoIncrement"`
	SenderName          string     `gorm:"column:senderName"`
	NotificationContent string     `gorm:"column:notification_content"`
	SendTime            *time.Time `gorm:"column:sendTime"`
}

func (Notification) TableName() string { return "notification" }

func (n *Notification) ToThrift() *common.Notification {
	if n == nil {
		return nil
	}
	sendTime := ""
	if n.SendTime != nil {
		sendTime = n.SendTime.Format(timeLayout)
	}
	return &common.Notification{
		NotificationID:      n.NotificationID,
		SenderName:          n.SenderName,
		NotificationContent: n.NotificationContent,
		SendTime:            sendTime,
	}
}
