package service

import (
	"context"

	"campusmart/message-storage/core/client"
	"campusmart/message-storage/core/model"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
)

// recentPairsSQL 按会话（goodID + 无序的用户对）分组，取每组最新的一条消息。
// 原版还会 JOIN user、goods、picture 三张表；分库后它们不在本库，
// 改由 message-service 通过 RPC 补齐。
const recentPairsSQL = `
SELECT
    dialog.goodID AS good_id,
    CASE WHEN dialog.userX = ? THEN dialog.userY ELSE dialog.userX END AS other_id,
    latestMsg.message_content AS lastest_message,
    UNIX_TIMESTAMP(latestMsg.sendTime) * 1000 AS lastest_message_time
FROM
    (SELECT
         goodID,
         LEAST(senderID, receiverID)    AS userX,
         GREATEST(senderID, receiverID) AS userY,
         MAX(messageID)                 AS latestMessageID
     FROM message
     WHERE senderID = ? OR receiverID = ?
     GROUP BY goodID, userX, userY) AS dialog
    JOIN message latestMsg ON latestMsg.messageID = dialog.latestMessageID
ORDER BY latestMsg.sendTime DESC, latestMsg.messageID DESC`

// Create 插入消息，并把生成的 ID 回写到 m。
func Create(ctx context.Context, m *model.Message) error {
	if m == nil {
		return werror.ParamsError
	}
	m.MessageID = 0
	if err := client.DB().WithContext(ctx).Create(m).Error; err != nil {
		logs.CtxError(ctx, "[Create] insert failed, sender=%d, receiver=%d, err=%v", m.SenderID, m.ReceiverID, err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}

// List 返回两个用户围绕某个商品的完整会话。
func List(ctx context.Context, senderID, receiverID, goodID int64) ([]*model.Message, error) {
	var list []*model.Message
	err := client.DB().WithContext(ctx).
		Where("goodID = ? AND ((senderID = ? AND receiverID = ?) OR (senderID = ? AND receiverID = ?))",
			goodID, senderID, receiverID, receiverID, senderID).
		Order("sendTime ASC, messageID ASC").
		Find(&list).Error
	if err != nil {
		logs.CtxError(ctx, "[List] query failed, sender=%d, receiver=%d, good=%d, err=%v", senderID, receiverID, goodID, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return list, nil
}

func Recent(ctx context.Context, userID int64) ([]*model.RecentPair, error) {
	var pairs []*model.RecentPair
	err := client.DB().WithContext(ctx).Raw(recentPairsSQL, userID, userID, userID).Scan(&pairs).Error
	if err != nil {
		logs.CtxError(ctx, "[Recent] query failed, userID=%d, err=%v", userID, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return pairs, nil
}
