package handler

import (
	"context"

	"campusmart/goods-storage/core/service"
	"campusmart/goods-storage/kitex_gen/goods_storage"
)

func ToggleLike(ctx context.Context, req *goods_storage.ToggleLikeReq) (*goods_storage.ToggleLikeResp, error) {
	isLiked, count, err := service.ToggleLike(ctx, req.GetUserID(), req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods_storage.ToggleLikeResp{IsLiked: isLiked, LikeCount: count}, nil
}

func CountLike(ctx context.Context, req *goods_storage.CountLikeReq) (*goods_storage.CountResp, error) {
	count, err := service.CountLike(ctx, req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods_storage.CountResp{Count: count}, nil
}

func CheckLike(ctx context.Context, req *goods_storage.CheckLikeReq) (*goods_storage.CheckResp, error) {
	ok, err := service.CheckLike(ctx, req.GetUserID(), req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods_storage.CheckResp{Value: ok}, nil
}

func ToggleCollection(ctx context.Context, req *goods_storage.ToggleCollectionReq) (*goods_storage.ToggleCollectionResp, error) {
	isCollected, count, err := service.ToggleCollection(ctx, req.GetUserID(), req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods_storage.ToggleCollectionResp{IsCollected: isCollected, CollectionCount: count}, nil
}

func CountCollection(ctx context.Context, req *goods_storage.CountLikeReq) (*goods_storage.CountResp, error) {
	count, err := service.CountCollection(ctx, req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods_storage.CountResp{Count: count}, nil
}

func CheckCollection(ctx context.Context, req *goods_storage.CheckLikeReq) (*goods_storage.CheckResp, error) {
	ok, err := service.CheckCollection(ctx, req.GetUserID(), req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods_storage.CheckResp{Value: ok}, nil
}
