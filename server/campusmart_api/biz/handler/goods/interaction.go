package goods

import (
	"context"

	"campusmart/campusmart_api/biz/rpc"
	"campusmart/campusmart_api/biz/util"
	"campusmart/campusmart_api/kitex_gen/goods"
	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
)

// goodIDParam 读取点赞/收藏各路由共用的 goodID 查询参数。
func goodIDParam(ctx *app.RequestContext) (int64, error) {
	return util.QueryInt64(ctx, "goodID")
}

// ToggleLike 处理 POST /app/like/toggle。
func ToggleLike(c context.Context, ctx *app.RequestContext) {
	goodID, err := goodIDParam(ctx)
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	resp, rpcErr := rpc.GoodsCli.ToggleLike(rpc.WithCaller(c, ctx), &goods.ToggleReq{GoodID: goodID})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetLikeInfo())
}

// LikeCount 处理 GET /app/like/count。
func LikeCount(c context.Context, ctx *app.RequestContext) {
	goodID, err := goodIDParam(ctx)
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	resp, rpcErr := rpc.GoodsCli.LikeCount(rpc.WithCaller(c, ctx), &goods.ToggleReq{GoodID: goodID})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetCount())
}

// LikeCheck 处理 GET /app/like/check。
func LikeCheck(c context.Context, ctx *app.RequestContext) {
	goodID, err := goodIDParam(ctx)
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	resp, rpcErr := rpc.GoodsCli.LikeCheck(rpc.WithCaller(c, ctx), &goods.ToggleReq{GoodID: goodID})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetValue())
}

// ToggleCollection 处理 POST /app/collection/toggle。
func ToggleCollection(c context.Context, ctx *app.RequestContext) {
	goodID, err := goodIDParam(ctx)
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	resp, rpcErr := rpc.GoodsCli.ToggleCollection(rpc.WithCaller(c, ctx), &goods.ToggleReq{GoodID: goodID})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetCollectionInfo())
}

// CollectionCount 处理 GET /app/collection/count。
func CollectionCount(c context.Context, ctx *app.RequestContext) {
	goodID, err := goodIDParam(ctx)
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	resp, rpcErr := rpc.GoodsCli.CollectionCount(rpc.WithCaller(c, ctx), &goods.ToggleReq{GoodID: goodID})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetCount())
}

// CollectionCheck 处理 GET /app/collection/check。
func CollectionCheck(c context.Context, ctx *app.RequestContext) {
	goodID, err := goodIDParam(ctx)
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	resp, rpcErr := rpc.GoodsCli.CollectionCheck(rpc.WithCaller(c, ctx), &goods.ToggleReq{GoodID: goodID})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetValue())
}

// CollectionList 处理 GET /app/collection/list。
func CollectionList(c context.Context, ctx *app.RequestContext) {
	current, size := util.PageParams(ctx)
	resp, err := rpc.GoodsCli.CollectionList(rpc.WithCaller(c, ctx), &goods.PageGoodsReq{Current: current, Size: size})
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
