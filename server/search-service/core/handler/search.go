package handler

import (
	"context"

	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
	"campusmart/search-service/core/constdef"
	"campusmart/search-service/core/convert"
	"campusmart/search-service/core/searcher/model"
	"campusmart/search-service/core/service"
	"campusmart/search-service/kitex_gen/search"
)

// svc 持有基于引擎的各个 service，在启动时装配一次。
var svc *service.Services

// Init 注入已初始化的 service 容器。
func Init(s *service.Services) {
	svc = s
}

func database(name string) string {
	if name == "" {
		return constdef.DefaultDatabase
	}
	return name
}

func Query(ctx context.Context, req *search.QueryReq) (*search.QueryResp, error) {
	page, limit := req.GetPage(), req.GetLimit()
	if page <= 0 {
		page = constdef.DefaultPage
	}
	if limit <= 0 {
		limit = constdef.DefaultLimit
	}

	result, err := svc.Base.Query(&model.SearchRequest{
		Query:    req.GetQuery(),
		Page:     int(page),
		Limit:    int(limit),
		Database: database(req.GetDatabase()),
	})
	if err != nil {
		logs.CtxError(ctx, "[Query] search failed, query=%s, err=%v", req.GetQuery(), err)
		return nil, werror.ServiceError.WithCustomMessage(err.Error())
	}

	documents := make([]*search.SearchGoodsDoc, 0, len(result.Documents))
	for i := range result.Documents {
		if doc := convert.FromDocumentMap(result.Documents[i].Document); doc != nil {
			documents = append(documents, doc)
		}
	}
	return &search.QueryResp{
		Documents: documents,
		Total:     int64(result.Total),
		PageCount: int64(result.PageCount),
	}, nil
}

func AddIndex(ctx context.Context, req *search.AddIndexReq) error {
	doc := convert.ToIndexDoc(req.GetDoc())
	if doc == nil {
		return werror.ParamsError.WithCustomMessage("empty doc")
	}
	if err := svc.Index.AddIndex(database(req.GetDatabase()), doc); err != nil {
		logs.CtxError(ctx, "[AddIndex] failed, id=%d, err=%v", doc.Id, err)
		return werror.ServiceError.WithCustomMessage(err.Error())
	}
	return nil
}

func BatchAddIndex(ctx context.Context, req *search.BatchAddIndexReq) error {
	docs := make([]*model.IndexDoc, 0, len(req.GetDocs()))
	for _, d := range req.GetDocs() {
		if doc := convert.ToIndexDoc(d); doc != nil {
			docs = append(docs, doc)
		}
	}
	if len(docs) == 0 {
		return werror.ParamsError.WithCustomMessage("empty docs")
	}
	if err := svc.Index.BatchAddIndex(database(req.GetDatabase()), docs); err != nil {
		logs.CtxError(ctx, "[BatchAddIndex] failed, count=%d, err=%v", len(docs), err)
		return werror.ServiceError.WithCustomMessage(err.Error())
	}
	return nil
}

func RemoveIndex(ctx context.Context, req *search.RemoveIndexReq) error {
	err := svc.Index.RemoveIndex(database(req.GetDatabase()), &model.RemoveIndexModel{
		Id: uint32(req.GetId()),
	})
	if err != nil {
		logs.CtxError(ctx, "[RemoveIndex] failed, id=%d, err=%v", req.GetId(), err)
		return werror.ServiceError.WithCustomMessage(err.Error())
	}
	return nil
}
