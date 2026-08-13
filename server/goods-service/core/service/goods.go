package service

import (
	"context"

	"campusmart/goods-service/core/client"
	"campusmart/goods-service/core/rpc"
	"campusmart/goods-service/core/util"
	"campusmart/goods-service/kitex_gen/common"
	"campusmart/goods-service/kitex_gen/goods_storage"
	"campusmart/pkg/logs"
	pkgminio "campusmart/pkg/minio"
	"campusmart/pkg/werror"
)

// PageQuery 决定执行哪一种历史分页查询。
type PageQuery struct {
	Current         int64
	Size            int64
	TitleKeyword    string
	PublisherID     int64
	CollectorUserID int64
}

// PageGoods 先查存储层，再批量补上每行的发布者昵称和头像，
// 复现原先 goods/user/picture 三表 JOIN 的效果。
func PageGoods(ctx context.Context, q PageQuery) (*common.GoodsPage, error) {
	rows, total, err := rpc.PageGoods(ctx, &goods_storage.PageReq{
		Current:         q.Current,
		Size:            q.Size,
		TitleKeyword:    q.TitleKeyword,
		PublisherID:     q.PublisherID,
		CollectorUserID: q.CollectorUserID,
	})
	if err != nil {
		return nil, err
	}

	records := decorateRows(ctx, rows)
	return &common.GoodsPage{
		Records: records,
		Total:   total,
		Size:    q.Size,
		Current: q.Current,
		Pages:   util.TotalPages(total, q.Size),
	}, nil
}

// decorateRows 把存储层的行转成 GoodsVo，发布者信息用一次批量 RPC 解决。
func decorateRows(ctx context.Context, rows []*goods_storage.GoodsRow) []*common.GoodsVo {
	records := make([]*common.GoodsVo, 0, len(rows))
	if len(rows) == 0 {
		return records
	}

	publisherIDs := make([]int64, 0, len(rows))
	seen := make(map[int64]struct{}, len(rows))
	for _, r := range rows {
		id := r.GetGoods().GetPublishUserID()
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		publisherIDs = append(publisherIDs, id)
	}
	briefs := rpc.MGetUserBrief(ctx, publisherIDs)

	base := client.PublicBaseURL()
	for _, r := range rows {
		g := r.GetGoods()
		vo := &common.GoodsVo{
			GoodID:          g.GetGoodID(),
			PublishUserID:   g.GetPublishUserID(),
			Title:           g.GetTitle(),
			Appearance:      g.GetAppearance(),
			ItemDescription: g.GetItemDescription(),
			Price:           g.GetPrice(),
			PictureURL:      pkgminio.PublicURL(base, r.GetPictureURL()),
		}
		if b, ok := briefs[g.GetPublishUserID()]; ok && b != nil {
			vo.Nickname = b.GetNickname()
			vo.AvatarURL = b.GetAvatarURL()
		}
		records = append(records, vo)
	}
	return records
}

// SearchGoods 优先走搜索引擎，不可用时回落到按标题 SQL LIKE，
// 与原 GoodsController#searchGoodsByTitle 行为一致。
func SearchGoods(ctx context.Context, keyword string, current, size int64) (*common.GoodsPage, error) {
	docs, total, err := rpc.SearchGoods(ctx, keyword, current, size)
	if err == nil {
		base := client.PublicBaseURL()
		records := make([]*common.GoodsVo, 0, len(docs))
		for _, d := range docs {
			records = append(records, &common.GoodsVo{
				GoodID:          d.GetGoodID(),
				PublishUserID:   d.GetPublishUserID(),
				Title:           d.GetTitle(),
				Appearance:      d.GetAppearance(),
				ItemDescription: d.GetItemDescription(),
				Price:           d.GetPrice(),
				PictureURL:      pkgminio.PublicURL(base, d.GetPictureURL()),
				Nickname:        d.GetNickname(),
				AvatarURL:       pkgminio.PublicURL(base, d.GetAvatarURL()),
			})
		}
		if total == 0 {
			total = int64(len(records))
		}
		return &common.GoodsPage{
			Records: records,
			Total:   total,
			Size:    size,
			Current: current,
			Pages:   util.TotalPages(total, size),
		}, nil
	}

	logs.CtxWarn(ctx, "[SearchGoods] search engine unavailable, falling back to SQL LIKE, keyword=%s", keyword)
	return PageGoods(ctx, PageQuery{Current: current, Size: size, TitleKeyword: keyword})
}

// GetGoodsByID 在商品不存在时返回 (nil, nil)，
// 让调用方能像原接口那样返回 data 为 null。
func GetGoodsByID(ctx context.Context, goodID int64) (*common.GoodsVo, error) {
	goods, pictureObject, err := rpc.GetGoodsByID(ctx, goodID)
	if err != nil {
		return nil, err
	}
	if goods == nil {
		return nil, nil
	}
	return &common.GoodsVo{
		GoodID:          goods.GetGoodID(),
		PublishUserID:   goods.GetPublishUserID(),
		Title:           goods.GetTitle(),
		Appearance:      goods.GetAppearance(),
		ItemDescription: goods.GetItemDescription(),
		Price:           goods.GetPrice(),
		PictureURL:      pkgminio.PublicURL(client.PublicBaseURL(), pictureObject),
	}, nil
}

// AddGoods 落库后异步刷新搜索索引。
func AddGoods(ctx context.Context, g *common.Goods) (int64, error) {
	if g == nil {
		return 0, werror.ParamsError
	}
	goodID, err := rpc.CreateGoods(ctx, g)
	if err != nil {
		return 0, err
	}
	PublishIndexUpdate(ctx, goodID)
	return goodID, nil
}

func UpdateGoods(ctx context.Context, g *common.Goods) error {
	if g == nil || g.GetGoodID() == 0 {
		return werror.ParamsError
	}
	if err := rpc.UpdateGoods(ctx, g); err != nil {
		return err
	}
	PublishIndexUpdate(ctx, g.GetGoodID())
	return nil
}

// DeleteGoods 先删库再直接删索引（不走 MQ），保持原有的删除链路。
func DeleteGoods(ctx context.Context, goodID int64) error {
	if err := rpc.DeleteGoods(ctx, goodID); err != nil {
		return err
	}
	RemoveIndex(ctx, goodID)
	return nil
}

// GoodsForOrder 是 trade-service 下单时需要的商品投影。
type GoodsForOrder struct {
	GoodID        int64
	PublishUserID int64
	Price         int64
	Title         string
	Found         bool
}

// GoodsBrief 是 message-service 渲染最近会话时需要的精简投影，
// 替代原先的 `message JOIN goods JOIN picture` 查询。
type GoodsBrief struct {
	GoodID        int64
	Title         string
	PictureURL    string
	PublishUserID int64
	Price         int64
}

// MGetGoodsBrief 批量查商品标题和封面图。
func MGetGoodsBrief(ctx context.Context, goodIDs []int64) (map[int64]*GoodsBrief, error) {
	out := make(map[int64]*GoodsBrief, len(goodIDs))
	if len(goodIDs) == 0 {
		return out, nil
	}
	rows, err := rpc.MGetGoods(ctx, goodIDs)
	if err != nil {
		return nil, err
	}
	base := client.PublicBaseURL()
	for _, r := range rows {
		g := r.GetGoods()
		out[g.GetGoodID()] = &GoodsBrief{
			GoodID:        g.GetGoodID(),
			Title:         g.GetTitle(),
			PictureURL:    pkgminio.PublicURL(base, r.GetPictureURL()),
			PublishUserID: g.GetPublishUserID(),
			Price:         g.GetPrice(),
		}
	}
	return out, nil
}

// GetGoodsForOrder 替代分库前 trade-service 对 goods 表做的
// SELECT ... FOR UPDATE。
func GetGoodsForOrder(ctx context.Context, goodID int64) (*GoodsForOrder, error) {
	goods, _, err := rpc.GetGoodsByID(ctx, goodID)
	if err != nil {
		return nil, err
	}
	if goods == nil {
		return &GoodsForOrder{Found: false}, nil
	}
	return &GoodsForOrder{
		GoodID:        goods.GetGoodID(),
		PublishUserID: goods.GetPublishUserID(),
		Price:         goods.GetPrice(),
		Title:         goods.GetTitle(),
		Found:         true,
	}, nil
}
