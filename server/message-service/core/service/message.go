package service

import (
	"context"
	"strconv"
	"time"

	"campusmart/message-service/core/rpc"
	"campusmart/message-service/kitex_gen/common"
	"campusmart/pkg/werror"
)

// SendTimeLayout 是 WebSocket 客户端现有的时间格式。
const SendTimeLayout = "2006-01-02T15:04:05.000"

// List 返回一个会话的消息列表，并补上收发双方的展示信息。
func List(ctx context.Context, senderID, receiverID, goodID int64) ([]*common.MessageVo, error) {
	messages, err := rpc.ListMessages(ctx, senderID, receiverID, goodID)
	if err != nil {
		return nil, err
	}

	briefs := rpc.MGetUserBrief(ctx, dedupe([]int64{senderID, receiverID}))
	out := make([]*common.MessageVo, 0, len(messages))
	for _, m := range messages {
		vo := &common.MessageVo{
			MessageID:      m.GetMessageID(),
			SenderID:       m.GetSenderID(),
			ReceiverID:     m.GetReceiverID(),
			GoodID:         m.GetGoodID(),
			MessageContent: m.GetMessageContent(),
			SendTime:       toMillis(m.GetSendTime()),
		}
		if b, ok := briefs[m.GetSenderID()]; ok && b != nil {
			vo.SenderNickname = b.GetNickname()
			vo.SenderAvatarURL = b.GetAvatarURL()
		}
		if b, ok := briefs[m.GetReceiverID()]; ok && b != nil {
			vo.ReceiverNickname = b.GetNickname()
			vo.ReceiverAvatarURL = b.GetAvatarURL()
		}
		out = append(out, vo)
	}
	return out, nil
}

// Recent 按（商品，对端）维度列出每个会话的最新消息，
// 用两次批量 RPC 补上对端资料和商品封面。
func Recent(ctx context.Context, userID int64) ([]*common.RecentChatVo, error) {
	if userID <= 0 {
		return nil, werror.ParamsError
	}
	pairs, err := rpc.RecentPairs(ctx, userID)
	if err != nil {
		return nil, err
	}

	otherIDs := make([]int64, 0, len(pairs))
	goodIDs := make([]int64, 0, len(pairs))
	for _, p := range pairs {
		otherIDs = append(otherIDs, p.GetOtherID())
		goodIDs = append(goodIDs, p.GetGoodID())
	}
	userBriefs := rpc.MGetUserBrief(ctx, dedupe(otherIDs))
	goodsBriefs := rpc.MGetGoodsBrief(ctx, dedupe(goodIDs))

	out := make([]*common.RecentChatVo, 0, len(pairs))
	for _, p := range pairs {
		vo := &common.RecentChatVo{
			OtherID:            strconv.FormatInt(p.GetOtherID(), 10),
			GoodID:             p.GetGoodID(),
			LastestMessage:     p.GetLastestMessage(),
			LastestMessageTime: p.GetLastestMessageTime(),
		}
		if b, ok := userBriefs[p.GetOtherID()]; ok && b != nil {
			vo.OtherNickname = b.GetNickname()
			vo.OtherAvatarURL = b.GetAvatarURL()
		}
		if g, ok := goodsBriefs[p.GetGoodID()]; ok && g != nil {
			vo.GoodTitle = g.GetTitle()
			vo.GoodPictureURL = g.GetPictureURL()
		}
		out = append(out, vo)
	}
	return out, nil
}

// Send 落库一条消息，WebSocket 读循环和 Kitex 的 Send 方法都会调用它。
func Send(ctx context.Context, m *common.Message) (*common.Message, error) {
	if m == nil || m.GetSenderID() <= 0 || m.GetReceiverID() <= 0 ||
		m.GetGoodID() <= 0 || m.GetMessageContent() == "" {
		return nil, werror.ParamsError
	}
	if m.GetSendTime() == "" {
		m.SendTime = time.Now().Format(SendTimeLayout)
	}
	return rpc.CreateMessage(ctx, m)
}

// toMillis 把存储格式的时间转成 Android 客户端需要的毫秒时间戳。
func toMillis(v string) int64 {
	if v == "" {
		return 0
	}
	if t, err := time.ParseInLocation(SendTimeLayout, v, time.Local); err == nil {
		return t.UnixMilli()
	}
	if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
		return t.UnixMilli()
	}
	return 0
}

func dedupe(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
