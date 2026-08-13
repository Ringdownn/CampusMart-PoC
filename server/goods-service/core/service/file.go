package service

import (
	"context"

	"campusmart/goods-service/core/client"
	"campusmart/goods-service/core/rpc"
	"campusmart/pkg/logs"
	pkgminio "campusmart/pkg/minio"
	"campusmart/pkg/werror"
)

// UploadGoodsPicture 把图片存进 MinIO，替换商品的图片记录，并刷新搜索索引，
// 返回新图片的公网 URL。
func UploadGoodsPicture(ctx context.Context, goodID int64, filename, contentType string, data []byte) (string, error) {
	if goodID <= 0 || len(data) == 0 {
		return "", werror.ParamsError
	}

	objectName, err := client.Minio().Upload(ctx, filename, data, contentType)
	if err != nil {
		logs.CtxError(ctx, "[UploadGoodsPicture] minio upload failed, goodID=%d, err=%v", goodID, err)
		return "", werror.ServiceError.WithCustomMessage(err.Error())
	}
	if err := rpc.ReplacePicture(ctx, goodID, 0, objectName); err != nil {
		return "", err
	}

	PublishIndexUpdate(ctx, goodID)
	return pkgminio.PublicURL(client.PublicBaseURL(), objectName), nil
}

// GetFile 从 MinIO 读出对象内容，供 /app/files/** 路由使用。
func GetFile(ctx context.Context, rawObjectName string) ([]byte, string, error) {
	objectName, err := pkgminio.DecodeObjectName(rawObjectName)
	if err != nil {
		return nil, "", werror.ParamsError.WithCustomMessage(err.Error())
	}
	data, contentType, err := client.Minio().Get(ctx, objectName)
	if err != nil {
		logs.CtxWarn(ctx, "[GetFile] object not found, name=%s, err=%v", objectName, err)
		return nil, "", werror.DataError.WithCustomMessage("file not found")
	}
	return data, contentType, nil
}
