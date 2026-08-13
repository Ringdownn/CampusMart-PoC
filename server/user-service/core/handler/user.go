package handler

import (
	"context"

	"campusmart/pkg/metainfo"
	"campusmart/pkg/werror"
	"campusmart/user-service/core/service"
	"campusmart/user-service/kitex_gen/user"
)

// currentUserID 读取 BFF 放进 kitex metainfo 的调用方身份。
func currentUserID(ctx context.Context) (int64, error) {
	userID, ok := metainfo.UserID(ctx)
	if !ok || userID <= 0 {
		return 0, werror.AppLoginAuth
	}
	return userID, nil
}

func GetCode(ctx context.Context, req *user.GetCodeReq) error {
	return service.SendVerifyCode(ctx, req.GetPhone())
}

func Login(ctx context.Context, req *user.LoginReq) (*user.LoginResp, error) {
	token, err := service.Login(ctx, req.GetUsername(), req.GetPassword())
	if err != nil {
		return nil, err
	}
	return &user.LoginResp{Token: token}, nil
}

func Register(ctx context.Context, req *user.RegisterReq) error {
	return service.Register(ctx, service.RegisterParam{
		Username:   req.GetUsername(),
		Password:   req.GetPassword(),
		Phone:      req.GetPhone(),
		SchoolName: req.GetSchoolName(),
		StudentID:  req.GetStudentID(),
		Code:       req.GetCode(),
	})
}

func GetInfo(ctx context.Context) (*user.GetInfoResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	u, err := service.GetInfo(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &user.GetInfoResp{User: u}, nil
}

func UpdateUserInfo(ctx context.Context, req *user.UpdateUserReq) error {
	userID, err := currentUserID(ctx)
	if err != nil {
		return err
	}
	return service.UpdateUserInfo(ctx, userID, req.GetUser())
}

func GetAvatar(ctx context.Context, req *user.GetAvatarReq) (*user.GetAvatarResp, error) {
	avatar, err := service.GetAvatar(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &user.GetAvatarResp{AvatarURL: avatar}, nil
}

func UploadAvatar(ctx context.Context, req *user.UploadAvatarReq) (*user.UploadAvatarResp, error) {
	publicURL, err := service.UploadAvatar(ctx, req.GetUserID(), req.GetFilename(), req.GetContentType(), req.GetFile())
	if err != nil {
		return nil, err
	}
	return &user.UploadAvatarResp{PublicURL: publicURL}, nil
}

func MGetUserBrief(ctx context.Context, req *user.MGetUserBriefReq) (*user.MGetUserBriefResp, error) {
	users, err := service.MGetUserBrief(ctx, req.GetUserIDs())
	if err != nil {
		return nil, err
	}
	return &user.MGetUserBriefResp{Users: users}, nil
}
