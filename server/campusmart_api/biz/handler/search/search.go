// Package search 提供 /api/** 搜索路由，这些路由原先由 gin 版 search-engine 直接承载。
package search

import (
	"context"

	"campusmart/campusmart_api/biz/rpc"
	"campusmart/campusmart_api/kitex_gen/search"
	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

const defaultDatabase = "campusmart"

// engineResult 复刻 gin 版 search-engine 的响应结构，
// 让 /api/query 的现有调用方解析逻辑不用改。
type engineResult struct {
	Total     int64                    `json:"total"`
	PageCount int64                    `json:"pageCount"`
	Page      int64                    `json:"page"`
	Limit     int64                    `json:"limit"`
	Documents []*search.SearchGoodsDoc `json:"documents"`
}

type engineEnvelope struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func engineOK(ctx *app.RequestContext, data interface{}) {
	ctx.JSON(consts.StatusOK, engineEnvelope{Code: 200, Message: "success", Data: data})
}

func engineFail(ctx *app.RequestContext, msg string) {
	ctx.JSON(consts.StatusOK, engineEnvelope{Code: 500, Message: msg, Data: nil})
}

func database(ctx *app.RequestContext) string {
	if db := ctx.Query("database"); db != "" {
		return db
	}
	return defaultDatabase
}

// QueryBody 是 POST /api/query 的请求体。
type QueryBody struct {
	Query string `json:"query"`
	Page  int64  `json:"page"`
	Limit int64  `json:"limit"`
}

// Query 处理 POST /api/query。
func Query(c context.Context, ctx *app.RequestContext) {
	var body QueryBody
	if err := ctx.BindJSON(&body); err != nil {
		engineFail(ctx, "invalid request body")
		return
	}

	resp, err := rpc.SearchCli.Query(c, &search.QueryReq{
		Database: database(ctx),
		Query:    body.Query,
		Page:     body.Page,
		Limit:    body.Limit,
	})
	if err != nil {
		engineFail(ctx, err.Error())
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		engineFail(ctx, e.Message())
		return
	}

	docs := resp.GetDocuments()
	if docs == nil {
		docs = []*search.SearchGoodsDoc{}
	}
	engineOK(ctx, engineResult{
		Total:     resp.GetTotal(),
		PageCount: resp.GetPageCount(),
		Page:      body.Page,
		Limit:     body.Limit,
		Documents: docs,
	})
}

// IndexBody 是 POST /api/index 的请求体，结构对齐 searcher/model.IndexDoc。
type IndexBody struct {
	ID       int64                  `json:"id"`
	Text     string                 `json:"text"`
	ImageURL string                 `json:"imageURL"`
	Document *search.SearchGoodsDoc `json:"document"`
}

// AddIndex 处理 POST /api/index。
func AddIndex(c context.Context, ctx *app.RequestContext) {
	var body IndexBody
	if err := ctx.BindJSON(&body); err != nil {
		engineFail(ctx, "invalid request body")
		return
	}

	resp, err := rpc.SearchCli.AddIndex(c, &search.AddIndexReq{
		Database:   database(ctx),
		Collection: ctx.Query("collection"),
		Doc: &search.IndexDoc{
			Id:       body.ID,
			Text:     body.Text,
			ImageURL: body.ImageURL,
			Document: body.Document,
		},
	})
	if err != nil {
		engineFail(ctx, err.Error())
		return
	}
	if e := werror.GetErrorFromBaseResp(resp); e != nil {
		engineFail(ctx, e.Message())
		return
	}
	engineOK(ctx, nil)
}

// BatchAddIndex 处理 POST /api/index/batch。
func BatchAddIndex(c context.Context, ctx *app.RequestContext) {
	var bodies []IndexBody
	if err := ctx.BindJSON(&bodies); err != nil {
		engineFail(ctx, "invalid request body")
		return
	}

	docs := make([]*search.IndexDoc, 0, len(bodies))
	for i := range bodies {
		docs = append(docs, &search.IndexDoc{
			Id:       bodies[i].ID,
			Text:     bodies[i].Text,
			ImageURL: bodies[i].ImageURL,
			Document: bodies[i].Document,
		})
	}

	resp, err := rpc.SearchCli.BatchAddIndex(c, &search.BatchAddIndexReq{
		Database:   database(ctx),
		Collection: ctx.Query("collection"),
		Docs:       docs,
	})
	if err != nil {
		engineFail(ctx, err.Error())
		return
	}
	if e := werror.GetErrorFromBaseResp(resp); e != nil {
		engineFail(ctx, e.Message())
		return
	}
	engineOK(ctx, nil)
}

// RemoveBody 是 POST /api/index/remove 的请求体。
type RemoveBody struct {
	ID int64 `json:"id"`
}

// RemoveIndex 处理 POST /api/index/remove。
func RemoveIndex(c context.Context, ctx *app.RequestContext) {
	var body RemoveBody
	if err := ctx.BindJSON(&body); err != nil {
		engineFail(ctx, "invalid request body")
		return
	}

	resp, err := rpc.SearchCli.RemoveIndex(c, &search.RemoveIndexReq{
		Database:   database(ctx),
		Collection: ctx.Query("collection"),
		Id:         body.ID,
	})
	if err != nil {
		engineFail(ctx, err.Error())
		return
	}
	if e := werror.GetErrorFromBaseResp(resp); e != nil {
		engineFail(ctx, e.Message())
		return
	}
	engineOK(ctx, nil)
}
