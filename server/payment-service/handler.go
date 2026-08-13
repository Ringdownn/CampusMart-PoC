package main

import (
	"context"

	"campusmart/payment-service/core/handler"
	"campusmart/payment-service/core/util"
	"campusmart/payment-service/kitex_gen/common"
	"campusmart/payment-service/kitex_gen/payment"
)

// PaymentServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type PaymentServiceImpl struct{}

func (s *PaymentServiceImpl) BindMock(ctx context.Context, req *payment.BindMockReq) (*payment.BindResp, error) {
	resp, err := handler.BindMock(ctx, req)
	if resp == nil {
		resp = payment.NewBindResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentServiceImpl) GetBind(ctx context.Context) (*payment.BindResp, error) {
	resp, err := handler.GetBind(ctx)
	if resp == nil {
		resp = payment.NewBindResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentServiceImpl) Unbind(ctx context.Context) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.Unbind(ctx)), nil
}

func (s *PaymentServiceImpl) InternalGetBind(ctx context.Context, req *payment.GetBindByUserReq) (*payment.BindResp, error) {
	resp, err := handler.InternalGetBind(ctx, req)
	if resp == nil {
		resp = payment.NewBindResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentServiceImpl) CreatePayment(ctx context.Context, req *payment.CreatePaymentReq) (*payment.CreatePaymentResp, error) {
	resp, err := handler.CreatePayment(ctx, req)
	if resp == nil {
		resp = payment.NewCreatePaymentResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentServiceImpl) ClosePayment(ctx context.Context, req *payment.ClosePaymentReq) (*payment.ClosePaymentResp, error) {
	resp, err := handler.ClosePayment(ctx, req)
	if resp == nil {
		resp = payment.NewClosePaymentResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentServiceImpl) BuildAlipayOrderString(ctx context.Context, req *payment.PayAlipayReq) (*payment.PayAlipayResp, error) {
	resp, err := handler.BuildAlipayOrderString(ctx, req)
	if resp == nil {
		resp = payment.NewPayAlipayResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *PaymentServiceImpl) AlipayNotify(ctx context.Context, req *payment.AlipayNotifyReq) (*payment.AlipayNotifyResp, error) {
	resp, err := handler.AlipayNotify(ctx, req)
	if resp == nil {
		resp = payment.NewAlipayNotifyResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}
