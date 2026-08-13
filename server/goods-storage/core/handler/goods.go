package handler

import (
	"context"

	"campusmart/goods-storage/core/model"
	"campusmart/goods-storage/core/service"
	"campusmart/goods-storage/kitex_gen/goods_storage"
	"campusmart/pkg/logs"
)

func toRow(m *model.GoodsWithPicture) *goods_storage.GoodsRow {
	if m == nil {
		return nil
	}
	return &goods_storage.GoodsRow{
		Goods:      m.Goods.ToThrift(),
		PictureURL: m.PictureURL,
	}
}

func PageGoods(ctx context.Context, req *goods_storage.PageReq) (*goods_storage.PageResp, error) {
	rows, total, err := service.PageGoods(ctx, service.PageQuery{
		Current:         req.GetCurrent(),
		Size:            req.GetSize(),
		TitleKeyword:    req.GetTitleKeyword(),
		PublisherID:     req.GetPublisherID(),
		CollectorUserID: req.GetCollectorUserID(),
	})
	if err != nil {
		return nil, err
	}
	records := make([]*goods_storage.GoodsRow, 0, len(rows))
	for _, r := range rows {
		records = append(records, toRow(r))
	}
	return &goods_storage.PageResp{Records: records, Total: total}, nil
}

func GetByID(ctx context.Context, req *goods_storage.GetByIDReq) (*goods_storage.GetByIDResp, error) {
	row, err := service.GetByID(ctx, req.GetGoodID())
	if err != nil {
		return nil, err
	}
	if row == nil {
		return &goods_storage.GetByIDResp{Found: false}, nil
	}
	return &goods_storage.GetByIDResp{
		Goods:      row.Goods.ToThrift(),
		PictureURL: row.PictureURL,
		Found:      true,
	}, nil
}

func Create(ctx context.Context, req *goods_storage.CreateGoodsReq) (*goods_storage.CreateGoodsResp, error) {
	m := model.GoodsFromThrift(req.GetGoods())
	if err := service.Create(ctx, m); err != nil {
		return nil, err
	}
	logs.CtxInfo(ctx, "[Create] goods created, goodID=%d", m.GoodID)
	return &goods_storage.CreateGoodsResp{GoodID: m.GoodID}, nil
}

func Update(ctx context.Context, req *goods_storage.UpdateGoodsReq) error {
	return service.Update(ctx, model.GoodsFromThrift(req.GetGoods()))
}

func Delete(ctx context.Context, req *goods_storage.DeleteGoodsReq) error {
	return service.Delete(ctx, req.GetGoodID())
}

func MGet(ctx context.Context, req *goods_storage.MGetReq) (*goods_storage.MGetResp, error) {
	rows, err := service.MGet(ctx, req.GetGoodIDs())
	if err != nil {
		return nil, err
	}
	records := make([]*goods_storage.GoodsRow, 0, len(rows))
	for _, r := range rows {
		records = append(records, toRow(r))
	}
	return &goods_storage.MGetResp{Records: records}, nil
}
