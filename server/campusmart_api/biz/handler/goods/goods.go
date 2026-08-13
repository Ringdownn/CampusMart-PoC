// Package goods 提供 /app/goods/**、/app/like/** 和 /app/collection/** 路由。
package goods

import (
	"context"

	"campusmart/campusmart_api/biz/rpc"
	"campusmart/campusmart_api/biz/util"
	"campusmart/campusmart_api/kitex_gen/common"
	"campusmart/campusmart_api/kitex_gen/goods"
	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
)

// toPage 把 thrift 分页结构转成客户端期望的 IPage 结构。
func toPage(p *common.GoodsPage) util.Page {
	if p == nil {
		return util.NewPage([]*common.GoodsVo{}, 0, 0, 0)
	}
	records := p.GetRecords()
	if records == nil {
		records = []*common.GoodsVo{}
	}
	return util.Page{
		Records: records,
		Total:   p.GetTotal(),
		Size:    p.GetSize(),
		Current: p.GetCurrent(),
		Pages:   p.GetPages(),
	}
}

// Page 处理 GET /app/goods/page。
func Page(c context.Context, ctx *app.RequestContext) {
	current, size := util.PageParams(ctx)
	resp, err := rpc.GoodsCli.PageGoods(rpc.WithCaller(c, ctx), &goods.PageGoodsReq{Current: current, Size: size})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, toPage(resp.GetPage()))
}

// Search 处理 GET /app/goods/search。
func Search(c context.Context, ctx *app.RequestContext) {
	current, size := util.PageParams(ctx)
	resp, err := rpc.GoodsCli.SearchGoods(rpc.WithCaller(c, ctx), &goods.SearchGoodsReq{
		Current:      current,
		Size:         size,
		TitleKeyword: ctx.Query("titleKeyword"),
	})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, toPage(resp.GetPage()))
}

// Poster 处理 GET /app/goods/poster?posterId=...
func Poster(c context.Context, ctx *app.RequestContext) {
	current, size := util.PageParams(ctx)
	posterID, err := util.QueryInt64(ctx, "posterId")
	if err != nil {
		util.Fail(ctx, err)
		return
	}

	resp, rpcErr := rpc.GoodsCli.PosterGoods(rpc.WithCaller(c, ctx), &goods.PosterGoodsReq{
		Current:  current,
		Size:     size,
		PosterId: posterID,
	})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, toPage(resp.GetPage()))
}

// SelectByID 处理 GET /app/goods/selectById?id=...，商品不存在时 data 返回 null，
// 与原 controller 行为一致。
func SelectByID(c context.Context, ctx *app.RequestContext) {
	id, err := util.QueryInt64(ctx, "id")
	if err != nil {
		util.Fail(ctx, err)
		return
	}

	resp, rpcErr := rpc.GoodsCli.GetGoodsById(rpc.WithCaller(c, ctx), &goods.GetGoodsReq{Id: id})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	if !resp.GetFound() {
		util.OK(ctx, nil)
		return
	}
	util.OK(ctx, resp.GetGoods())
}

// Add 处理 POST /app/goods/add，返回新建商品的 ID。
func Add(c context.Context, ctx *app.RequestContext) {
	var body common.Goods
	if err := ctx.BindJSON(&body); err != nil {
		util.Fail(ctx, werror.ParamsError)
		return
	}

	resp, err := rpc.GoodsCli.AddGoods(rpc.WithCaller(c, ctx), &goods.AddGoodsReq{Goods: &body})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetGoodID())
}

// Update 处理 PUT /app/goods/update。
func Update(c context.Context, ctx *app.RequestContext) {
	var body common.Goods
	if err := ctx.BindJSON(&body); err != nil {
		util.Fail(ctx, werror.ParamsError)
		return
	}

	resp, err := rpc.GoodsCli.UpdateGoods(rpc.WithCaller(c, ctx), &goods.UpdateGoodsReq{Goods: &body})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, true)
}

// DeleteByID 处理 PUT /app/goods/deleteById?id=...
// 用 PUT 而不是 DELETE，是因为现有 Android 客户端就是这么发的。
func DeleteByID(c context.Context, ctx *app.RequestContext) {
	id, err := util.QueryInt64(ctx, "id")
	if err != nil {
		util.Fail(ctx, err)
		return
	}

	resp, rpcErr := rpc.GoodsCli.DeleteGoods(rpc.WithCaller(c, ctx), &goods.DeleteGoodsReq{Id: id})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, true)
}
