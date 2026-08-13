package handler

import (
	"context"

	"campusmart/pkg/logs"
	"campusmart/user-storage/core/model"
	"campusmart/user-storage/core/service"
	"campusmart/user-storage/kitex_gen/common"
	"campusmart/user-storage/kitex_gen/user_storage"
)

func GetByUsername(ctx context.Context, req *user_storage.GetByUsernameReq) (*user_storage.GetUserResp, error) {
	u, err := service.GetByUsername(ctx, req.GetUsername())
	if err != nil {
		return nil, err
	}
	if u == nil {
		return &user_storage.GetUserResp{Found: false}, nil
	}
	return &user_storage.GetUserResp{User: u.ToThrift(), Found: true}, nil
}

func GetByID(ctx context.Context, req *user_storage.GetByIDReq) (*user_storage.GetUserResp, error) {
	u, err := service.GetByID(ctx, req.GetUserID())
	if err != nil {
		return nil, err
	}
	if u == nil {
		return &user_storage.GetUserResp{Found: false}, nil
	}
	return &user_storage.GetUserResp{User: u.ToThrift(), Found: true}, nil
}

func Create(ctx context.Context, req *user_storage.CreateUserReq) (*user_storage.CreateUserResp, error) {
	m := model.FromThrift(req.GetUser())
	if err := service.Create(ctx, m); err != nil {
		return nil, err
	}
	logs.CtxInfo(ctx, "[Create] user created, userID=%d", m.UserID)
	return &user_storage.CreateUserResp{UserID: m.UserID}, nil
}

func Update(ctx context.Context, req *user_storage.UpdateUserReq) error {
	return service.Update(ctx, model.FromThrift(req.GetUser()))
}

func MGet(ctx context.Context, req *user_storage.MGetReq) (*user_storage.MGetResp, error) {
	users, err := service.MGet(ctx, req.GetUserIDs())
	if err != nil {
		return nil, err
	}
	out := make(map[int64]*common.User, len(users))
	for id, u := range users {
		out[id] = u.ToThrift()
	}
	return &user_storage.MGetResp{Users: out}, nil
}
