package main

import (
	"context"

	"campusmart/payment-storage/core/handler"
	"campusmart/payment-storage/core/util"
	"campusmart/payment-storage/kitex_gen/common"
	"campusmart/payment-storage/kitex_gen/payment_storage"
)

// PaymentStorageServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type PaymentStorageServiceImpl struct{}

func (s *PaymentStorageServiceImpl) CreatePayment(ctx context.Context, req *payment_storage.CreatePaymentReq) (*payment_storage.GetPaymentResp, error) {
	resp, err := handler.CreatePayment(ctx, req)
	if resp == nil {
		resp = payment_storage.NewGetPaymentResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentStorageServiceImpl) GetByOrderID(ctx context.Context, req *payment_storage.GetByOrderIDReq) (*payment_storage.GetPaymentResp, error) {
	resp, err := handler.GetByOrderID(ctx, req)
	if resp == nil {
		resp = payment_storage.NewGetPaymentResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentStorageServiceImpl) GetByPayNo(ctx context.Context, req *payment_storage.GetByPayNoReq) (*payment_storage.GetPaymentResp, error) {
	resp, err := handler.GetByPayNo(ctx, req)
	if resp == nil {
		resp = payment_storage.NewGetPaymentResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentStorageServiceImpl) MarkSuccess(ctx context.Context, req *payment_storage.MarkSuccessReq) (*payment_storage.MarkSuccessResp, error) {
	resp, err := handler.MarkSuccess(ctx, req)
	if resp == nil {
		resp = payment_storage.NewMarkSuccessResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentStorageServiceImpl) ClosePayment(ctx context.Context, req *payment_storage.CloseReq) (*payment_storage.CloseResp, error) {
	resp, err := handler.ClosePayment(ctx, req)
	if resp == nil {
		resp = payment_storage.NewCloseResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentStorageServiceImpl) UpsertBind(ctx context.Context, req *payment_storage.UpsertBindReq) (*payment_storage.GetBindResp, error) {
	resp, err := handler.UpsertBind(ctx, req)
	if resp == nil {
		resp = payment_storage.NewGetBindResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentStorageServiceImpl) GetBind(ctx context.Context, req *payment_storage.GetBindReq) (*payment_storage.GetBindResp, error) {
	resp, err := handler.GetBind(ctx, req)
	if resp == nil {
		resp = payment_storage.NewGetBindResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentStorageServiceImpl) DeleteBind(ctx context.Context, req *payment_storage.DeleteBindReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.DeleteBind(ctx, req)), nil
}

func (s *PaymentStorageServiceImpl) CreateOutbox(ctx context.Context, req *payment_storage.CreateOutboxReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.CreateOutbox(ctx, req)), nil
}

func (s *PaymentStorageServiceImpl) ListPendingOutbox(ctx context.Context, req *payment_storage.ListOutboxReq) (*payment_storage.ListOutboxResp, error) {
	resp, err := handler.ListPendingOutbox(ctx, req)
	if resp == nil {
		resp = payment_storage.NewListOutboxResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentStorageServiceImpl) MarkOutboxSent(ctx context.Context, req *payment_storage.OutboxIDReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.MarkOutboxSent(ctx, req)), nil
}

func (s *PaymentStorageServiceImpl) MarkOutboxFailed(ctx context.Context, req *payment_storage.OutboxIDReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.MarkOutboxFailed(ctx, req)), nil
}
