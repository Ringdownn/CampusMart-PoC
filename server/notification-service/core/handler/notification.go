package handler

import (
	"context"

	"campusmart/notification-service/core/rpc"
	"campusmart/notification-service/core/util"
	"campusmart/notification-service/kitex_gen/common"
	"campusmart/notification-service/kitex_gen/notification"
)

const (
	defaultCurrent = 1
	defaultSize    = 10
)

func Page(ctx context.Context, req *notification.PageReq) (*notification.PageResp, error) {
	current, size := req.GetCurrent(), req.GetSize()
	if current <= 0 {
		current = defaultCurrent
	}
	if size <= 0 {
		size = defaultSize
	}

	records, total, err := rpc.PageNotifications(ctx, current, size)
	if err != nil {
		return nil, err
	}
	return &notification.PageResp{
		Page: &common.NotificationPage{
			Records: records,
			Total:   total,
			Size:    size,
			Current: current,
			Pages:   util.TotalPages(total, size),
		},
	}, nil
}
