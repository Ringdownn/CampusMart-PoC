package handler

import (
	"context"

	"campusmart/goods-service/core/constdef"
	"campusmart/goods-service/core/service"
	"campusmart/goods-service/kitex_gen/goods"
	"campusmart/pkg/metainfo"
	"campusmart/pkg/werror"
)

// currentUserID 读取由 BFF 注入的调用方身份。
func currentUserID(ctx context.Context) (int64, error) {
	userID, ok := metainfo.UserID(ctx)
	if !ok || userID <= 0 {
		return 0, werror.AppLoginAuth
	}
	return userID, nil
}

func normalizePage(current, size int64) (int64, int64) {
	if current <= 0 {
		current = constdef.DefaultCurrent
	}
	if size <= 0 {
		size = constdef.DefaultSize
	}
	return current, size
}

func PageGoods(ctx context.Context, req *goods.PageGoodsReq) (*goods.GoodsPageResp, error) {
	current, size := normalizePage(req.GetCurrent(), req.GetSize())
	page, err := service.PageGoods(ctx, service.PageQuery{Current: current, Size: size})
	if err != nil {
		return nil, err
	}
	return &goods.GoodsPageResp{Page: page}, nil
}

func SearchGoods(ctx context.Context, req *goods.SearchGoodsReq) (*goods.GoodsPageResp, error) {
	current, size := normalizePage(req.GetCurrent(), req.GetSize())
	page, err := service.SearchGoods(ctx, req.GetTitleKeyword(), current, size)
	if err != nil {
		return nil, err
	}
	return &goods.GoodsPageResp{Page: page}, nil
}

func PosterGoods(ctx context.Context, req *goods.PosterGoodsReq) (*goods.GoodsPageResp, error) {
	current, size := normalizePage(req.GetCurrent(), req.GetSize())
	page, err := service.PageGoods(ctx, service.PageQuery{
		Current:     current,
		Size:        size,
		PublisherID: req.GetPosterId(),
	})
	if err != nil {
		return nil, err
	}
	return &goods.GoodsPageResp{Page: page}, nil
}

func GetGoodsById(ctx context.Context, req *goods.GetGoodsReq) (*goods.GetGoodsResp, error) {
	vo, err := service.GetGoodsByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if vo == nil {
		return &goods.GetGoodsResp{Found: false}, nil
	}
	return &goods.GetGoodsResp{Goods: vo, Found: true}, nil
}

func AddGoods(ctx context.Context, req *goods.AddGoodsReq) (*goods.AddGoodsResp, error) {
	goodID, err := service.AddGoods(ctx, req.GetGoods())
	if err != nil {
		return nil, err
	}
	return &goods.AddGoodsResp{GoodID: goodID}, nil
}

func UpdateGoods(ctx context.Context, req *goods.UpdateGoodsReq) error {
	return service.UpdateGoods(ctx, req.GetGoods())
}

func DeleteGoods(ctx context.Context, req *goods.DeleteGoodsReq) error {
	return service.DeleteGoods(ctx, req.GetId())
}

func MGetGoodsBrief(ctx context.Context, req *goods.MGetGoodsBriefReq) (*goods.MGetGoodsBriefResp, error) {
	briefs, err := service.MGetGoodsBrief(ctx, req.GetGoodIDs())
	if err != nil {
		return nil, err
	}
	out := make(map[int64]*goods.GoodsBrief, len(briefs))
	for id, b := range briefs {
		out[id] = &goods.GoodsBrief{
			GoodID:        b.GoodID,
			Title:         b.Title,
			PictureURL:    b.PictureURL,
			PublishUserID: b.PublishUserID,
			Price:         b.Price,
		}
	}
	return &goods.MGetGoodsBriefResp{Goods: out}, nil
}

func GetGoodsForOrder(ctx context.Context, req *goods.GetGoodsForOrderReq) (*goods.GetGoodsForOrderResp, error) {
	g, err := service.GetGoodsForOrder(ctx, req.GetGoodID())
	if err != nil {
		return nil, err
	}
	return &goods.GetGoodsForOrderResp{
		GoodID:        g.GoodID,
		PublishUserID: g.PublishUserID,
		Price:         g.Price,
		Title:         g.Title,
		Found:         g.Found,
	}, nil
}
