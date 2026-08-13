package handler

import (
	"context"

	"campusmart/goods-service/core/service"
	"campusmart/goods-service/kitex_gen/goods"
)

func UploadGoodsPicture(ctx context.Context, req *goods.UploadGoodsPictureReq) (*goods.UploadFileResp, error) {
	publicURL, err := service.UploadGoodsPicture(ctx, req.GetGoodID(), req.GetFilename(), req.GetContentType(), req.GetFile())
	if err != nil {
		return nil, err
	}
	return &goods.UploadFileResp{PublicURL: publicURL}, nil
}

func GetFile(ctx context.Context, req *goods.GetFileReq) (*goods.GetFileResp, error) {
	data, contentType, err := service.GetFile(ctx, req.GetObjectName())
	if err != nil {
		return nil, err
	}
	return &goods.GetFileResp{Data: data, ContentType: contentType}, nil
}
