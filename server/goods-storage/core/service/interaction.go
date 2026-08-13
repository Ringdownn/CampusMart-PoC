package service

import (
	"context"
	"errors"

	"campusmart/goods-storage/core/client"
	"campusmart/goods-storage/core/model"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"

	"gorm.io/gorm"
)

// ToggleLike 插入或删除点赞记录，返回操作后的状态。
func ToggleLike(ctx context.Context, userID, goodID int64) (isLiked bool, count int32, err error) {
	if userID <= 0 || goodID <= 0 {
		return false, 0, werror.ParamsError
	}
	txErr := client.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing model.GoodsLike
		findErr := tx.Where("userID = ? AND goodID = ?", userID, goodID).First(&existing).Error
		switch {
		case findErr == nil:
			if err := tx.Where("likeID = ?", existing.LikeID).Delete(&model.GoodsLike{}).Error; err != nil {
				return err
			}
			isLiked = false
		case errors.Is(findErr, gorm.ErrRecordNotFound):
			if err := tx.Create(&model.GoodsLike{UserID: userID, GoodID: goodID}).Error; err != nil {
				return err
			}
			isLiked = true
		default:
			return findErr
		}

		var total int64
		if err := tx.Model(&model.GoodsLike{}).Where("goodID = ?", goodID).Count(&total).Error; err != nil {
			return err
		}
		count = int32(total)
		return nil
	})
	if txErr != nil {
		logs.CtxError(ctx, "[ToggleLike] failed, userID=%d, goodID=%d, err=%v", userID, goodID, txErr)
		return false, 0, werror.DataError.WithCustomMessage(txErr.Error())
	}
	return isLiked, count, nil
}

func CountLike(ctx context.Context, goodID int64) (int32, error) {
	var total int64
	if err := client.DB().WithContext(ctx).Model(&model.GoodsLike{}).Where("goodID = ?", goodID).Count(&total).Error; err != nil {
		logs.CtxError(ctx, "[CountLike] failed, goodID=%d, err=%v", goodID, err)
		return 0, werror.DataError.WithCustomMessage(err.Error())
	}
	return int32(total), nil
}

func CheckLike(ctx context.Context, userID, goodID int64) (bool, error) {
	var total int64
	err := client.DB().WithContext(ctx).Model(&model.GoodsLike{}).
		Where("userID = ? AND goodID = ?", userID, goodID).Count(&total).Error
	if err != nil {
		logs.CtxError(ctx, "[CheckLike] failed, userID=%d, goodID=%d, err=%v", userID, goodID, err)
		return false, werror.DataError.WithCustomMessage(err.Error())
	}
	return total > 0, nil
}

// ToggleCollection 插入或删除收藏记录，返回操作后的状态。
func ToggleCollection(ctx context.Context, userID, goodID int64) (isCollected bool, count int32, err error) {
	if userID <= 0 || goodID <= 0 {
		return false, 0, werror.ParamsError
	}
	txErr := client.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing model.GoodsCollection
		findErr := tx.Where("userID = ? AND goodID = ?", userID, goodID).First(&existing).Error
		switch {
		case findErr == nil:
			if err := tx.Where("collectionID = ?", existing.CollectionID).Delete(&model.GoodsCollection{}).Error; err != nil {
				return err
			}
			isCollected = false
		case errors.Is(findErr, gorm.ErrRecordNotFound):
			if err := tx.Create(&model.GoodsCollection{UserID: userID, GoodID: goodID}).Error; err != nil {
				return err
			}
			isCollected = true
		default:
			return findErr
		}

		var total int64
		if err := tx.Model(&model.GoodsCollection{}).Where("goodID = ?", goodID).Count(&total).Error; err != nil {
			return err
		}
		count = int32(total)
		return nil
	})
	if txErr != nil {
		logs.CtxError(ctx, "[ToggleCollection] failed, userID=%d, goodID=%d, err=%v", userID, goodID, txErr)
		return false, 0, werror.DataError.WithCustomMessage(txErr.Error())
	}
	return isCollected, count, nil
}

func CountCollection(ctx context.Context, goodID int64) (int32, error) {
	var total int64
	err := client.DB().WithContext(ctx).Model(&model.GoodsCollection{}).Where("goodID = ?", goodID).Count(&total).Error
	if err != nil {
		logs.CtxError(ctx, "[CountCollection] failed, goodID=%d, err=%v", goodID, err)
		return 0, werror.DataError.WithCustomMessage(err.Error())
	}
	return int32(total), nil
}

func CheckCollection(ctx context.Context, userID, goodID int64) (bool, error) {
	var total int64
	err := client.DB().WithContext(ctx).Model(&model.GoodsCollection{}).
		Where("userID = ? AND goodID = ?", userID, goodID).Count(&total).Error
	if err != nil {
		logs.CtxError(ctx, "[CheckCollection] failed, userID=%d, goodID=%d, err=%v", userID, goodID, err)
		return false, werror.DataError.WithCustomMessage(err.Error())
	}
	return total > 0, nil
}
