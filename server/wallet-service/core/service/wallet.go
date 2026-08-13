package service

import (
	"context"
	"strings"

	"campusmart/pkg/werror"
	"campusmart/wallet-service/core/constdef"
	"campusmart/wallet-service/core/rpc"
	"campusmart/wallet-service/kitex_gen/wallet"
)

// GetWallet 首次读取时惰性创建钱包。
func GetWallet(ctx context.Context, userID int64) (*wallet.Wallet, error) {
	if userID <= 0 {
		return nil, werror.ParamsError
	}
	return rpc.GetOrCreate(ctx, userID)
}

func ListFlows(ctx context.Context, userID int64, limit int32) ([]*wallet.WalletFlow, error) {
	if userID <= 0 {
		return nil, werror.ParamsError
	}
	if limit <= 0 || limit > 100 {
		limit = constdef.DefaultFlowLimit
	}
	return rpc.ListFlows(ctx, userID, limit)
}

// Withdraw 扣减余额，返回与历史 WithdrawResponse 一致的结构。
func Withdraw(ctx context.Context, userID int64, amount string) (*wallet.WithdrawInfo, error) {
	amount = strings.TrimSpace(amount)
	if userID <= 0 || amount == "" {
		return nil, werror.ParamsError
	}

	w, flow, err := rpc.Withdraw(ctx, userID, amount)
	if err != nil {
		return nil, err
	}
	return &wallet.WithdrawInfo{
		UserId:          userID,
		WithdrawAmount:  flow.GetAmount(),
		AvailableAmount: w.GetAvailableAmount(),
		FlowType:        constdef.FlowTypeWithdrawOut,
		Message:         constdef.MessageWithdrawOK,
	}, nil
}

// HandlePaymentPaid 在支付成功时记录买家的托管入账流水。
func HandlePaymentPaid(ctx context.Context, buyerID, orderID int64, orderNo, amount string) error {
	if orderID <= 0 || buyerID <= 0 || amount == "" {
		return werror.ParamsError
	}
	return rpc.HandlePaymentPaid(ctx, buyerID, orderID, orderNo, amount)
}

// HandleOrderSettled 在买家确认收货时给卖家入账。
func HandleOrderSettled(ctx context.Context, sellerID, orderID int64, orderNo, amount string) error {
	if orderID <= 0 || sellerID <= 0 || amount == "" {
		return werror.ParamsError
	}
	return rpc.HandleOrderSettled(ctx, sellerID, orderID, orderNo, amount)
}
