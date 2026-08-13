package handler

import (
	"context"

	"campusmart/payment-storage/core/model"
	"campusmart/payment-storage/core/service"
	"campusmart/payment-storage/kitex_gen/payment_storage"
)

func CreatePayment(ctx context.Context, req *payment_storage.CreatePaymentReq) (*payment_storage.GetPaymentResp, error) {
	p := model.PaymentFromThrift(req.GetPayment())
	if err := service.CreatePayment(ctx, p); err != nil {
		return nil, err
	}
	// 重新读一次，保证并发场景下调用方看到的是真正写入成功的那条记录。
	stored, err := service.GetByOrderID(ctx, p.OrderID)
	if err != nil {
		return nil, err
	}
	if stored == nil {
		return &payment_storage.GetPaymentResp{Found: false}, nil
	}
	return &payment_storage.GetPaymentResp{Payment: stored.ToThrift(), Found: true}, nil
}

func GetByOrderID(ctx context.Context, req *payment_storage.GetByOrderIDReq) (*payment_storage.GetPaymentResp, error) {
	p, err := service.GetByOrderID(ctx, req.GetOrderId())
	if err != nil {
		return nil, err
	}
	if p == nil {
		return &payment_storage.GetPaymentResp{Found: false}, nil
	}
	return &payment_storage.GetPaymentResp{Payment: p.ToThrift(), Found: true}, nil
}

func GetByPayNo(ctx context.Context, req *payment_storage.GetByPayNoReq) (*payment_storage.GetPaymentResp, error) {
	p, err := service.GetByPayNo(ctx, req.GetPayNo())
	if err != nil {
		return nil, err
	}
	if p == nil {
		return &payment_storage.GetPaymentResp{Found: false}, nil
	}
	return &payment_storage.GetPaymentResp{Payment: p.ToThrift(), Found: true}, nil
}

func MarkSuccess(ctx context.Context, req *payment_storage.MarkSuccessReq) (*payment_storage.MarkSuccessResp, error) {
	p, updated, found, err := service.MarkSuccess(ctx, req.GetPayNo(), req.GetAlipayTradeNo(), req.GetNotifyBody())
	if err != nil {
		return nil, err
	}
	resp := &payment_storage.MarkSuccessResp{Updated: updated, Found: found}
	if p != nil {
		resp.Payment = p.ToThrift()
	}
	return resp, nil
}

func ClosePayment(ctx context.Context, req *payment_storage.CloseReq) (*payment_storage.CloseResp, error) {
	closed, err := service.ClosePayment(ctx, req.GetOrderId())
	if err != nil {
		return nil, err
	}
	return &payment_storage.CloseResp{Closed: closed}, nil
}
