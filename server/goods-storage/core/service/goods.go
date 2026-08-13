package service

import (
	"context"
	"errors"

	"campusmart/goods-storage/core/client"
	"campusmart/goods-storage/core/model"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"

	"gorm.io/gorm"
)

// goodsWithPictureSelect 复刻原 GoodsMapper.xml 的查询列，
// 去掉了 user 相关列——那部分现在由业务层通过 RPC 补齐。
const goodsWithPictureSelect = `g.goodID, g.publishUserID, g.title, g.appearance,
	g.itemDescription, g.price, g.publishTime, p.pictureURL`

type PageQuery struct {
	Current         int64
	Size            int64
	TitleKeyword    string
	PublisherID     int64
	CollectorUserID int64
}

func (q PageQuery) offset() int {
	if q.Current <= 1 {
		return 0
	}
	return int((q.Current - 1) * q.Size)
}

func (q PageQuery) limit() int {
	if q.Size <= 0 {
		return 10
	}
	return int(q.Size)
}

// baseQuery 构造 goods LEFT JOIN picture 的公共查询，
// 查用户收藏列表时额外 JOIN goods_collection。
func baseQuery(ctx context.Context, q PageQuery) *gorm.DB {
	db := client.DB().WithContext(ctx).
		Table("goods AS g").
		Joins("LEFT JOIN picture AS p ON p.goodID = g.goodID")

	if q.CollectorUserID > 0 {
		db = db.Joins("INNER JOIN goods_collection AS gc ON gc.goodID = g.goodID").
			Where("gc.userID = ?", q.CollectorUserID)
	}
	if q.TitleKeyword != "" {
		db = db.Where("g.title LIKE ?", "%"+q.TitleKeyword+"%")
	}
	if q.PublisherID > 0 {
		db = db.Where("g.publishUserID = ?", q.PublisherID)
	}
	return db
}

// PageGoods 返回一页商品以及总行数。
func PageGoods(ctx context.Context, q PageQuery) ([]*model.GoodsWithPicture, int64, error) {
	var total int64
	if err := baseQuery(ctx, q).Distinct("g.goodID").Count(&total).Error; err != nil {
		logs.CtxError(ctx, "[PageGoods] count failed, q=%+v, err=%v", q, err)
		return nil, 0, werror.DataError.WithCustomMessage(err.Error())
	}

	orderBy := "g.publishTime DESC"
	if q.CollectorUserID > 0 {
		orderBy = "gc.collectionTime DESC"
	}

	var rows []*model.GoodsWithPicture
	err := baseQuery(ctx, q).
		Select(goodsWithPictureSelect).
		Group("g.goodID").
		Order(orderBy).
		Offset(q.offset()).
		Limit(q.limit()).
		Find(&rows).Error
	if err != nil {
		logs.CtxError(ctx, "[PageGoods] query failed, q=%+v, err=%v", q, err)
		return nil, 0, werror.DataError.WithCustomMessage(err.Error())
	}
	return rows, total, nil
}

// GetByID 在商品不存在时返回 (nil, nil)。
func GetByID(ctx context.Context, goodID int64) (*model.GoodsWithPicture, error) {
	var row model.GoodsWithPicture
	err := client.DB().WithContext(ctx).
		Table("goods AS g").
		Joins("LEFT JOIN picture AS p ON p.goodID = g.goodID").
		Select(goodsWithPictureSelect).
		Where("g.goodID = ?", goodID).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		logs.CtxError(ctx, "[GetByID] query failed, goodID=%d, err=%v", goodID, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return &row, nil
}

func MGet(ctx context.Context, goodIDs []int64) ([]*model.GoodsWithPicture, error) {
	if len(goodIDs) == 0 {
		return nil, nil
	}
	var rows []*model.GoodsWithPicture
	err := client.DB().WithContext(ctx).
		Table("goods AS g").
		Joins("LEFT JOIN picture AS p ON p.goodID = g.goodID").
		Select(goodsWithPictureSelect).
		Where("g.goodID IN ?", goodIDs).
		Group("g.goodID").
		Find(&rows).Error
	if err != nil {
		logs.CtxError(ctx, "[MGet] query failed, ids=%v, err=%v", goodIDs, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return rows, nil
}

// Create 插入商品行，并把生成的 ID 回写到 g。
func Create(ctx context.Context, g *model.Goods) error {
	if g == nil {
		return werror.ParamsError
	}
	g.GoodID = 0
	if err := client.DB().WithContext(ctx).Create(g).Error; err != nil {
		logs.CtxError(ctx, "[Create] insert failed, err=%v", err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}

func Update(ctx context.Context, g *model.Goods) error {
	if g == nil || g.GoodID == 0 {
		return werror.ParamsError
	}
	cols := g.UpdateColumns()
	if len(cols) == 0 {
		return nil
	}
	err := client.DB().WithContext(ctx).Model(&model.Goods{}).Where("goodID = ?", g.GoodID).Updates(cols).Error
	if err != nil {
		logs.CtxError(ctx, "[Update] update failed, goodID=%d, err=%v", g.GoodID, err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}

func Delete(ctx context.Context, goodID int64) error {
	if err := client.DB().WithContext(ctx).Where("goodID = ?", goodID).Delete(&model.Goods{}).Error; err != nil {
		logs.CtxError(ctx, "[Delete] delete failed, goodID=%d, err=%v", goodID, err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}
