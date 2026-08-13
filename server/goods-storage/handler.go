package main

import (
	"context"

	"campusmart/goods-storage/core/handler"
	"campusmart/goods-storage/core/util"
	"campusmart/goods-storage/kitex_gen/common"
	"campusmart/goods-storage/kitex_gen/goods_storage"
)

// GoodsStorageServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type GoodsStorageServiceImpl struct{}

func (s *GoodsStorageServiceImpl) PageGoods(ctx context.Context, req *goods_storage.PageReq) (*goods_storage.PageResp, error) {
	resp, err := handler.PageGoods(ctx, req)
	if resp == nil {
		resp = goods_storage.NewPageResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsStorageServiceImpl) GetByID(ctx context.Context, req *goods_storage.GetByIDReq) (*goods_storage.GetByIDResp, error) {
	resp, err := handler.GetByID(ctx, req)
	if resp == nil {
		resp = goods_storage.NewGetByIDResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsStorageServiceImpl) Create(ctx context.Context, req *goods_storage.CreateGoodsReq) (*goods_storage.CreateGoodsResp, error) {
	resp, err := handler.Create(ctx, req)
	if resp == nil {
		resp = goods_storage.NewCreateGoodsResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsStorageServiceImpl) Update(ctx context.Context, req *goods_storage.UpdateGoodsReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.Update(ctx, req)), nil
}

func (s *GoodsStorageServiceImpl) Delete(ctx context.Context, req *goods_storage.DeleteGoodsReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.Delete(ctx, req)), nil
}

func (s *GoodsStorageServiceImpl) ReplacePicture(ctx context.Context, req *goods_storage.PictureReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.ReplacePicture(ctx, req)), nil
}

func (s *GoodsStorageServiceImpl) GetPicture(ctx context.Context, req *goods_storage.GetPictureReq) (*goods_storage.GetPictureResp, error) {
	resp, err := handler.GetPicture(ctx, req)
	if resp == nil {
		resp = goods_storage.NewGetPictureResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsStorageServiceImpl) ToggleLike(ctx context.Context, req *goods_storage.ToggleLikeReq) (*goods_storage.ToggleLikeResp, error) {
	resp, err := handler.ToggleLike(ctx, req)
	if resp == nil {
		resp = goods_storage.NewToggleLikeResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsStorageServiceImpl) CountLike(ctx context.Context, req *goods_storage.CountLikeReq) (*goods_storage.CountResp, error) {
	resp, err := handler.CountLike(ctx, req)
	if resp == nil {
		resp = goods_storage.NewCountResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsStorageServiceImpl) CheckLike(ctx context.Context, req *goods_storage.CheckLikeReq) (*goods_storage.CheckResp, error) {
	resp, err := handler.CheckLike(ctx, req)
	if resp == nil {
		resp = goods_storage.NewCheckResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsStorageServiceImpl) ToggleCollection(ctx context.Context, req *goods_storage.ToggleCollectionReq) (*goods_storage.ToggleCollectionResp, error) {
	resp, err := handler.ToggleCollection(ctx, req)
	if resp == nil {
		resp = goods_storage.NewToggleCollectionResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsStorageServiceImpl) CountCollection(ctx context.Context, req *goods_storage.CountLikeReq) (*goods_storage.CountResp, error) {
	resp, err := handler.CountCollection(ctx, req)
	if resp == nil {
		resp = goods_storage.NewCountResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsStorageServiceImpl) CheckCollection(ctx context.Context, req *goods_storage.CheckLikeReq) (*goods_storage.CheckResp, error) {
	resp, err := handler.CheckCollection(ctx, req)
	if resp == nil {
		resp = goods_storage.NewCheckResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *GoodsStorageServiceImpl) MGet(ctx context.Context, req *goods_storage.MGetReq) (*goods_storage.MGetResp, error) {
	resp, err := handler.MGet(ctx, req)
	if resp == nil {
		resp = goods_storage.NewMGetResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}
