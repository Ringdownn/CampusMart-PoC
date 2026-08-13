package rpc

import (
	"context"

	"campusmart/payment-service/kitex_gen/payment"
	"campusmart/payment-service/kitex_gen/payment_storage"
	"campusmart/payment-service/kitex_gen/payment_storage/paymentstorageservice"
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
)

var paymentStorageCli paymentstorageservice.Client

func MustInitPaymentStorage() {
	opts, err := bootstrap.NewClientOptions("payment-storage", config.Env("PAYMENT_STORAGE_ADDR", ""))
	if err != nil {
		panic("init payment-storage client failed: " + err.Error())
	}
	cli, err := paymentstorageservice.NewClient("payment-storage", opts...)
	if err != nil {
		panic("init payment-storage client failed: " + err.Error())
	}
	paymentStorageCli = cli
	logs.Info("[payment-service] payment-storage client ready")
}

// CreatePayment 按 order_id 幂等，返回落库后的记录。
func CreatePayment(ctx context.Context, p *payment.Payment) (*payment.Payment, error) {
	resp, err := paymentStorageCli.CreatePayment(ctx, &payment_storage.CreatePaymentReq{Payment: p})
	if err != nil {
		logs.CtxError(ctx, "[CreatePayment] rpc failed, orderID=%d, err=%v", p.GetOrderId(), err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	if !resp.GetFound() {
		return nil, nil
	}
	return resp.GetPayment(), nil
}

// GetByOrderID 在该订单没有支付单时返回 (nil, nil)。
func GetByOrderID(ctx context.Context, orderID int64) (*payment.Payment, error) {
	resp, err := paymentStorageCli.GetByOrderID(ctx, &payment_storage.GetByOrderIDReq{OrderId: orderID})
	if err != nil {
		logs.CtxError(ctx, "[GetByOrderID] rpc failed, orderID=%d, err=%v", orderID, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	if !resp.GetFound() {
		return nil, nil
	}
	return resp.GetPayment(), nil
}

// GetByPayNo 在支付宝 out_trade_no 未知时返回 (nil, nil)。
func GetByPayNo(ctx context.Context, payNo string) (*payment.Payment, error) {
	resp, err := paymentStorageCli.GetByPayNo(ctx, &payment_storage.GetByPayNoReq{PayNo: payNo})
	if err != nil {
		logs.CtxError(ctx, "[GetByPayNo] rpc failed, payNo=%s, err=%v", payNo, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	if !resp.GetFound() {
		return nil, nil
	}
	return resp.GetPayment(), nil
}

// MarkSuccess 把 WAIT_PAY 改成 SUCCESS。回调重放时 updated 为 false。
func MarkSuccess(ctx context.Context, payNo, alipayTradeNo, notifyBody string) (p *payment.Payment, updated, found bool, err error) {
	resp, err := paymentStorageCli.MarkSuccess(ctx, &payment_storage.MarkSuccessReq{
		PayNo:         payNo,
		AlipayTradeNo: alipayTradeNo,
		NotifyBody:    notifyBody,
	})
	if err != nil {
		logs.CtxError(ctx, "[MarkSuccess] rpc failed, payNo=%s, err=%v", payNo, err)
		return nil, false, false, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, false, false, err
	}
	return resp.GetPayment(), resp.GetUpdated(), resp.GetFound(), nil
}

func ClosePayment(ctx context.Context, orderID int64) (bool, error) {
	resp, err := paymentStorageCli.ClosePayment(ctx, &payment_storage.CloseReq{OrderId: orderID})
	if err != nil {
		logs.CtxError(ctx, "[ClosePayment] rpc failed, orderID=%d, err=%v", orderID, err)
		return false, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return false, err
	}
	return resp.GetClosed(), nil
}

func UpsertBind(ctx context.Context, bind *payment.AlipayBind) (*payment.AlipayBind, error) {
	resp, err := paymentStorageCli.UpsertBind(ctx, &payment_storage.UpsertBindReq{Bind: bind})
	if err != nil {
		logs.CtxError(ctx, "[UpsertBind] rpc failed, userID=%d, err=%v", bind.GetUserId(), err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetBind(), nil
}

// GetBind 在用户没有绑定时返回 (nil, nil)。
func GetBind(ctx context.Context, userID int64) (*payment.AlipayBind, error) {
	resp, err := paymentStorageCli.GetBind(ctx, &payment_storage.GetBindReq{UserId: userID})
	if err != nil {
		logs.CtxError(ctx, "[GetBind] rpc failed, userID=%d, err=%v", userID, err)
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	if !resp.GetFound() {
		return nil, nil
	}
	return resp.GetBind(), nil
}

func DeleteBind(ctx context.Context, userID int64) error {
	resp, err := paymentStorageCli.DeleteBind(ctx, &payment_storage.DeleteBindReq{UserId: userID})
	if err != nil {
		logs.CtxError(ctx, "[DeleteBind] rpc failed, userID=%d, err=%v", userID, err)
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}

func CreateOutbox(ctx context.Context, event *payment_storage.OutboxEvent) error {
	resp, err := paymentStorageCli.CreateOutbox(ctx, &payment_storage.CreateOutboxReq{Event: event})
	if err != nil {
		logs.CtxError(ctx, "[CreateOutbox] rpc failed, eventID=%s, err=%v", event.GetEventId(), err)
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}

func ListPendingOutbox(ctx context.Context, limit int32) ([]*payment_storage.OutboxEvent, error) {
	resp, err := paymentStorageCli.ListPendingOutbox(ctx, &payment_storage.ListOutboxReq{Limit: limit})
	if err != nil {
		return nil, err
	}
	if err := werror.GetErrorFromBaseResp(resp.GetBase()); err != nil {
		return nil, err
	}
	return resp.GetEvents(), nil
}

func MarkOutboxSent(ctx context.Context, id int64) error {
	resp, err := paymentStorageCli.MarkOutboxSent(ctx, &payment_storage.OutboxIDReq{Id: id})
	if err != nil {
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}

func MarkOutboxFailed(ctx context.Context, id int64) error {
	resp, err := paymentStorageCli.MarkOutboxFailed(ctx, &payment_storage.OutboxIDReq{Id: id})
	if err != nil {
		return err
	}
	return werror.GetErrorFromBaseResp(resp)
}
