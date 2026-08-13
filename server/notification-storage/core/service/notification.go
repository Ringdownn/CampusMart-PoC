package service

import (
	"context"

	"campusmart/notification-storage/core/client"
	"campusmart/notification-storage/core/model"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
)

// Page 按 sendTime 倒序返回一页通知以及总数。
func Page(ctx context.Context, current, size int64) ([]*model.Notification, int64, error) {
	if size <= 0 {
		size = 10
	}
	offset := 0
	if current > 1 {
		offset = int((current - 1) * size)
	}

	var total int64
	if err := client.DB().WithContext(ctx).Model(&model.Notification{}).Count(&total).Error; err != nil {
		logs.CtxError(ctx, "[Page] count failed, err=%v", err)
		return nil, 0, werror.DataError.WithCustomMessage(err.Error())
	}

	var list []*model.Notification
	err := client.DB().WithContext(ctx).
		Model(&model.Notification{}).
		Order("sendTime DESC").
		Offset(offset).
		Limit(int(size)).
		Find(&list).Error
	if err != nil {
		logs.CtxError(ctx, "[Page] query failed, err=%v", err)
		return nil, 0, werror.DataError.WithCustomMessage(err.Error())
	}
	return list, total, nil
}
