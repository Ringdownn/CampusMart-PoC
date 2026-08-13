package main

import (
	"context"

	"campusmart/user-storage/core/handler"
	"campusmart/user-storage/core/util"
	"campusmart/user-storage/kitex_gen/common"
	"campusmart/user-storage/kitex_gen/user_storage"
)

// UserStorageServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type UserStorageServiceImpl struct{}

func (s *UserStorageServiceImpl) GetByUsername(ctx context.Context, req *user_storage.GetByUsernameReq) (*user_storage.GetUserResp, error) {
	resp, err := handler.GetByUsername(ctx, req)
	if resp == nil {
		resp = user_storage.NewGetUserResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *UserStorageServiceImpl) GetByID(ctx context.Context, req *user_storage.GetByIDReq) (*user_storage.GetUserResp, error) {
	resp, err := handler.GetByID(ctx, req)
	if resp == nil {
		resp = user_storage.NewGetUserResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *UserStorageServiceImpl) Create(ctx context.Context, req *user_storage.CreateUserReq) (*user_storage.CreateUserResp, error) {
	resp, err := handler.Create(ctx, req)
	if resp == nil {
		resp = user_storage.NewCreateUserResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *UserStorageServiceImpl) Update(ctx context.Context, req *user_storage.UpdateUserReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.Update(ctx, req)), nil
}

func (s *UserStorageServiceImpl) MGet(ctx context.Context, req *user_storage.MGetReq) (*user_storage.MGetResp, error) {
	resp, err := handler.MGet(ctx, req)
	if resp == nil {
		resp = user_storage.NewMGetResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}
