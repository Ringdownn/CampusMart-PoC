package main

import (
	"context"

	"campusmart/message-storage/core/handler"
	"campusmart/message-storage/core/util"
	"campusmart/message-storage/kitex_gen/message_storage"
)

// MessageStorageServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type MessageStorageServiceImpl struct{}

func (s *MessageStorageServiceImpl) Create(ctx context.Context, req *message_storage.CreateReq) (*message_storage.CreateResp, error) {
	resp, err := handler.Create(ctx, req)
	if resp == nil {
		resp = message_storage.NewCreateResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *MessageStorageServiceImpl) List(ctx context.Context, req *message_storage.ListReq) (*message_storage.ListResp, error) {
	resp, err := handler.List(ctx, req)
	if resp == nil {
		resp = message_storage.NewListResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *MessageStorageServiceImpl) Recent(ctx context.Context, req *message_storage.RecentReq) (*message_storage.RecentResp, error) {
	resp, err := handler.Recent(ctx, req)
	if resp == nil {
		resp = message_storage.NewRecentResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}
