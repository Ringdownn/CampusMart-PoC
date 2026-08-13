package service

import (
	"context"
	"strings"

	"campusmart/payment-service/core/rpc"
	"campusmart/payment-service/kitex_gen/payment"
	"campusmart/pkg/werror"
)

// BindMock 给用户登记一个沙箱支付宝账号（PoC 阶段不做真实 OAuth）。
func BindMock(ctx context.Context, userID int64, alipayUserID, alipayLoginID, nickname string) (*payment.AlipayBindInfo, error) {
	alipayUserID = strings.TrimSpace(alipayUserID)
	if userID <= 0 {
		return nil, werror.AppLoginAuth
	}
	if alipayUserID == "" {
		return nil, werror.AlipayUserIDRequired
	}

	bind, err := rpc.UpsertBind(ctx, &payment.AlipayBind{
		UserId:        userID,
		AlipayUserId:  alipayUserID,
		AlipayLoginId: strings.TrimSpace(alipayLoginID),
		Nickname:      strings.TrimSpace(nickname),
	})
	if err != nil {
		return nil, err
	}
	return toBindInfo(bind), nil
}

// GetBind 对未绑定的用户返回 {"bound": false} 而不是报错。
func GetBind(ctx context.Context, userID int64) (*payment.AlipayBindInfo, error) {
	if userID <= 0 {
		return nil, werror.AppLoginAuth
	}
	bind, err := rpc.GetBind(ctx, userID)
	if err != nil {
		return nil, err
	}
	if bind == nil {
		return &payment.AlipayBindInfo{Bound: false}, nil
	}
	return toBindInfo(bind), nil
}

func Unbind(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return werror.AppLoginAuth
	}
	return rpc.DeleteBind(ctx, userID)
}

func toBindInfo(bind *payment.AlipayBind) *payment.AlipayBindInfo {
	if bind == nil {
		return &payment.AlipayBindInfo{Bound: false}
	}
	return &payment.AlipayBindInfo{
		Bound:         true,
		AlipayUserId:  bind.GetAlipayUserId(),
		AlipayLoginId: bind.GetAlipayLoginId(),
		Nickname:      bind.GetNickname(),
	}
}
