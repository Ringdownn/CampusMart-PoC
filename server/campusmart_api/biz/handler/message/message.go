// Package message 提供 /app/messages/** 路由。
package message

import (
	"context"

	"campusmart/campusmart_api/biz/rpc"
	"campusmart/campusmart_api/biz/util"
	"campusmart/campusmart_api/kitex_gen/common"
	"campusmart/campusmart_api/kitex_gen/message"
	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
)

// List 处理 GET /app/messages/list?senderId=&receiverId=&goodId=
func List(c context.Context, ctx *app.RequestContext) {
	senderID, err := util.QueryInt64(ctx, "senderId")
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	receiverID, err := util.QueryInt64(ctx, "receiverId")
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	goodID := util.QueryInt64Default(ctx, "goodId", 0)

	resp, rpcErr := rpc.MessageCli.List(rpc.WithCaller(c, ctx), &message.ListReq{
		SenderId:   senderID,
		ReceiverId: receiverID,
		GoodId:     goodID,
	})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	messages := resp.GetMessages()
	if messages == nil {
		messages = []*common.MessageVo{}
	}
	util.OK(ctx, messages)
}

// Recent 处理 GET /app/messages/recent?userId=
func Recent(c context.Context, ctx *app.RequestContext) {
	userID, err := util.QueryInt64(ctx, "userId")
	if err != nil {
		util.Fail(ctx, err)
		return
	}

	resp, rpcErr := rpc.MessageCli.Recent(rpc.WithCaller(c, ctx), &message.RecentReq{UserId: userID})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	chats := resp.GetChats()
	if chats == nil {
		chats = []*common.RecentChatVo{}
	}
	util.OK(ctx, chats)
}

// Send 处理 POST /app/messages/send。
func Send(c context.Context, ctx *app.RequestContext) {
	var body common.Message
	if err := ctx.BindJSON(&body); err != nil {
		util.Fail(ctx, werror.ParamsError)
		return
	}

	resp, err := rpc.MessageCli.Send(rpc.WithCaller(c, ctx), &message.SendReq{Message: &body})
	if err != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(err))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, true)
}
