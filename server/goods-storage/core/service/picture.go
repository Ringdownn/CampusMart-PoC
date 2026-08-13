package service

import (
	"context"

	"campusmart/goods-storage/core/client"
	"campusmart/goods-storage/core/model"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"

	"gorm.io/gorm"
)

// ReplacePicture 先删掉该商品已有的图片记录再插入新的，
// 与原 uploadGoodsPicture 的行为一致。
func ReplacePicture(ctx context.Context, goodID, userID int64, pictureURL string) error {
	if goodID <= 0 || pictureURL == "" {
		return werror.ParamsError
	}
	err := client.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("goodID = ?", goodID).Delete(&model.Picture{}).Error; err != nil {
			return err
		}
		return tx.Create(&model.Picture{
			PictureURL: pictureURL,
			GoodID:     goodID,
			UserID:     userID,
		}).Error
	})
	if err != nil {
		logs.CtxError(ctx, "[ReplacePicture] failed, goodID=%d, err=%v", goodID, err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}

// GetPicture 返回商品的第一张图片 URL，没有则返回 ""。
func GetPicture(ctx context.Context, goodID int64) (string, error) {
	var url string
	err := client.DB().WithContext(ctx).
		Model(&model.Picture{}).
		Select("pictureURL").
		Where("goodID = ?", goodID).
		Limit(1).
		Scan(&url).Error
	if err != nil {
		logs.CtxError(ctx, "[GetPicture] query failed, goodID=%d, err=%v", goodID, err)
		return "", werror.DataError.WithCustomMessage(err.Error())
	}
	return url, nil
}
