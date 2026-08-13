package main

import (
	"context"

	"campusmart/goods-service/core/handler"
	"campusmart/goods-service/core/util"
	"campusmart/goods-service/kitex_gen/common"
	"campusmart/goods-service/kitex_gen/goods"
)

// GoodsServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type GoodsServiceImpl struct{}

func (s *GoodsServiceImpl) PageGoods(ctx context.Context, req *goods.PageGoodsReq) (*goods.GoodsPageResp, error) {
	resp, err := handler.PageGoods(ctx, req)
	if resp == nil {
		resp = goods.NewGoodsPageResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) SearchGoods(ctx context.Context, req *goods.SearchGoodsReq) (*goods.GoodsPageResp, error) {
	resp, err := handler.SearchGoods(ctx, req)
	if resp == nil {
		resp = goods.NewGoodsPageResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) PosterGoods(ctx context.Context, req *goods.PosterGoodsReq) (*goods.GoodsPageResp, error) {
	resp, err := handler.PosterGoods(ctx, req)
	if resp == nil {
		resp = goods.NewGoodsPageResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) GetGoodsById(ctx context.Context, req *goods.GetGoodsReq) (*goods.GetGoodsResp, error) {
	resp, err := handler.GetGoodsById(ctx, req)
	if resp == nil {
		resp = goods.NewGetGoodsResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) AddGoods(ctx context.Context, req *goods.AddGoodsReq) (*goods.AddGoodsResp, error) {
	resp, err := handler.AddGoods(ctx, req)
	if resp == nil {
		resp = goods.NewAddGoodsResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) UpdateGoods(ctx context.Context, req *goods.UpdateGoodsReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.UpdateGoods(ctx, req)), nil
}

func (s *GoodsServiceImpl) DeleteGoods(ctx context.Context, req *goods.DeleteGoodsReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.DeleteGoods(ctx, req)), nil
}

func (s *GoodsServiceImpl) ToggleLike(ctx context.Context, req *goods.ToggleReq) (*goods.LikeResp, error) {
	resp, err := handler.ToggleLike(ctx, req)
	if resp == nil {
		resp = goods.NewLikeResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) LikeCount(ctx context.Context, req *goods.ToggleReq) (*goods.CountResp, error) {
	resp, err := handler.LikeCount(ctx, req)
	if resp == nil {
		resp = goods.NewCountResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) LikeCheck(ctx context.Context, req *goods.ToggleReq) (*goods.CheckResp, error) {
	resp, err := handler.LikeCheck(ctx, req)
	if resp == nil {
		resp = goods.NewCheckResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) ToggleCollection(ctx context.Context, req *goods.ToggleReq) (*goods.CollectionResp, error) {
	resp, err := handler.ToggleCollection(ctx, req)
	if resp == nil {
		resp = goods.NewCollectionResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) CollectionCount(ctx context.Context, req *goods.ToggleReq) (*goods.CountResp, error) {
	resp, err := handler.CollectionCount(ctx, req)
	if resp == nil {
		resp = goods.NewCountResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) CollectionCheck(ctx context.Context, req *goods.ToggleReq) (*goods.CheckResp, error) {
	resp, err := handler.CollectionCheck(ctx, req)
	if resp == nil {
		resp = goods.NewCheckResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) CollectionList(ctx context.Context, req *goods.PageGoodsReq) (*goods.GoodsPageResp, error) {
	resp, err := handler.CollectionList(ctx, req)
	if resp == nil {
		resp = goods.NewGoodsPageResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) UploadGoodsPicture(ctx context.Context, req *goods.UploadGoodsPictureReq) (*goods.UploadFileResp, error) {
	resp, err := handler.UploadGoodsPicture(ctx, req)
	if resp == nil {
		resp = goods.NewUploadFileResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) GetFile(ctx context.Context, req *goods.GetFileReq) (*goods.GetFileResp, error) {
	resp, err := handler.GetFile(ctx, req)
	if resp == nil {
		resp = goods.NewGetFileResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) GetGoodsForOrder(ctx context.Context, req *goods.GetGoodsForOrderReq) (*goods.GetGoodsForOrderResp, error) {
	resp, err := handler.GetGoodsForOrder(ctx, req)
	if resp == nil {
		resp = goods.NewGetGoodsForOrderResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsServiceImpl) MGetGoodsBrief(ctx context.Context, req *goods.MGetGoodsBriefReq) (*goods.MGetGoodsBriefResp, error) {
	resp, err := handler.MGetGoodsBrief(ctx, req)
	if resp == nil {
		resp = goods.NewMGetGoodsBriefResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}
