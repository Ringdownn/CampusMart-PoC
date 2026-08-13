package handler

import (
	"context"

	"campusmart/message-service/core/service"
	"campusmart/message-service/kitex_gen/message"
)

func List(ctx context.Context, req *message.ListReq) (*message.ListResp, error) {
	messages, err := service.List(ctx, req.GetSenderId(), req.GetReceiverId(), req.GetGoodId())
	if err != nil {
		return nil, err
	}
	return &message.ListResp{Messages: messages}, nil
}

func Recent(ctx context.Context, req *message.RecentReq) (*message.RecentResp, error) {
	chats, err := service.Recent(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	return &message.RecentResp{Chats: chats}, nil
}

func Send(ctx context.Context, req *message.SendReq) (*message.SendResp, error) {
	m, err := service.Send(ctx, req.GetMessage())
	if err != nil {
		return nil, err
	}
	return &message.SendResp{Message: m}, nil
}
