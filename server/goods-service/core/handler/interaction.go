package handler

import (
	"context"

	"campusmart/goods-service/core/service"
	"campusmart/goods-service/kitex_gen/goods"
)

func ToggleLike(ctx context.Context, req *goods.ToggleReq) (*goods.LikeResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := service.ToggleLike(ctx, userID, req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods.LikeResp{LikeInfo: result}, nil
}

func LikeCount(ctx context.Context, req *goods.ToggleReq) (*goods.CountResp, error) {
	count, err := service.LikeCount(ctx, req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods.CountResp{Count: count}, nil
}

func LikeCheck(ctx context.Context, req *goods.ToggleReq) (*goods.CheckResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	ok, err := service.LikeCheck(ctx, userID, req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods.CheckResp{Value: ok}, nil
}

func ToggleCollection(ctx context.Context, req *goods.ToggleReq) (*goods.CollectionResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := service.ToggleCollection(ctx, userID, req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods.CollectionResp{CollectionInfo: result}, nil
}

func CollectionCount(ctx context.Context, req *goods.ToggleReq) (*goods.CountResp, error) {
	count, err := service.CollectionCount(ctx, req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods.CountResp{Count: count}, nil
}

func CollectionCheck(ctx context.Context, req *goods.ToggleReq) (*goods.CheckResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	ok, err := service.CollectionCheck(ctx, userID, req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods.CheckResp{Value: ok}, nil
}

func CollectionList(ctx context.Context, req *goods.PageGoodsReq) (*goods.GoodsPageResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	current, size := normalizePage(req.GetCurrent(), req.GetSize())
	page, err := service.CollectionList(ctx, userID, current, size)
	if err != nil {
		return nil, err
	}
	return &goods.GoodsPageResp{Page: page}, nil
}
