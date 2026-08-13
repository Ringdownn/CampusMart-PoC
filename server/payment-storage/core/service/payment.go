package service

import (
	"context"
	"errors"
	"time"

	"campusmart/payment-storage/core/client"
	"campusmart/payment-storage/core/constdef"
	"campusmart/payment-storage/core/model"
	"campusmart/pkg/logs"
	"campusmart/pkg/werror"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CreatePayment 插入支付单，order_id 冲突时忽略，
// 这样同一订单重复调用 createPayment 仍然幂等。
func CreatePayment(ctx context.Context, p *model.Payment) error {
	if p == nil {
		return werror.ParamsError
	}
	err := client.DB().WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "order_id"}}, DoNothing: true}).
		Create(p).Error
	if err != nil {
		logs.CtxError(ctx, "[CreatePayment] insert failed, orderID=%d, err=%v", p.OrderID, err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}

// GetByOrderID 在该订单没有支付单时返回 (nil, nil)。
func GetByOrderID(ctx context.Context, orderID int64) (*model.Payment, error) {
	return findPayment(ctx, "order_id = ? AND is_deleted = 0", orderID)
}

// GetByPayNo 按支付宝的 out_trade_no 查支付单。
func GetByPayNo(ctx context.Context, payNo string) (*model.Payment, error) {
	return findPayment(ctx, "pay_no = ? AND is_deleted = 0", payNo)
}

func findPayment(ctx context.Context, where string, args ...interface{}) (*model.Payment, error) {
	var p model.Payment
	err := client.DB().WithContext(ctx).Where(where, args...).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		logs.CtxError(ctx, "[findPayment] query failed, where=%s, err=%v", where, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return &p, nil
}

// MarkSuccess 在行锁保护下把 WAIT_PAY 改成 SUCCESS。
// pay_no 不存在时 found 为 false；支付单已结算时 updated 为 false，
// 因此支付宝重复回调是安全的。
func MarkSuccess(ctx context.Context, payNo, alipayTradeNo, notifyBody string) (p *model.Payment, updated, found bool, err error) {
	var result *model.Payment

	txErr := client.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var payment model.Payment
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("pay_no = ? AND is_deleted = 0", payNo).
			First(&payment).Error; err != nil {
			return err
		}

		if payment.Status != constdef.PaymentStatusWaitPay {
			result = &payment
			return nil
		}

		now := time.Now()
		res := tx.Model(&model.Payment{}).
			Where("id = ? AND status = ?", payment.ID, constdef.PaymentStatusWaitPay).
			Updates(map[string]interface{}{
				"status":          constdef.PaymentStatusSuccess,
				"alipay_trade_no": alipayTradeNo,
				"notify_body":     notifyBody,
				"paid_at":         now,
				"update_time":     now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 1 {
			payment.Status = constdef.PaymentStatusSuccess
			payment.AlipayTradeNo = alipayTradeNo
			payment.NotifyBody = notifyBody
			payment.PaidAt = &now
			payment.UpdateTime = now
			updated = true
		}
		result = &payment
		return nil
	})

	if errors.Is(txErr, gorm.ErrRecordNotFound) {
		return nil, false, false, nil
	}
	if txErr != nil {
		logs.CtxError(ctx, "[MarkSuccess] failed, payNo=%s, err=%v", payNo, txErr)
		return nil, false, false, werror.DataError.WithCustomMessage(txErr.Error())
	}
	return result, updated, true, nil
}

// ClosePayment 把 WAIT_PAY 改成 CLOSED。没有匹配记录时 closed 为 false。
func ClosePayment(ctx context.Context, orderID int64) (bool, error) {
	now := time.Now()
	res := client.DB().WithContext(ctx).Model(&model.Payment{}).
		Where("order_id = ? AND status = ? AND is_deleted = 0", orderID, constdef.PaymentStatusWaitPay).
		Updates(map[string]interface{}{
			"status":      constdef.PaymentStatusClosed,
			"closed_at":   now,
			"update_time": now,
		})
	if res.Error != nil {
		logs.CtxError(ctx, "[ClosePayment] failed, orderID=%d, err=%v", orderID, res.Error)
		return false, werror.DataError.WithCustomMessage(res.Error.Error())
	}
	return res.RowsAffected == 1, nil
}
