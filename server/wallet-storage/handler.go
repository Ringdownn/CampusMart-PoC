package main

import (
	"context"

	"campusmart/wallet-storage/core/handler"
	"campusmart/wallet-storage/core/util"
	"campusmart/wallet-storage/kitex_gen/common"
	"campusmart/wallet-storage/kitex_gen/wallet_storage"
)

// WalletStorageServiceImpl 实现 IDL 中定义的 service 接口，只做请求转发与 BaseResp 填充，不含业务逻辑。
type WalletStorageServiceImpl struct{}

func (s *WalletStorageServiceImpl) GetOrCreate(ctx context.Context, req *wallet_storage.GetOrCreateReq) (*wallet_storage.GetWalletResp, error) {
	resp, err := handler.GetOrCreate(ctx, req)
	if resp == nil {
		resp = wallet_storage.NewGetWalletResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *WalletStorageServiceImpl) ListFlows(ctx context.Context, req *wallet_storage.ListFlowsReq) (*wallet_storage.ListFlowsResp, error) {
	resp, err := handler.ListFlows(ctx, req)
	if resp == nil {
		resp = wallet_storage.NewListFlowsResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *WalletStorageServiceImpl) Withdraw(ctx context.Context, req *wallet_storage.WithdrawReq) (*wallet_storage.WithdrawResp, error) {
	resp, err := handler.Withdraw(ctx, req)
	if resp == nil {
		resp = wallet_storage.NewWithdrawResp()
	}
	resp.Base = util.GetBaseResp(err)
	return resp, nil
}

func (s *WalletStorageServiceImpl) HandlePaymentPaid(ctx context.Context, req *wallet_storage.HandlePaymentPaidReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.HandlePaymentPaid(ctx, req)), nil
}

func (s *WalletStorageServiceImpl) HandleOrderSettled(ctx context.Context, req *wallet_storage.HandleOrderSettledReq) (*common.BaseResp, error) {
	return util.GetBaseResp(handler.HandleOrderSettled(ctx, req)), nil
}
