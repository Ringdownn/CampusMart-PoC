package main

import (
	"context"

	"campusmart/user-service/core/handler"
	"campusmart/user-service/core/util"
	"campusmart/user-service/kitex_gen/common"
	"campusmart/user-service/kitex_gen/user"
)

// UserServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type UserServiceImpl struct{}

func (s *UserServiceImpl) GetCode(ctx context.Context, req *user.GetCodeReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.GetCode(ctx, req)), nil
}

func (s *UserServiceImpl) Login(ctx context.Context, req *user.LoginReq) (*user.LoginResp, error) {
	resp, err := handler.Login(ctx, req)
	if resp == nil {
		resp = user.NewLoginResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *UserServiceImpl) Register(ctx context.Context, req *user.RegisterReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.Register(ctx, req)), nil
}

func (s *UserServiceImpl) GetInfo(ctx context.Context) (*user.GetInfoResp, error) {
	resp, err := handler.GetInfo(ctx)
	if resp == nil {
		resp = user.NewGetInfoResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *UserServiceImpl) UpdateUserInfo(ctx context.Context, req *user.UpdateUserReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.UpdateUserInfo(ctx, req)), nil
}

func (s *UserServiceImpl) GetAvatar(ctx context.Context, req *user.GetAvatarReq) (*user.GetAvatarResp, error) {
	resp, err := handler.GetAvatar(ctx, req)
	if resp == nil {
		resp = user.NewGetAvatarResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *UserServiceImpl) UploadAvatar(ctx context.Context, req *user.UploadAvatarReq) (*user.UploadAvatarResp, error) {
	resp, err := handler.UploadAvatar(ctx, req)
	if resp == nil {
		resp = user.NewUploadAvatarResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *UserServiceImpl) MGetUserBrief(ctx context.Context, req *user.MGetUserBriefReq) (*user.MGetUserBriefResp, error) {
	resp, err := handler.MGetUserBrief(ctx, req)
	if resp == nil {
		resp = user.NewMGetUserBriefResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}
