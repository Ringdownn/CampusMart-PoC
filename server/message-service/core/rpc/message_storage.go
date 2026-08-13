package rpc

import (
	"context"

	"campusmart/message-service/kitex_gen/common"
	"campusmart/message-service/kitex_gen/message_storage"
	"campusmart/message-service/kitex_gen/message_storage/messagestorageservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
)

var messageStorageCli messagestorageservice.Client

func MustInitMessageStorage() {
	opts, err := bootstrap.NewClientOptions("message-storage", config.Env("MESSAGE_STORAGE_ADDR", ""))
	if err != nil {
		panic("init message-storage client failed: " + err.Error())
	}
	cli, err := messagestorageservice.NewClient("message-storage", opts...)
	if err != nil {
		panic("init message-storage client failed: " + err.Error())
	}
	messageStorageCli = cli
	logs.Info("[message-service] message-storage client ready")
}

func CreateMessage(ctx context.Context, m *common.Message) (*common.Message, error) {
	resp, err := messageStorageCli.Create(ctx, &message_storage.CreateReq{Message: m})
	if err != nil {
		logs.CtxError(ctx, "[CreateMessage] rpc failed, sender=%d, receiver=%d, err=%v", m.GetSenderID(), m.GetReceiverID(), err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetMessage(), nil
}

func ListMessages(ctx context.Context, senderID, receiverID, goodID int64) ([]*common.Message, error) {
	resp, err := messageStorageCli.List(ctx, &message_storage.ListReq{
		SenderId:   senderID,
		ReceiverId: receiverID,
		GoodId:     goodID,
	})
	if err != nil {
		logs.CtxError(ctx, "[ListMessages] rpc failed, sender=%d, receiver=%d, good=%d, err=%v", senderID, receiverID, goodID, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetMessages(), nil
}

func RecentPairs(ctx context.Context, userID int64) ([]*message_storage.RecentPair, error) {
	resp, err := messageStorageCli.Recent(ctx, &message_storage.RecentReq{UserId: userID})
	if err != nil {
		logs.CtxError(ctx, "[RecentPairs] rpc failed, userID=%d, err=%v", userID, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetPairs(), nil
}
