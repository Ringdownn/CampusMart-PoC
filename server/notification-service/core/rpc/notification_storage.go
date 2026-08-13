package rpc

import (
	"context"

	"campusmart/notification-service/kitex_gen/common"
	"campusmart/notification-service/kitex_gen/notification_storage"
	"campusmart/notification-service/kitex_gen/notification_storage/notificationstorageservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
)

var notificationStorageCli notificationstorageservice.Client

func MustInitNotificationStorage() {
	opts, err := bootstrap.NewClientOptions("notification-storage", config.Env("NOTIFICATION_STORAGE_ADDR", ""))
	if err != nil {
		panic("init notification-storage client failed: " + err.Error())
	}
	cli, err := notificationstorageservice.NewClient("notification-storage", opts...)
	if err != nil {
		panic("init notification-storage client failed: " + err.Error())
	}
	notificationStorageCli = cli
	logs.Info("[notification-service] notification-storage client ready")
}

func PageNotifications(ctx context.Context, current, size int64) ([]*common.Notification, int64, error) {
	resp, err := notificationStorageCli.Page(ctx, &notification_storage.PageReq{Current: current, Size: size})
	if err != nil {
		logs.CtxError(ctx, "[PageNotifications] rpc failed, current=%d, size=%d, err=%v", current, size, err)
		return nil, 0, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, 0, err
	}
	return resp.GetRecords(), resp.GetTotal(), nil
}
