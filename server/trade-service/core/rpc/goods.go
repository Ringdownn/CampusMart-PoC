package rpc

import (
	"context"

	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
	"campusmart/trade-service/kitex_gen/goods"
	"campusmart/trade-service/kitex_gen/goods/goodsservice"
)

var goodsCli goodsservice.Client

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
	logs.Info("[trade-service] goods-service client ready")
}

// GoodsForOrder 携带下单所需的卖家和价格信息。
type GoodsForOrder struct {
	GoodID        int64
	PublishUserID int64
	Price         int64
	Title         string
	Found         bool
}

// GetGoodsForOrder 替代原先跨库对 goods 表做的 SELECT ... FOR UPDATE。
// 商品行已不在交易库里，所以"同一商品不能有重复活跃订单"这个约束
// 改由 trade-storage 保证，而不是在这里加行锁。
func GetGoodsForOrder(ctx context.Context, goodID int64) (*GoodsForOrder, error) {
	resp, err := goodsCli.GetGoodsForOrder(ctx, &goods.GetGoodsForOrderReq{GoodID: goodID})
	if err != nil {
		logs.CtxError(ctx, "[GetGoodsForOrder] rpc failed, goodID=%d, err=%v", goodID, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return &GoodsForOrder{
		GoodID:        resp.GetGoodID(),
		PublishUserID: resp.GetPublishUserID(),
		Price:         resp.GetPrice(),
		Title:         resp.GetTitle(),
		Found:         resp.GetFound(),
	}, nil
}
