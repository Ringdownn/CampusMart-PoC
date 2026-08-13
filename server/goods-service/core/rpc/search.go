package rpc

import (
	"context"

	"campusmart/goods-service/core/constdef"
	"campusmart/goods-service/core/util"
	"campusmart/goods-service/kitex_gen/search"
	"campusmart/goods-service/kitex_gen/search/searchservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
)

var searchCli searchservice.Client

func MustInitSearchService() {
	opts, err := bootstrap.NewClientOptions("search-service", config.Env("SEARCH_SERVICE_ADDR", ""))
	if err != nil {
		panic("init search-service client failed: " + err.Error())
	}
	cli, err := searchservice.NewClient("search-service", opts...)
	if err != nil {
		panic("init search-service client failed: " + err.Error())
	}
	searchCli = cli
	logs.Info("[goods-service] search-service client ready")
}

// SearchGoods 查搜索引擎。返回错误时调用方会回落到 SQL LIKE，
// 保持原 GoodsController#search 的行为。
func SearchGoods(ctx context.Context, keyword string, current, size int64) ([]*search.SearchGoodsDoc, int64, error) {
	resp, err := searchCli.Query(ctx, &search.QueryReq{
		Database: constdef.SearchDatabase,
		Query:    keyword,
		Page:     current,
		Limit:    size,
	})
	if err != nil {
		logs.CtxWarn(ctx, "[SearchGoods] rpc failed, keyword=%s, err=%v", keyword, err)
		return nil, 0, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		logs.CtxWarn(ctx, "[SearchGoods] downstream error, keyword=%s, err=%v", keyword, err)
		return nil, 0, err
	}
	return resp.GetDocuments(), resp.GetTotal(), nil
}

// RemoveIndex 从索引里删掉商品文档。失败只记日志不向上抛，
// 清索引不能阻塞删除操作。
func RemoveIndex(ctx context.Context, goodID int64) error {
	resp, err := searchCli.RemoveIndex(ctx, &search.RemoveIndexReq{
		Database:   constdef.SearchDatabase,
		Collection: constdef.SearchCollection,
		Id:         util.SearchIndexID(goodID),
	})
	if err != nil {
		logs.CtxWarn(ctx, "[RemoveIndex] rpc failed, goodID=%d, err=%v", goodID, err)
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}
