package service

import (
	"context"
	"errors"
	"time"

	"campusmart/payment-storage/core/client"
	"campusmart/payment-storage/core/model"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UpsertBind 新建或刷新用户的支付宝绑定，已软删的记录会被复活。
func UpsertBind(ctx context.Context, bind *model.AlipayAccountBind) error {
	if bind == nil || bind.UserID <= 0 {
		return werror.ParamsError
	}
	now := time.Now()
	if bind.BindTime.IsZero() {
		bind.BindTime = now
	}
	err := client.DB().WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"alipay_user_id":  bind.AlipayUserID,
				"alipay_login_id": bind.AlipayLoginID,
				"nickname":        bind.Nickname,
				"bind_time":       bind.BindTime,
				"is_deleted":      0,
				"update_time":     now,
			}),
		}).
		Create(bind).Error
	if err != nil {
		logs.CtxError(ctx, "[UpsertBind] failed, userID=%d, err=%v", bind.UserID, err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}

// GetBind 在用户没有有效绑定时返回 (nil, nil)。
func GetBind(ctx context.Context, userID int64) (*model.AlipayAccountBind, error) {
	var bind model.AlipayAccountBind
	err := client.DB().WithContext(ctx).Where("user_id = ? AND is_deleted = 0", userID).First(&bind).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		logs.CtxError(ctx, "[GetBind] query failed, userID=%d, err=%v", userID, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return &bind, nil
}

func DeleteBind(ctx context.Context, userID int64) error {
	err := client.DB().WithContext(ctx).Model(&model.AlipayAccountBind{}).
		Where("user_id = ? AND is_deleted = 0", userID).
		Updates(map[string]interface{}{"is_deleted": 1, "update_time": time.Now()}).Error
	if err != nil {
		logs.CtxError(ctx, "[DeleteBind] failed, userID=%d, err=%v", userID, err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}
