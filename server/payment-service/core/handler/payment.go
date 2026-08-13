package handler

import (
	"context"

	"campusmart/payment-service/core/service"
	"campusmart/payment-service/kitex_gen/payment"
	"campusmart/pkg/metainfo"
	"campusmart/pkg/werror"
)

// currentUserID 读取 campusmart_api 放进 metainfo 的调用方身份。
func currentUserID(ctx context.Context) (int64, error) {
	userID, ok := metainfo.UserID(ctx)
	if !ok || userID <= 0 {
		return 0, werror.AppLoginAuth
	}
	return userID, nil
}

func BindMock(ctx context.Context, req *payment.BindMockReq) (*payment.BindResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	info, err := service.BindMock(ctx, userID, req.GetAlipayUserId(), req.GetAlipayLoginId(), req.GetNickname())
	if err != nil {
		return nil, err
	}
	return &payment.BindResp{BindInfo: info}, nil
}

func GetBind(ctx context.Context) (*payment.BindResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	info, err := service.GetBind(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &payment.BindResp{BindInfo: info}, nil
}

func Unbind(ctx context.Context) error {
	userID, err := currentUserID(ctx)
	if err != nil {
		return err
	}
	return service.Unbind(ctx, userID)
}

// InternalGetBind 供服务间调用，用户 ID 取自请求参数而不是调用方身份。
func InternalGetBind(ctx context.Context, req *payment.GetBindByUserReq) (*payment.BindResp, error) {
	info, err := service.GetBind(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	return &payment.BindResp{BindInfo: info}, nil
}

func CreatePayment(ctx context.Context, req *payment.CreatePaymentReq) (*payment.CreatePaymentResp, error) {
	info, err := service.CreatePayment(ctx, req.GetOrderId(), req.GetOrderNo(), req.GetBuyerId(), req.GetAmount())
	if err != nil {
		return nil, err
	}
	return &payment.CreatePaymentResp{CreateInfo: info}, nil
}

func ClosePayment(ctx context.Context, req *payment.ClosePaymentReq) (*payment.ClosePaymentResp, error) {
	info, err := service.ClosePayment(ctx, req.GetOrderId())
	if err != nil {
		return nil, err
	}
	return &payment.ClosePaymentResp{CloseInfo: info}, nil
}

func BuildAlipayOrderString(ctx context.Context, req *payment.PayAlipayReq) (*payment.PayAlipayResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	info, err := service.BuildAlipayOrderString(ctx, req.GetOrderId(), userID)
	if err != nil {
		return nil, err
	}
	return &payment.PayAlipayResp{PayInfo: info}, nil
}

// AlipayNotify 处理未鉴权的支付宝回调，靠参数里的签名来确认来源。
func AlipayNotify(ctx context.Context, req *payment.AlipayNotifyReq) (*payment.AlipayNotifyResp, error) {
	ok, err := service.HandleAlipayNotify(ctx, req.GetParams(), req.GetRawBody())
	if err != nil {
		return nil, err
	}
	return &payment.AlipayNotifyResp{Success: ok}, nil
}
