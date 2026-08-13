package main

import (
	"context"

	"campusmart/message-service/core/handler"
	"campusmart/message-service/core/util"
	"campusmart/message-service/kitex_gen/message"
)

// MessageServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type MessageServiceImpl struct{}

func (s *MessageServiceImpl) List(ctx context.Context, req *message.ListReq) (*message.ListResp, error) {
	resp, err := handler.List(ctx, req)
	if resp == nil {
		resp = message.NewListResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *MessageServiceImpl) Recent(ctx context.Context, req *message.RecentReq) (*message.RecentResp, error) {
	resp, err := handler.Recent(ctx, req)
	if resp == nil {
		resp = message.NewRecentResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *MessageServiceImpl) Send(ctx context.Context, req *message.SendReq) (*message.SendResp, error) {
	resp, err := handler.Send(ctx, req)
	if resp == nil {
		resp = message.NewSendResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}
