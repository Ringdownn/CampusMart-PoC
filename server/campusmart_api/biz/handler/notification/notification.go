// Package notification 提供 /app/notifications/** 路由。
package notification

import (
	"context"

	"campusmart/campusmart_api/biz/rpc"
	"campusmart/campusmart_api/biz/util"
	"campusmart/campusmart_api/kitex_gen/common"
	"campusmart/campusmart_api/kitex_gen/notification"
	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
)

// Page 处理 GET /app/notifications/page。
func Page(c context.Context, ctx *app.RequestContext) {
	current, size := util.PageParams(ctx)
	resp, err := rpc.NotificationCli.Page(rpc.WithCaller(c, ctx), &notification.PageReq{Current: current, Size: size})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}

	p := resp.GetPage()
	if p == nil {
		util.OK(ctx, util.NewPage([]*common.Notification{}, 0, size, current))
		return
	}
	records := p.GetRecords()
	if records == nil {
		records = []*common.Notification{}
	}
	util.OK(ctx, util.Page{
		Records: records,
		Total:   p.GetTotal(),
		Size:    p.GetSize(),
		Current: p.GetCurrent(),
		Pages:   p.GetPages(),
	})
}
