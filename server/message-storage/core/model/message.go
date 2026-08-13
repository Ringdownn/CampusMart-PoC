package model

import (
	"time"

	"campusmart/message-storage/kitex_gen/common"
)

// SendTimeLayout 是 WebSocket 客户端现有的时间格式。
const SendTimeLayout = "2006-01-02T15:04:05.000"

// Message 映射 campusmart_message 库的 message 表。
type Message struct {
	MessageID      int64     `gorm:"column:messageID;primaryKey;autoIncrement"`
	SenderID       int64     `gorm:"column:senderID"`
	ReceiverID     int64     `gorm:"column:receiverID"`
	GoodID         int64     `gorm:"column:goodID"`
	MessageContent string    `gorm:"column:message_content"`
	SendTime       time.Time `gorm:"column:sendTime"`
}

func (Message) TableName() string { return "message" }

func (m *Message) ToThrift() *common.Message {
	if m == nil {
		return nil
	}
	return &common.Message{
		MessageID:      m.MessageID,
		SenderID:       m.SenderID,
		ReceiverID:     m.ReceiverID,
		GoodID:         m.GoodID,
		MessageContent: m.MessageContent,
		SendTime:       m.SendTime.Format(SendTimeLayout),
	}
}

// SendTimeMillis 返回 Android 客户端读取的毫秒时间戳。
func (m *Message) SendTimeMillis() int64 {
	if m == nil || m.SendTime.IsZero() {
		return 0
	}
	return m.SendTime.UnixMilli()
}

func FromThrift(m *common.Message) *Message {
	if m == nil {
		return nil
	}
	return &Message{
		MessageID:      m.MessageID,
		SenderID:       m.SenderID,
		ReceiverID:     m.ReceiverID,
		GoodID:         m.GoodID,
		MessageContent: m.MessageContent,
		SendTime:       ParseSendTime(m.SendTime),
	}
}

// ParseSendTime 接受 WebSocket 时间格式或 RFC3339，都解析不了就取当前时间。
func ParseSendTime(v string) time.Time {
	if v == "" {
		return time.Now()
	}
	if t, err := time.ParseInLocation(SendTimeLayout, v, time.Local); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
		return t
	}
	return time.Now()
}

// RecentPair 是按会话聚合后的投影。昵称、头像和商品详情
// 由 message-service 通过 RPC 补齐。
type RecentPair struct {
	OtherID            int64  `gorm:"column:other_id"`
	GoodID             int64  `gorm:"column:good_id"`
	LastestMessage     string `gorm:"column:lastest_message"`
	LastestMessageTime int64  `gorm:"column:lastest_message_time"`
}
