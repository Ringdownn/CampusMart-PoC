package service

import (
	"context"
	"errors"
	"time"

	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
	"campusmart/wallet-storage/core/client"
	"campusmart/wallet-storage/core/constdef"
	"campusmart/wallet-storage/core/model"
	"campusmart/wallet-storage/core/util"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GetOrCreate 返回用户钱包，不存在时惰性创建一条零余额记录。
func GetOrCreate(ctx context.Context, userID int64) (*model.UserWallet, error) {
	if userID <= 0 {
		return nil, werror.ParamsError
	}
	var w model.UserWallet
	err := client.DB().WithContext(ctx).Where("user_id = ? AND is_deleted = 0", userID).First(&w).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		w = model.UserWallet{
			UserID:          userID,
			AvailableAmount: constdef.ZeroAmount,
			FrozenAmount:    constdef.ZeroAmount,
		}
		if err := client.DB().WithContext(ctx).Create(&w).Error; err != nil {
			logs.CtxError(ctx, "[GetOrCreate] create failed, userID=%d, err=%v", userID, err)
			return nil, werror.DataError.WithCustomMessage(err.Error())
		}
		return &w, nil
	}
	if err != nil {
		logs.CtxError(ctx, "[GetOrCreate] query failed, userID=%d, err=%v", userID, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return &w, nil
}

func ListFlows(ctx context.Context, userID int64, limit int) ([]*model.WalletFlow, error) {
	if userID <= 0 {
		return nil, werror.ParamsError
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var flows []*model.WalletFlow
	err := client.DB().WithContext(ctx).
		Where("user_id = ? AND is_deleted = 0", userID).
		Order("id DESC").
		Limit(limit).
		Find(&flows).Error
	if err != nil {
		logs.CtxError(ctx, "[ListFlows] query failed, userID=%d, err=%v", userID, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return flows, nil
}

// lockWallet 用 FOR UPDATE 取钱包行，不存在时先创建。
func lockWallet(tx *gorm.DB, userID int64) (*model.UserWallet, error) {
	var w model.UserWallet
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ? AND is_deleted = 0", userID).
		First(&w).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		w = model.UserWallet{
			UserID:          userID,
			AvailableAmount: constdef.ZeroAmount,
			FrozenAmount:    constdef.ZeroAmount,
		}
		if err := tx.Create(&w).Error; err != nil {
			return nil, err
		}
		return &w, nil
	}
	if err != nil {
		return nil, err
	}
	return &w, nil
}

// Withdraw 扣减可用余额并追加一条 WITHDRAW_OUT 流水。
func Withdraw(ctx context.Context, userID int64, amount string) (*model.UserWallet, *model.WalletFlow, error) {
	if userID <= 0 || amount == "" {
		return nil, nil, werror.ParamsError
	}

	var updatedWallet *model.UserWallet
	var createdFlow *model.WalletFlow

	err := client.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		w, err := lockWallet(tx, userID)
		if err != nil {
			return err
		}
		current, err := util.AmountToCents(w.AvailableAmount)
		if err != nil {
			return err
		}
		withdrawCents, err := util.AmountToCents(amount)
		if err != nil || withdrawCents <= 0 {
			return werror.WithdrawAmountInvalid
		}
		if current < withdrawCents {
			return werror.InsufficientBalance
		}

		balanceAfter := current - withdrawCents
		if err := tx.Model(&model.UserWallet{}).
			Where("id = ?", w.ID).
			Updates(map[string]interface{}{
				"available_amount": util.CentsToAmount(balanceAfter),
				"update_time":      time.Now(),
			}).Error; err != nil {
			return err
		}

		flow := &model.WalletFlow{
			UserID:       userID,
			FlowNo:       util.NewFlowNo("WD"),
			FlowType:     constdef.FlowTypeWithdrawOut,
			Amount:       util.CentsToAmount(withdrawCents),
			BalanceAfter: util.CentsToAmount(balanceAfter),
			Remark:       constdef.RemarkWithdraw,
		}
		if err := tx.Create(flow).Error; err != nil {
			return err
		}

		w.AvailableAmount = util.CentsToAmount(balanceAfter)
		updatedWallet = w
		createdFlow = flow
		return nil
	})
	if err != nil {
		if errors.Is(err, werror.WithdrawAmountInvalid) || errors.Is(err, werror.InsufficientBalance) {
			return nil, nil, err
		}
		logs.CtxError(ctx, "[Withdraw] failed, userID=%d, err=%v", userID, err)
		return nil, nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return updatedWallet, createdFlow, nil
}

// HandlePaymentPaid 记录买家的托管入账流水。
// uk_order_flow_type 唯一索引保证 payment.paid 重投时是幂等的。
func HandlePaymentPaid(ctx context.Context, buyerID, orderID int64, orderNo, amount string) error {
	if orderID <= 0 || buyerID <= 0 || amount == "" {
		return werror.ParamsError
	}
	return createOrderFlowIfAbsent(ctx, buyerID, orderID, orderNo, constdef.FlowTypeEscrowIn, amount, constdef.RemarkEscrowIn)
}

// HandleOrderSettled 给卖家入账并追加一条 SELLER_INCOME 流水。
func HandleOrderSettled(ctx context.Context, sellerID, orderID int64, orderNo, amount string) error {
	if orderID <= 0 || sellerID <= 0 || amount == "" {
		return werror.ParamsError
	}

	err := client.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		w, err := lockWallet(tx, sellerID)
		if err != nil {
			return err
		}
		current, err := util.AmountToCents(w.AvailableAmount)
		if err != nil {
			return err
		}
		income, err := util.AmountToCents(amount)
		if err != nil {
			return err
		}
		balanceAfter := current + income

		if err := tx.Model(&model.UserWallet{}).
			Where("id = ?", w.ID).
			Updates(map[string]interface{}{
				"available_amount": util.CentsToAmount(balanceAfter),
				"update_time":      time.Now(),
			}).Error; err != nil {
			return err
		}

		orderIDVal, orderNoVal := orderID, orderNo
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.WalletFlow{
			UserID:       sellerID,
			OrderID:      &orderIDVal,
			OrderNo:      &orderNoVal,
			FlowNo:       util.NewFlowNo("WF"),
			FlowType:     constdef.FlowTypeSellerIncome,
			Amount:       amount,
			BalanceAfter: util.CentsToAmount(balanceAfter),
			Remark:       constdef.RemarkSellerIncome,
		}).Error
	})
	if err != nil {
		logs.CtxError(ctx, "[HandleOrderSettled] failed, sellerID=%d, orderID=%d, err=%v", sellerID, orderID, err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}

func createOrderFlowIfAbsent(ctx context.Context, userID, orderID int64, orderNo, flowType, amount, remark string) error {
	orderIDVal, orderNoVal := orderID, orderNo
	err := client.DB().WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&model.WalletFlow{
			UserID:       userID,
			OrderID:      &orderIDVal,
			OrderNo:      &orderNoVal,
			FlowNo:       util.NewFlowNo("WF"),
			FlowType:     flowType,
			Amount:       amount,
			BalanceAfter: constdef.ZeroAmount,
			Remark:       remark,
		}).Error
	if err != nil {
		logs.CtxError(ctx, "[createOrderFlowIfAbsent] failed, userID=%d, orderID=%d, err=%v", userID, orderID, err)
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}
