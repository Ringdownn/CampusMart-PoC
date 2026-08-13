package handler

import (
	"context"

	"campusmart/notification-storage/core/service"
	"campusmart/notification-storage/kitex_gen/common"
	"campusmart/notification-storage/kitex_gen/notification_storage"
)

func Page(ctx context.Context, req *notification_storage.PageReq) (*notification_storage.PageResp, error) {
	list, total, err := service.Page(ctx, req.GetCurrent(), req.GetSize())
	if err != nil {
		return nil, err
	}
	records := make([]*common.Notification, 0, len(list))
	for _, n := range list {
		records = append(records, n.ToThrift())
	}
	return &notification_storage.PageResp{Records: records, Total: total}, nil
}
