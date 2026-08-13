package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"campusmart/payment-service/core/client"
	"campusmart/payment-service/core/client/alipay"
	"campusmart/payment-service/core/constdef"
	"campusmart/payment-service/core/model"
	"campusmart/payment-service/core/rpc"
	"campusmart/payment-service/kitex_gen/payment"
	"campusmart/payment-service/kitex_gen/payment_storage"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
)

var amountPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

// CreatePayment 由 trade-service 在下单成功后立即调用。它是幂等的：
// 该订单已有支付单时直接原样返回。
func CreatePayment(ctx context.Context, orderID int64, orderNo string, buyerID int64, amount string) (*payment.CreatePaymentInfo, error) {
	amount = normalizeAmount(amount)
	if orderID <= 0 || strings.TrimSpace(orderNo) == "" || buyerID <= 0 || !validAmount(amount) {
		return nil, werror.PaymentParamError
	}

	existing, err := rpc.GetByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return toCreateInfo(existing), nil
	}

	stored, err := rpc.CreatePayment(ctx, &payment.Payment{
		OrderId: orderID,
		OrderNo: strings.TrimSpace(orderNo),
		PayNo:   newPaymentNo(),
		BuyerId: buyerID,
		Amount:  amount,
		Channel: constdef.PaymentChannelAlipaySandbox,
		Status:  constdef.PaymentStatusWaitPay,
	})
	if err != nil {
		return nil, err
	}
	if stored == nil {
		return nil, werror.PaymentNotFound
	}
	return toCreateInfo(stored), nil
}

// BuildAlipayOrderString 返回 Android SDK 提交给支付宝的签名订单串。
func BuildAlipayOrderString(ctx context.Context, orderID, currentUserID int64) (*payment.AlipayPayInfo, error) {
	p, err := rpc.GetByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, werror.PaymentNotFound
	}
	if p.GetBuyerId() != currentUserID {
		return nil, werror.PaymentForbidden
	}
	if p.GetStatus() != constdef.PaymentStatusWaitPay {
		return nil, werror.PaymentNotPayable
	}

	bind, err := rpc.GetBind(ctx, currentUserID)
	if err != nil {
		return nil, err
	}
	if bind == nil {
		return nil, werror.AlipayNotBound
	}

	cli, cliErr := client.Alipay()
	if cliErr != nil || cli == nil {
		return nil, werror.AlipayConfigError
	}
	orderString, err := cli.BuildAppPayOrder(alipay.AppPayOrder{
		OutTradeNo:  p.GetPayNo(),
		Subject:     constdef.SubjectPrefix + p.GetOrderNo(),
		TotalAmount: p.GetAmount(),
		Body:        constdef.OrderBody,
	})
	if err != nil {
		logs.CtxError(ctx, "[BuildAlipayOrderString] sign failed, orderID=%d, err=%v", orderID, err)
		return nil, werror.ServiceError.WithCustomMessage(err.Error())
	}

	return &payment.AlipayPayInfo{
		OrderId:     p.GetOrderId(),
		OrderNo:     p.GetOrderNo(),
		PayNo:       p.GetPayNo(),
		OrderString: orderString,
	}, nil
}

// HandleAlipayNotify 在结算前校验回调签名和金额。
// 遇到非终态的交易状态时返回 false 但不报错，
// 这样调用方仍会回 "success" 让支付宝停止重试。
func HandleAlipayNotify(ctx context.Context, params map[string]string, rawBody string) (bool, error) {
	outTradeNo := strings.TrimSpace(params["out_trade_no"])
	tradeNo := strings.TrimSpace(params["trade_no"])
	totalAmount := normalizeAmount(params["total_amount"])
	tradeStatus := params["trade_status"]
	appID := params["app_id"]

	if outTradeNo == "" || tradeNo == "" || !validAmount(totalAmount) {
		return false, werror.PaymentParamError
	}
	if tradeStatus != constdef.TradeStatusSuccess && tradeStatus != constdef.TradeStatusFinished {
		return false, nil
	}
	if appID != client.AlipayAppID() {
		return false, werror.PaymentParamError
	}

	cli, cliErr := client.Alipay()
	if cliErr != nil || cli == nil {
		return false, werror.AlipayConfigError
	}
	if !cli.VerifyNotify(params) {
		logs.CtxWarn(ctx, "[HandleAlipayNotify] signature verification failed, payNo=%s", outTradeNo)
		return false, werror.PaymentParamError
	}

	current, err := rpc.GetByPayNo(ctx, outTradeNo)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, werror.PaymentNotFound
	}
	// 入账前先挡掉被篡改或对不上的金额。
	if current.GetAmount() != totalAmount {
		logs.CtxError(ctx, "[HandleAlipayNotify] amount mismatch, payNo=%s, stored=%s, notified=%s",
			outTradeNo, current.GetAmount(), totalAmount)
		return false, werror.PaymentParamError
	}

	p, updated, found, err := rpc.MarkSuccess(ctx, outTradeNo, tradeNo, rawBody)
	if err != nil {
		return false, err
	}
	if !found || p == nil {
		return false, werror.PaymentNotFound
	}
	if updated {
		if err := createPaymentPaidOutbox(ctx, p); err != nil {
			return false, err
		}
	}
	return true, nil
}

// ClosePayment 在订单取消或超时时调用。
func ClosePayment(ctx context.Context, orderID int64) (*payment.ClosePaymentInfo, error) {
	if orderID <= 0 {
		return nil, werror.PaymentParamError
	}
	closed, err := rpc.ClosePayment(ctx, orderID)
	if err != nil {
		return nil, err
	}

	status := constdef.PaymentStatusClosed
	if !closed {
		// 没有发生状态流转，如实返回支付单当前的状态。
		p, err := rpc.GetByOrderID(ctx, orderID)
		if err != nil {
			return nil, err
		}
		if p == nil {
			return nil, werror.PaymentNotFound
		}
		status = p.GetStatus()
	}
	return &payment.ClosePaymentInfo{OrderId: orderID, Closed: closed, Status: status}, nil
}

// createPaymentPaidOutbox 把 payment.paid 写进支付库的 outbox，
// 保证"已结算但还没发出"这个窗口崩溃时事件不丢。
func createPaymentPaidOutbox(ctx context.Context, p *payment.Payment) error {
	eventID := fmt.Sprintf("payment-paid-%s", p.GetPayNo())
	payload, err := json.Marshal(model.PaymentPaidEvent{
		EventID:       eventID,
		OrderID:       p.GetOrderId(),
		OrderNo:       p.GetOrderNo(),
		PayNo:         p.GetPayNo(),
		BuyerID:       p.GetBuyerId(),
		Amount:        p.GetAmount(),
		AlipayTradeNo: p.GetAlipayTradeNo(),
	})
	if err != nil {
		return werror.ServiceError.WithCustomMessage(err.Error())
	}
	return rpc.CreateOutbox(ctx, &payment_storage.OutboxEvent{
		EventId:    eventID,
		EventType:  constdef.EventPaymentPaid,
		RoutingKey: constdef.EventPaymentPaid,
		Payload:    string(payload),
	})
}

func toCreateInfo(p *payment.Payment) *payment.CreatePaymentInfo {
	return &payment.CreatePaymentInfo{
		OrderId: p.GetOrderId(),
		OrderNo: p.GetOrderNo(),
		PayNo:   p.GetPayNo(),
		Status:  p.GetStatus(),
		Amount:  p.GetAmount(),
	}
}

func newPaymentNo() string {
	now := time.Now()
	return "PAY" + now.Format("20060102150405") + strconv.FormatInt(now.UnixNano()%1_000_000, 10)
}

// normalizeAmount 把 "12" 补成 "12.00"，"12.3" 补成 "12.30"。
func normalizeAmount(amount string) string {
	amount = strings.TrimSpace(amount)
	if amount == "" {
		return amount
	}
	if !strings.Contains(amount, ".") {
		return amount + ".00"
	}
	parts := strings.SplitN(amount, ".", 2)
	if len(parts[1]) == 1 {
		return amount + "0"
	}
	return amount
}

func validAmount(amount string) bool {
	return amountPattern.MatchString(amount) && amount != "0.00"
}
