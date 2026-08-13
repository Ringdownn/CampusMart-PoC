package main

import (
	"context"

	"campusmart/notification-storage/core/handler"
	"campusmart/notification-storage/core/util"
	"campusmart/notification-storage/kitex_gen/notification_storage"
)

// NotificationStorageServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type NotificationStorageServiceImpl struct{}

func (s *NotificationStorageServiceImpl) Page(ctx context.Context, req *notification_storage.PageReq) (*notification_storage.PageResp, error) {
	resp, err := handler.Page(ctx, req)
	if resp == nil {
		resp = notification_storage.NewPageResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}
