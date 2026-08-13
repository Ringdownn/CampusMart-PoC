package service

import (
	"context"
	"errors"

	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
	"campusmart/user-storage/core/client"
	"campusmart/user-storage/core/model"

	"gorm.io/gorm"
)

// GetByUsername 在没有匹配记录时返回 (nil, nil)。
func GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var u model.User
	err := client.DB().WithContext(ctx).Where("username = ?", username).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		logs.CtxError(ctx, "[GetByUsername] query failed, username=%s, err=%v", username, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return &u, nil
}

func GetByID(ctx context.Context, userID int64) (*model.User, error) {
	var u model.User
	err := client.DB().WithContext(ctx).Where("userID = ?", userID).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		logs.CtxError(ctx, "[GetByID] query failed, userID=%d, err=%v", userID, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return &u, nil
}

// Create 插入用户，并把生成的 ID 回写到 u。
func Create(ctx context.Context, u *model.User) error {
	if u == nil {
		return werror.ParamsError
	}
	u.UserID = 0
	if err := client.DB().WithContext(ctx).Create(u).Error; err != nil {
		logs.CtxError(ctx, "[Create] insert failed, username=%s, err=%v", u.Username, err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}

func Update(ctx context.Context, u *model.User) error {
	if u == nil || u.UserID == 0 {
		return werror.ParamsError
	}
	cols := u.UpdateColumns()
	if len(cols) == 0 {
		return nil
	}
	err := client.DB().WithContext(ctx).Model(&model.User{}).Where("userID = ?", u.UserID).Updates(cols).Error
	if err != nil {
		logs.CtxError(ctx, "[Update] update failed, userID=%d, err=%v", u.UserID, err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}

func MGet(ctx context.Context, userIDs []int64) (map[int64]*model.User, error) {
	result := make(map[int64]*model.User, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	var list []model.User
	if err := client.DB().WithContext(ctx).Where("userID IN ?", userIDs).Find(&list).Error; err != nil {
		logs.CtxError(ctx, "[MGet] query failed, ids=%v, err=%v", userIDs, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	for i := range list {
		result[list[i].UserID] = &list[i]
	}
	return result, nil
}
