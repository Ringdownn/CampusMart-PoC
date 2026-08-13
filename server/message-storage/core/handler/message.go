package handler

import (
	"context"

	"campusmart/message-storage/core/model"
	"campusmart/message-storage/core/service"
	"campusmart/message-storage/kitex_gen/common"
	"campusmart/message-storage/kitex_gen/message_storage"
)

func Create(ctx context.Context, req *message_storage.CreateReq) (*message_storage.CreateResp, error) {
	m := model.FromThrift(req.GetMessage())
	if err := service.Create(ctx, m); err != nil {
		return nil, err
	}
	return &message_storage.CreateResp{Message: m.ToThrift()}, nil
}

func List(ctx context.Context, req *message_storage.ListReq) (*message_storage.ListResp, error) {
	list, err := service.List(ctx, req.GetSenderId(), req.GetReceiverId(), req.GetGoodId())
	if err != nil {
		return nil, err
	}
	messages := make([]*common.Message, 0, len(list))
	for _, m := range list {
		messages = append(messages, m.ToThrift())
	}
	return &message_storage.ListResp{Messages: messages}, nil
}

func Recent(ctx context.Context, req *message_storage.RecentReq) (*message_storage.RecentResp, error) {
	pairs, err := service.Recent(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	out := make([]*message_storage.RecentPair, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, &message_storage.RecentPair{
			OtherID:            p.OtherID,
			GoodID:             p.GoodID,
			LastestMessage:     p.LastestMessage,
			LastestMessageTime: p.LastestMessageTime,
		})
	}
	return &message_storage.RecentResp{Pairs: out}, nil
}
