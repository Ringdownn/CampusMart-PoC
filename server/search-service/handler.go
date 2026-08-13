package main

import (
	"context"

	"campusmart/search-service/core/handler"
	"campusmart/search-service/core/util"
	"campusmart/search-service/kitex_gen/common"
	"campusmart/search-service/kitex_gen/search"
)

// SearchServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type SearchServiceImpl struct{}

func (s *SearchServiceImpl) Query(ctx context.Context, req *search.QueryReq) (*search.QueryResp, error) {
	resp, err := handler.Query(ctx, req)
	if resp == nil {
		resp = search.NewQueryResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *SearchServiceImpl) AddIndex(ctx context.Context, req *search.AddIndexReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.AddIndex(ctx, req)), nil
}

func (s *SearchServiceImpl) BatchAddIndex(ctx context.Context, req *search.BatchAddIndexReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.BatchAddIndex(ctx, req)), nil
}

func (s *SearchServiceImpl) RemoveIndex(ctx context.Context, req *search.RemoveIndexReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.RemoveIndex(ctx, req)), nil
}
