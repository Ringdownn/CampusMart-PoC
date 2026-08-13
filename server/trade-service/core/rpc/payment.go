package rpc

import (
	"context"

	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
	"campusmart/trade-service/kitex_gen/payment"
	"campusmart/trade-service/kitex_gen/payment/paymentservice"
)

var paymentCli paymentservice.Client

func MustInitPaymentService() {
	opts, err := bootstrap.NewClientOptions("payment-service", config.Env("PAYMENT_SERVICE_ADDR", ""))
	if err != nil {
		panic("init payment-service client failed: " + err.Error())
	}
	cli, err := paymentservice.NewClient("payment-service", opts...)
	if err != nil {
		panic("init payment-service client failed: " + err.Error())
	}
	paymentCli = cli
	logs.Info("[trade-service] payment-service client ready")
}

// CreatePayment 替代原先的 HTTP POST /internal/payments 调用。
func CreatePayment(ctx context.Context, orderID int64, orderNo string, buyerID int64, amount string) error {
	resp, err := paymentCli.CreatePayment(ctx, &payment.CreatePaymentReq{
		OrderId: orderID,
		OrderNo: orderNo,
		BuyerId: buyerID,
		Amount:  amount,
	})
	if err != nil {
		logs.CtxError(ctx, "[CreatePayment] rpc failed, orderID=%d, err=%v", orderID, err)
		return err
	}
	return werror.GetErrorFromBaseResp(resp.GetBase())
}

// ClosePayment 替代原先的 HTTP POST /internal/payments/:orderId/close 调用。
func ClosePayment(ctx context.Context, orderID int64) error {
	resp, err := paymentCli.ClosePayment(ctx, &payment.ClosePaymentReq{OrderId: orderID})
	if err != nil {
		logs.CtxWarn(ctx, "[ClosePayment] rpc failed, orderID=%d, err=%v", orderID, err)
		return err
	}
	return werror.GetErrorFromBaseResp(resp.GetBase())
}
