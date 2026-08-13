package rpc

import (
	"context"

	"campusmart/goods-service/kitex_gen/common"
	"campusmart/goods-service/kitex_gen/goods_storage"
	"campusmart/goods-service/kitex_gen/goods_storage/goodsstorageservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
)

var goodsStorageCli goodsstorageservice.Client

func MustInitGoodsStorage() {
	opts, err := bootstrap.NewClientOptions("goods-storage", config.Env("GOODS_STORAGE_ADDR", ""))
	if err != nil {
		panic("init goods-storage client failed: " + err.Error())
	}
	cli, err := goodsstorageservice.NewClient("goods-storage", opts...)
	if err != nil {
		panic("init goods-storage client failed: " + err.Error())
	}
	goodsStorageCli = cli
	logs.Info("[goods-service] goods-storage client ready")
}

func PageGoods(ctx context.Context, req *goods_storage.PageReq) ([]*goods_storage.GoodsRow, int64, error) {
	resp, err := goodsStorageCli.PageGoods(ctx, req)
	if err != nil {
		logs.CtxError(ctx, "[PageGoods] rpc failed, req=%+v, err=%v", req, err)
		return nil, 0, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, 0, err
	}
	return resp.GetRecords(), resp.GetTotal(), nil
}

// GetGoodsByID 在商品不存在时返回 (nil, "", nil)。
func GetGoodsByID(ctx context.Context, goodID int64) (*common.Goods, string, error) {
	resp, err := goodsStorageCli.GetByID(ctx, &goods_storage.GetByIDReq{GoodID: goodID})
	if err != nil {
		logs.CtxError(ctx, "[GetGoodsByID] rpc failed, goodID=%d, err=%v", goodID, err)
		return nil, "", err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, "", err
	}
	if !resp.GetFound() {
		return nil, "", nil
	}
	return resp.GetGoods(), resp.GetPictureURL(), nil
}

func MGetGoods(ctx context.Context, goodIDs []int64) ([]*goods_storage.GoodsRow, error) {
	if len(goodIDs) == 0 {
		return nil, nil
	}
	resp, err := goodsStorageCli.MGet(ctx, &goods_storage.MGetReq{GoodIDs: goodIDs})
	if err != nil {
		logs.CtxError(ctx, "[MGetGoods] rpc failed, ids=%v, err=%v", goodIDs, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetRecords(), nil
}

func CreateGoods(ctx context.Context, g *common.Goods) (int64, error) {
	resp, err := goodsStorageCli.Create(ctx, &goods_storage.CreateGoodsReq{Goods: g})
	if err != nil {
		logs.CtxError(ctx, "[CreateGoods] rpc failed, err=%v", err)
		return 0, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return 0, err
	}
	return resp.GetGoodID(), nil
}

func UpdateGoods(ctx context.Context, g *common.Goods) error {
	resp, err := goodsStorageCli.Update(ctx, &goods_storage.UpdateGoodsReq{Goods: g})
	if err != nil {
		logs.CtxError(ctx, "[UpdateGoods] rpc failed, goodID=%d, err=%v", g.GetGoodID(), err)
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}

func DeleteGoods(ctx context.Context, goodID int64) error {
	resp, err := goodsStorageCli.Delete(ctx, &goods_storage.DeleteGoodsReq{GoodID: goodID})
	if err != nil {
		logs.CtxError(ctx, "[DeleteGoods] rpc failed, goodID=%d, err=%v", goodID, err)
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}

func ReplacePicture(ctx context.Context, goodID, userID int64, pictureURL string) error {
	resp, err := goodsStorageCli.ReplacePicture(ctx, &goods_storage.PictureReq{
		GoodID:     goodID,
		UserID:     userID,
		PictureURL: pictureURL,
	})
	if err != nil {
		logs.CtxError(ctx, "[ReplacePicture] rpc failed, goodID=%d, err=%v", goodID, err)
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}

func GetPicture(ctx context.Context, goodID int64) (string, error) {
	resp, err := goodsStorageCli.GetPicture(ctx, &goods_storage.GetPictureReq{GoodID: goodID})
	if err != nil {
		logs.CtxError(ctx, "[GetPicture] rpc failed, goodID=%d, err=%v", goodID, err)
		return "", err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return "", err
	}
	return resp.GetPictureURL(), nil
}

func ToggleLike(ctx context.Context, userID, goodID int64) (bool, int32, error) {
	resp, err := goodsStorageCli.ToggleLike(ctx, &goods_storage.ToggleLikeReq{UserID: userID, GoodID: goodID})
	if err != nil {
		logs.CtxError(ctx, "[ToggleLike] rpc failed, userID=%d, goodID=%d, err=%v", userID, goodID, err)
		return false, 0, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return false, 0, err
	}
	return resp.GetIsLiked(), resp.GetLikeCount(), nil
}

func CountLike(ctx context.Context, goodID int64) (int32, error) {
	resp, err := goodsStorageCli.CountLike(ctx, &goods_storage.CountLikeReq{GoodID: goodID})
	if err != nil {
		logs.CtxError(ctx, "[CountLike] rpc failed, goodID=%d, err=%v", goodID, err)
		return 0, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return 0, err
	}
	return resp.GetCount(), nil
}

func CheckLike(ctx context.Context, userID, goodID int64) (bool, error) {
	resp, err := goodsStorageCli.CheckLike(ctx, &goods_storage.CheckLikeReq{UserID: userID, GoodID: goodID})
	if err != nil {
		logs.CtxError(ctx, "[CheckLike] rpc failed, userID=%d, goodID=%d, err=%v", userID, goodID, err)
		return false, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return false, err
	}
	return resp.GetValue(), nil
}

func ToggleCollection(ctx context.Context, userID, goodID int64) (bool, int32, error) {
	resp, err := goodsStorageCli.ToggleCollection(ctx, &goods_storage.ToggleCollectionReq{UserID: userID, GoodID: goodID})
	if err != nil {
		logs.CtxError(ctx, "[ToggleCollection] rpc failed, userID=%d, goodID=%d, err=%v", userID, goodID, err)
		return false, 0, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return false, 0, err
	}
	return resp.GetIsCollected(), resp.GetCollectionCount(), nil
}

func CountCollection(ctx context.Context, goodID int64) (int32, error) {
	resp, err := goodsStorageCli.CountCollection(ctx, &goods_storage.CountLikeReq{GoodID: goodID})
	if err != nil {
		logs.CtxError(ctx, "[CountCollection] rpc failed, goodID=%d, err=%v", goodID, err)
		return 0, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return 0, err
	}
	return resp.GetCount(), nil
}

func CheckCollection(ctx context.Context, userID, goodID int64) (bool, error) {
	resp, err := goodsStorageCli.CheckCollection(ctx, &goods_storage.CheckLikeReq{UserID: userID, GoodID: goodID})
	if err != nil {
		logs.CtxError(ctx, "[CheckCollection] rpc failed, userID=%d, goodID=%d, err=%v", userID, goodID, err)
		return false, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return false, err
	}
	return resp.GetValue(), nil
}
