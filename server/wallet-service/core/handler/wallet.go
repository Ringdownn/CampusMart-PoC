package handler

import (
	"context"

	"campusmart/pkg/metainfo"
	"campusmart/pkg/werror"
	"campusmart/wallet-service/core/service"
	"campusmart/wallet-service/kitex_gen/wallet"
)

// currentUserID 读取 campusmart_api 放进 metainfo 的调用方身份。
func currentUserID(ctx context.Context) (int64, error) {
	userID, ok := metainfo.UserID(ctx)
	if !ok || userID <= 0 {
		return 0, werror.AppLoginAuth
	}
	return userID, nil
}

func GetWallet(ctx context.Context) (*wallet.GetWalletResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	w, err := service.GetWallet(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &wallet.GetWalletResp{Wallet: w}, nil
}

func ListFlows(ctx context.Context, req *wallet.ListFlowsReq) (*wallet.ListFlowsResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	flows, err := service.ListFlows(ctx, userID, req.GetLimit())
	if err != nil {
		return nil, err
	}
	return &wallet.ListFlowsResp{Flows: flows}, nil
}

func Withdraw(ctx context.Context, req *wallet.WithdrawReq) (*wallet.WithdrawResp, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	info, err := service.Withdraw(ctx, userID, req.GetAmount())
	if err != nil {
		return nil, err
	}
	return &wallet.WithdrawResp{WithdrawInfo: info}, nil
}
