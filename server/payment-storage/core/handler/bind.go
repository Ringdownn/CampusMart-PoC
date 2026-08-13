package handler

import (
	"context"

	"campusmart/payment-storage/core/model"
	"campusmart/payment-storage/core/service"
	"campusmart/payment-storage/kitex_gen/payment_storage"
)

func UpsertBind(ctx context.Context, req *payment_storage.UpsertBindReq) (*payment_storage.GetBindResp, error) {
	bind := model.BindFromThrift(req.GetBind())
	if err := service.UpsertBind(ctx, bind); err != nil {
		return nil, err
	}
	stored, err := service.GetBind(ctx, bind.UserID)
	if err != nil {
		return nil, err
	}
	if stored == nil {
		return &payment_storage.GetBindResp{Found: false}, nil
	}
	return &payment_storage.GetBindResp{Bind: stored.ToThrift(), Found: true}, nil
}

func GetBind(ctx context.Context, req *payment_storage.GetBindReq) (*payment_storage.GetBindResp, error) {
	bind, err := service.GetBind(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	if bind == nil {
		return &payment_storage.GetBindResp{Found: false}, nil
	}
	return &payment_storage.GetBindResp{Bind: bind.ToThrift(), Found: true}, nil
}

func DeleteBind(ctx context.Context, req *payment_storage.DeleteBindReq) error {
	return service.DeleteBind(ctx, req.GetUserId())
}
