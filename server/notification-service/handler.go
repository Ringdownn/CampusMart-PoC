package main

import (
	"context"

	"campusmart/notification-service/core/handler"
	"campusmart/notification-service/core/util"
	"campusmart/notification-service/kitex_gen/notification"
)

// NotificationServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type NotificationServiceImpl struct{}

func (s *NotificationServiceImpl) Page(ctx context.Context, req *notification.PageReq) (*notification.PageResp, error) {
	resp, err := handler.Page(ctx, req)
	if resp == nil {
		resp = notification.NewPageResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}
