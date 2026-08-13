package handler

import (
	"context"

	"campusmart/wallet-storage/core/service"
	"campusmart/wallet-storage/kitex_gen/wallet"
	"campusmart/wallet-storage/kitex_gen/wallet_storage"
)

func GetOrCreate(ctx context.Context, req *wallet_storage.GetOrCreateReq) (*wallet_storage.GetWalletResp, error) {
	w, err := service.GetOrCreate(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	return &wallet_storage.GetWalletResp{Wallet: w.ToThrift()}, nil
}

func ListFlows(ctx context.Context, req *wallet_storage.ListFlowsReq) (*wallet_storage.ListFlowsResp, error) {
	flows, err := service.ListFlows(ctx, req.GetUserId(), int(req.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := make([]*wallet.WalletFlow, 0, len(flows))
	for _, f := range flows {
		out = append(out, f.ToThrift())
	}
	return &wallet_storage.ListFlowsResp{Flows: out}, nil
}

func Withdraw(ctx context.Context, req *wallet_storage.WithdrawReq) (*wallet_storage.WithdrawResp, error) {
	w, flow, err := service.Withdraw(ctx, req.GetUserId(), req.GetAmount())
	if err != nil {
		return nil, err
	}
	return &wallet_storage.WithdrawResp{Wallet: w.ToThrift(), Flow: flow.ToThrift()}, nil
}

func HandlePaymentPaid(ctx context.Context, req *wallet_storage.HandlePaymentPaidReq) error {
	return service.HandlePaymentPaid(ctx, req.GetBuyerId(), req.GetOrderId(), req.GetOrderNo(), req.GetAmount())
}

func HandleOrderSettled(ctx context.Context, req *wallet_storage.HandleOrderSettledReq) error {
	return service.HandleOrderSettled(ctx, req.GetSellerId(), req.GetOrderId(), req.GetOrderNo(), req.GetAmount())
}
