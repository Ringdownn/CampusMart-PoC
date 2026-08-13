package service

import (
	"context"

	"campusmart/goods-service/core/rpc"
	"campusmart/goods-service/kitex_gen/common"
	"campusmart/pkg/werror"
)

// ToggleLike 翻转当前用户的点赞状态并返回最新计数。
func ToggleLike(ctx context.Context, userID, goodID int64) (*common.LikeResultVo, error) {
	isLiked, count, err := rpc.ToggleLike(ctx, userID, goodID)
	if err != nil {
		return nil, err
	}
	return &common.LikeResultVo{Success: true, LikeCount: count, IsLiked: isLiked}, nil
}

func LikeCount(ctx context.Context, goodID int64) (int32, error) {
	return rpc.CountLike(ctx, goodID)
}

func LikeCheck(ctx context.Context, userID, goodID int64) (bool, error) {
	return rpc.CheckLike(ctx, userID, goodID)
}

// ToggleCollection 翻转收藏状态并返回最新计数。
func ToggleCollection(ctx context.Context, userID, goodID int64) (*common.CollectionResultVo, error) {
	isCollected, count, err := rpc.ToggleCollection(ctx, userID, goodID)
	if err != nil {
		return nil, err
	}
	return &common.CollectionResultVo{Success: true, CollectionCount: count, IsCollected: isCollected}, nil
}

func CollectionCount(ctx context.Context, goodID int64) (int32, error) {
	return rpc.CountCollection(ctx, goodID)
}

func CollectionCheck(ctx context.Context, userID, goodID int64) (bool, error) {
	return rpc.CheckCollection(ctx, userID, goodID)
}

// CollectionList 分页返回用户收藏的商品。
func CollectionList(ctx context.Context, userID, current, size int64) (*common.GoodsPage, error) {
	if userID <= 0 {
		return nil, werror.AppLoginAuth
	}
	return PageGoods(ctx, PageQuery{Current: current, Size: size, CollectorUserID: userID})
}
