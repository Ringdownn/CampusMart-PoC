package rpc

import (
	"context"

	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
	"campusmart/user-service/kitex_gen/common"
	"campusmart/user-service/kitex_gen/user_storage"
	"campusmart/user-service/kitex_gen/user_storage/userstorageservice"
)

var userStorageCli userstorageservice.Client

// MustInitUserStorage 构建 user-storage 的 kitex 客户端，默认走 Nacos 发现；
// 设置了 USER_STORAGE_ADDR 则直连指定的 host:port。
func MustInitUserStorage() {
	opts, err := bootstrap.NewClientOptions("user-storage", config.Env("USER_STORAGE_ADDR", ""))
	if err != nil {
		panic("init user-storage client failed: " + err.Error())
	}
	cli, err := userstorageservice.NewClient("user-storage", opts...)
	if err != nil {
		panic("init user-storage client failed: " + err.Error())
	}
	userStorageCli = cli
	logs.Info("[user-service] user-storage client ready")
}

// GetUserByUsername 在用户名未被占用时返回 (nil, nil)。
func GetUserByUsername(ctx context.Context, username string) (*common.User, error) {
	resp, err := userStorageCli.GetByUsername(ctx, &user_storage.GetByUsernameReq{Username: username})
	if err != nil {
		logs.CtxError(ctx, "[GetUserByUsername] rpc failed, username=%s, err=%v", username, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	if !resp.GetFound() {
		return nil, nil
	}
	return resp.GetUser(), nil
}

// GetUserByID 在用户不存在时返回 (nil, nil)。
func GetUserByID(ctx context.Context, userID int64) (*common.User, error) {
	resp, err := userStorageCli.GetByID(ctx, &user_storage.GetByIDReq{UserID: userID})
	if err != nil {
		logs.CtxError(ctx, "[GetUserByID] rpc failed, userID=%d, err=%v", userID, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	if !resp.GetFound() {
		return nil, nil
	}
	return resp.GetUser(), nil
}

func CreateUser(ctx context.Context, u *common.User) (int64, error) {
	resp, err := userStorageCli.Create(ctx, &user_storage.CreateUserReq{User: u})
	if err != nil {
		logs.CtxError(ctx, "[CreateUser] rpc failed, username=%s, err=%v", u.GetUsername(), err)
		return 0, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return 0, err
	}
	return resp.GetUserID(), nil
}

func UpdateUser(ctx context.Context, u *common.User) error {
	resp, err := userStorageCli.Update(ctx, &user_storage.UpdateUserReq{User: u})
	if err != nil {
		logs.CtxError(ctx, "[UpdateUser] rpc failed, userID=%d, err=%v", u.GetUserID(), err)
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}

func MGetUsers(ctx context.Context, userIDs []int64) (map[int64]*common.User, error) {
	if len(userIDs) == 0 {
		return map[int64]*common.User{}, nil
	}
	resp, err := userStorageCli.MGet(ctx, &user_storage.MGetReq{UserIDs: userIDs})
	if err != nil {
		logs.CtxError(ctx, "[MGetUsers] rpc failed, ids=%v, err=%v", userIDs, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetUsers(), nil
}
