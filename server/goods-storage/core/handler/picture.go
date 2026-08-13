package handler

import (
	"context"

	"campusmart/goods-storage/core/service"
	"campusmart/goods-storage/kitex_gen/goods_storage"
)

func ReplacePicture(ctx context.Context, req *goods_storage.PictureReq) error {
	return service.ReplacePicture(ctx, req.GetGoodID(), req.GetUserID(), req.GetPictureURL())
}

func GetPicture(ctx context.Context, req *goods_storage.GetPictureReq) (*goods_storage.GetPictureResp, error) {
	url, err := service.GetPicture(ctx, req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods_storage.GetPictureResp{PictureURL: url}, nil
}
