package service

import (
	"context"
	"time"

	"campusmart/payment-storage/core/client"
	"campusmart/payment-storage/core/constdef"
	"campusmart/payment-storage/core/model"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CreateOutbox 入队一个事件，event_id 重复时忽略。
func CreateOutbox(ctx context.Context, e *model.PaymentOutbox) error {
	if e == nil {
		return werror.ParamsError
	}
	err := client.DB().WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "event_id"}}, DoNothing: true}).
		Create(e).Error
	if err != nil {
		logs.CtxError(ctx, "[CreateOutbox] failed, eventID=%s, err=%v", e.EventID, err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}

func ListPendingOutbox(ctx context.Context, limit int) ([]*model.PaymentOutbox, error) {
	if limit <= 0 {
		limit = 20
	}
	var events []*model.PaymentOutbox
	err := client.DB().WithContext(ctx).
		Where("status = ? AND (next_retry_at IS NULL OR next_retry_at <= ?)", constdef.OutboxStatusNew, time.Now()).
		Order("id ASC").
		Limit(limit).
		Find(&events).Error
	if err != nil {
		logs.CtxError(ctx, "[ListPendingOutbox] query failed, err=%v", err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return events, nil
}

func MarkOutboxSent(ctx context.Context, id int64) error {
	err := client.DB().WithContext(ctx).Model(&model.PaymentOutbox{}).
		Where("id = ? AND status = ?", id, constdef.OutboxStatusNew).
		Updates(map[string]interface{}{"status": constdef.OutboxStatusSent, "update_time": time.Now()}).Error
	if err != nil {
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}

func MarkOutboxFailed(ctx context.Context, id int64) error {
	now := time.Now()
	err := client.DB().WithContext(ctx).Model(&model.PaymentOutbox{}).
		Where("id = ? AND status = ?", id, constdef.OutboxStatusNew).
		Updates(map[string]interface{}{
			"retry_count":   gorm.Expr("retry_count + 1"),
			"next_retry_at": now.Add(30 * time.Second),
			"update_time":   now,
		}).Error
	if err != nil {
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}
