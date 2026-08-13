package main

import (
	"context"

	"campusmart/wallet-service/core/handler"
	"campusmart/wallet-service/core/util"
	"campusmart/wallet-service/kitex_gen/wallet"
)

// WalletServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type WalletServiceImpl struct{}

func (s *WalletServiceImpl) GetWallet(ctx context.Context) (*wallet.GetWalletResp, error) {
	resp, err := handler.GetWallet(ctx)
	if resp == nil {
		resp = wallet.NewGetWalletResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *WalletServiceImpl) ListFlows(ctx context.Context, req *wallet.ListFlowsReq) (*wallet.ListFlowsResp, error) {
	resp, err := handler.ListFlows(ctx, req)
	if resp == nil {
		resp = wallet.NewListFlowsResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *WalletServiceImpl) Withdraw(ctx context.Context, req *wallet.WithdrawReq) (*wallet.WithdrawResp, error) {
	resp, err := handler.Withdraw(ctx, req)
	if resp == nil {
		resp = wallet.NewWithdrawResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}
