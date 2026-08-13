package rpc

import (
	"context"

	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
	"campusmart/wallet-service/kitex_gen/wallet"
	"campusmart/wallet-service/kitex_gen/wallet_storage"
	"campusmart/wallet-service/kitex_gen/wallet_storage/walletstorageservice"
)

var walletStorageCli walletstorageservice.Client

func MustInitWalletStorage() {
	opts, err := bootstrap.NewClientOptions("wallet-storage", config.Env("WALLET_STORAGE_ADDR", ""))
	if err != nil {
		panic("init wallet-storage client failed: " + err.Error())
	}
	cli, err := walletstorageservice.NewClient("wallet-storage", opts...)
	if err != nil {
		panic("init wallet-storage client failed: " + err.Error())
	}
	walletStorageCli = cli
	logs.Info("[wallet-service] wallet-storage client ready")
}

func GetOrCreate(ctx context.Context, userID int64) (*wallet.Wallet, error) {
	resp, err := walletStorageCli.GetOrCreate(ctx, &wallet_storage.GetOrCreateReq{UserId: userID})
	if err != nil {
		logs.CtxError(ctx, "[GetOrCreate] rpc failed, userID=%d, err=%v", userID, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetWallet(), nil
}

func ListFlows(ctx context.Context, userID int64, limit int32) ([]*wallet.WalletFlow, error) {
	resp, err := walletStorageCli.ListFlows(ctx, &wallet_storage.ListFlowsReq{UserId: userID, Limit: limit})
	if err != nil {
		logs.CtxError(ctx, "[ListFlows] rpc failed, userID=%d, err=%v", userID, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetFlows(), nil
}

func Withdraw(ctx context.Context, userID int64, amount string) (*wallet.Wallet, *wallet.WalletFlow, error) {
	resp, err := walletStorageCli.Withdraw(ctx, &wallet_storage.WithdrawReq{UserId: userID, Amount: amount})
	if err != nil {
		logs.CtxError(ctx, "[Withdraw] rpc failed, userID=%d, err=%v", userID, err)
		return nil, nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, nil, err
	}
	return resp.GetWallet(), resp.GetFlow(), nil
}

func HandlePaymentPaid(ctx context.Context, buyerID, orderID int64, orderNo, amount string) error {
	resp, err := walletStorageCli.HandlePaymentPaid(ctx, &wallet_storage.HandlePaymentPaidReq{
		BuyerId: buyerID,
		OrderId: orderID,
		OrderNo: orderNo,
		Amount:  amount,
	})
	if err != nil {
		logs.CtxError(ctx, "[HandlePaymentPaid] rpc failed, orderID=%d, err=%v", orderID, err)
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}

func HandleOrderSettled(ctx context.Context, sellerID, orderID int64, orderNo, amount string) error {
	resp, err := walletStorageCli.HandleOrderSettled(ctx, &wallet_storage.HandleOrderSettledReq{
		SellerId: sellerID,
		OrderId:  orderID,
		OrderNo:  orderNo,
		Amount:   amount,
	})
	if err != nil {
		logs.CtxError(ctx, "[HandleOrderSettled] rpc failed, orderID=%d, err=%v", orderID, err)
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}
