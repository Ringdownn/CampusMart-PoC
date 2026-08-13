package rpc

import (
	"context"

	"campusmart/goods-service/kitex_gen/common"
	"campusmart/goods-service/kitex_gen/user"
	"campusmart/goods-service/kitex_gen/user/userservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
)

var userCli userservice.Client

func MustInitUserService() {
	opts, err := bootstrap.NewClientOptions("user-service", config.Env("USER_SERVICE_ADDR", ""))
	if err != nil {
		panic("init user-service client failed: " + err.Error())
	}
	cli, err := userservice.NewClient("user-service", opts...)
	if err != nil {
		panic("init user-service client failed: " + err.Error())
	}
	userCli = cli
	logs.Info("[goods-service] user-service client ready")
}

// MGetUserBrief 批量查发布者的昵称和头像。它替代了原 GoodsMapper 里
// `goods JOIN user` 那部分，所以刻意做成一次批量调用而不是逐行查询。
func MGetUserBrief(ctx context.Context, userIDs []int64) map[int64]*common.UserBrief {
	if len(userIDs) == 0 {
		return map[int64]*common.UserBrief{}
	}
	resp, err := userCli.MGetUserBrief(ctx, &user.MGetUserBriefReq{UserIDs: userIDs})
	if err != nil {
		// 商品列表不该因为查不到发布者信息就整个失败。
		logs.CtxWarn(ctx, "[MGetUserBrief] rpc failed, ids=%v, err=%v", userIDs, err)
		return map[int64]*common.UserBrief{}
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		logs.CtxWarn(ctx, "[MGetUserBrief] downstream error, ids=%v, err=%v", userIDs, err)
		return map[int64]*common.UserBrief{}
	}
	return resp.GetUsers()
}
