package rpc

import (
	"context"

	"campusmart/message-service/kitex_gen/common"
	"campusmart/message-service/kitex_gen/goods"
	"campusmart/message-service/kitex_gen/goods/goodsservice"
	"campusmart/message-service/kitex_gen/user"
	"campusmart/message-service/kitex_gen/user/userservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
)

var (
	userCli  userservice.Client
	goodsCli goodsservice.Client
)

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
	logs.Info("[message-service] user-service client ready")
}

func MustInitGoodsService() {
	opts, err := bootstrap.NewClientOptions("goods-service", config.Env("GOODS_SERVICE_ADDR", ""))
	if err != nil {
		panic("init goods-service client failed: " + err.Error())
	}
	cli, err := goodsservice.NewClient("goods-service", opts...)
	if err != nil {
		panic("init goods-service client failed: " + err.Error())
	}
	goodsCli = cli
	logs.Info("[message-service] goods-service client ready")
}

// MGetUserBrief 替代原查询里 `message JOIN user` 的部分。
// 查不到时降级成空昵称，而不是让整个请求失败。
func MGetUserBrief(ctx context.Context, userIDs []int64) map[int64]*common.UserBrief {
	if len(userIDs) == 0 {
		return map[int64]*common.UserBrief{}
	}
	resp, err := userCli.MGetUserBrief(ctx, &user.MGetUserBriefReq{UserIDs: userIDs})
	if err != nil {
		logs.CtxWarn(ctx, "[MGetUserBrief] rpc failed, ids=%v, err=%v", userIDs, err)
		return map[int64]*common.UserBrief{}
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		logs.CtxWarn(ctx, "[MGetUserBrief] downstream error, ids=%v, err=%v", userIDs, err)
		return map[int64]*common.UserBrief{}
	}
	return resp.GetUsers()
}

// MGetGoodsBrief 替代最近会话里 `JOIN goods LEFT JOIN picture` 的部分。
func MGetGoodsBrief(ctx context.Context, goodIDs []int64) map[int64]*goods.GoodsBrief {
	if len(goodIDs) == 0 {
		return map[int64]*goods.GoodsBrief{}
	}
	resp, err := goodsCli.MGetGoodsBrief(ctx, &goods.MGetGoodsBriefReq{GoodIDs: goodIDs})
	if err != nil {
		logs.CtxWarn(ctx, "[MGetGoodsBrief] rpc failed, ids=%v, err=%v", goodIDs, err)
		return map[int64]*goods.GoodsBrief{}
	}
	if resp.GetBase() != nil && resp.GetBase().StatusCode != 200 {
		logs.CtxWarn(ctx, "[MGetGoodsBrief] downstream error, ids=%v, code=%d", goodIDs, resp.GetBase().StatusCode)
		return map[int64]*goods.GoodsBrief{}
	}
	return resp.GetGoods()
}
