package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"campusmart/pkg/logs"
	"campusmart/pkg/werror"
	"campusmart/trade-storage/core/client"
	"campusmart/trade-storage/core/constdef"
	"campusmart/trade-storage/core/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CreateOrder 在一个事务里插入订单和它的创建事件。
//
// 已有活跃订单占住该商品时返回 werror.GoodsAlreadyOrdered。分库前这里是靠对
// goods 行加 SELECT ... FOR UPDATE 来防重的；分库后改为下面的显式计数
// 加上 uk_active_goods 唯一索引兜底。
func CreateOrder(ctx context.Context, o *model.Order) (*model.Order, error) {
	if o == nil {
		return nil, werror.ParamsError
	}
	err := client.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var activeCount int64
		if err := tx.Model(&model.Order{}).
			Where("goods_id = ? AND status IN ?", o.GoodsID, constdef.ActiveOrderStatuses).
			Count(&activeCount).Error; err != nil {
			return err
		}
		if activeCount > 0 {
			return werror.GoodsAlreadyOrdered
		}

		o.Status = constdef.OrderStatusCreated
		if err := tx.Create(o).Error; err != nil {
			return err
		}
		return tx.Create(&model.OrderEvent{
			OrderID:   o.ID,
			OrderNo:   o.OrderNo,
			ToStatus:  constdef.OrderStatusCreated,
			EventType: constdef.EventOrderCreated,
		}).Error
	})
	if err != nil {
		if errors.Is(err, werror.GoodsAlreadyOrdered) || isDuplicateActiveGoods(err) {
			return nil, werror.GoodsAlreadyOrdered
		}
		logs.CtxError(ctx, "[CreateOrder] failed, goodsID=%d, buyerID=%d, err=%v", o.GoodsID, o.BuyerID, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return o, nil
}

// isDuplicateActiveGoods 识别 uk_active_goods 唯一索引冲突，
// 说明并发请求里有人先抢到了这个商品。
func isDuplicateActiveGoods(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "uk_active_goods") ||
		(strings.Contains(msg, "Duplicate entry") && strings.Contains(msg, "active_goods"))
}

// GetByID 在订单不存在时返回 (nil, nil)。
func GetByID(ctx context.Context, orderID int64) (*model.Order, error) {
	var o model.Order
	err := client.DB().WithContext(ctx).Where("id = ? AND is_deleted = 0", orderID).First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		logs.CtxError(ctx, "[GetByID] query failed, orderID=%d, err=%v", orderID, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return &o, nil
}

func ListByBuyer(ctx context.Context, buyerID int64) ([]*model.Order, error) {
	return listOrders(ctx, "buyer_id = ? AND is_deleted = 0", buyerID)
}

func ListBySeller(ctx context.Context, sellerID int64) ([]*model.Order, error) {
	return listOrders(ctx, "seller_id = ? AND is_deleted = 0", sellerID)
}

func listOrders(ctx context.Context, where string, args ...interface{}) ([]*model.Order, error) {
	var list []*model.Order
	err := client.DB().WithContext(ctx).Where(where, args...).Order("id DESC").Find(&list).Error
	if err != nil {
		logs.CtxError(ctx, "[listOrders] query failed, where=%s, err=%v", where, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return list, nil
}

// LatestByGoods 返回指定商品与交易双方之间最新的一笔订单。
func LatestByGoods(ctx context.Context, goodsID, buyerID, sellerID int64) (*model.Order, error) {
	var o model.Order
	err := client.DB().WithContext(ctx).
		Where("goods_id = ? AND buyer_id = ? AND seller_id = ? AND is_deleted = 0", goodsID, buyerID, sellerID).
		Order("id DESC").
		First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		logs.CtxError(ctx, "[LatestByGoods] query failed, goodsID=%d, err=%v", goodsID, err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return &o, nil
}

func lockOrder(tx *gorm.DB, orderID int64) (model.Order, error) {
	var o model.Order
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND is_deleted = 0", orderID).
		First(&o).Error
	return o, err
}

func createEvent(tx *gorm.DB, o model.Order, from, to, eventType, body string) error {
	return tx.Create(&model.OrderEvent{
		OrderID:    o.ID,
		OrderNo:    o.OrderNo,
		FromStatus: from,
		ToStatus:   to,
		EventType:  eventType,
		EventBody:  body,
	}).Error
}

// transition 执行受保护的 CREATED/PAID -> 下一状态的流转。
// 订单已处于其他状态时 updated 为 false（幂等重放）。
func transition(ctx context.Context, orderID int64, fromStatus, toStatus, eventType, eventBody string,
	extraCols func(now time.Time) map[string]interface{},
	afterUpdate func(tx *gorm.DB, o *model.Order, now time.Time) error,
) (*model.Order, bool, error) {
	var order model.Order
	updated := false

	err := client.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		order, err = lockOrder(tx, orderID)
		if err != nil {
			return err
		}
		if order.Status != fromStatus {
			return nil
		}

		now := time.Now()
		cols := map[string]interface{}{"status": toStatus, "update_time": now}
		for k, v := range extraCols(now) {
			cols[k] = v
		}

		result := tx.Model(&model.Order{}).
			Where("id = ? AND status = ?", orderID, fromStatus).
			Updates(cols)
		if result.Error != nil {
			return result.Error
		}
		updated = result.RowsAffected == 1
		if !updated {
			return nil
		}

		if err := createEvent(tx, order, fromStatus, toStatus, eventType, eventBody); err != nil {
			return err
		}
		order.Status = toStatus
		if afterUpdate != nil {
			return afterUpdate(tx, &order, now)
		}
		return nil
	})

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		logs.CtxError(ctx, "[transition] %s->%s failed, orderID=%d, err=%v", fromStatus, toStatus, orderID, err)
		return nil, false, werror.DataError.WithCustomMessage(err.Error())
	}
	return &order, updated, nil
}

func CancelCreated(ctx context.Context, orderID int64, reason string) (*model.Order, bool, error) {
	return transition(ctx, orderID,
		constdef.OrderStatusCreated, constdef.OrderStatusCancelled,
		constdef.EventOrderCancelled, reason,
		func(now time.Time) map[string]interface{} {
			return map[string]interface{}{"cancelled_at": now, "cancel_reason": reason}
		},
		func(_ *gorm.DB, o *model.Order, now time.Time) error {
			o.CancelledAt = &now
			o.CancelReason = reason
			return nil
		})
}

func MarkPaid(ctx context.Context, orderID int64, eventBody string) (*model.Order, bool, error) {
	return transition(ctx, orderID,
		constdef.OrderStatusCreated, constdef.OrderStatusPaid,
		constdef.EventPaymentPaid, eventBody,
		func(now time.Time) map[string]interface{} {
			return map[string]interface{}{"paid_at": now}
		},
		func(_ *gorm.DB, o *model.Order, now time.Time) error {
			o.PaidAt = &now
			return nil
		})
}

// SettlePaid 把 PAID 改成 SETTLED，并在同一事务里写入
// trade.order.settled 事件（事务型 outbox）。
func SettlePaid(ctx context.Context, orderID int64, payload string) (*model.Order, bool, error) {
	return transition(ctx, orderID,
		constdef.OrderStatusPaid, constdef.OrderStatusSettled,
		constdef.EventOrderSettled, payload,
		func(now time.Time) map[string]interface{} {
			return map[string]interface{}{"settled_at": now}
		},
		func(tx *gorm.DB, o *model.Order, now time.Time) error {
			o.SettledAt = &now
			return tx.Create(&model.TradeOutbox{
				EventID:    "trade-order-settled-" + o.OrderNo,
				EventType:  constdef.EventOrderSettled,
				RoutingKey: constdef.EventOrderSettled,
				Payload:    payload,
				Status:     constdef.OutboxStatusNew,
			}).Error
		})
}

func ListPendingOutbox(ctx context.Context, limit int) ([]*model.TradeOutbox, error) {
	if limit <= 0 {
		limit = 20
	}
	var events []*model.TradeOutbox
	err := client.DB().WithContext(ctx).
		Where("status = ? AND (next_retry_at IS NULL OR next_retry_at <= ?)", constdef.OutboxStatusNew, time.Now()).
		Order("id ASC").
		Limit(limit).
		Find(&events).Error
	if err != nil {
		logs.CtxError(ctx, "[ListPendingOutbox] query failed, err=%v", err)
		return nil, werror.DataError.WithCustomMessage(err.Error())
	}
	return events, nil
}

func MarkOutboxSent(ctx context.Context, id int64) error {
	err := client.DB().WithContext(ctx).Model(&model.TradeOutbox{}).
		Where("id = ? AND status = ?", id, constdef.OutboxStatusNew).
		Updates(map[string]interface{}{"status": constdef.OutboxStatusSent, "update_time": time.Now()}).Error
	if err != nil {
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}

func MarkOutboxFailed(ctx context.Context, id int64) error {
	now := time.Now()
	err := client.DB().WithContext(ctx).Model(&model.TradeOutbox{}).
		Where("id = ? AND status = ?", id, constdef.OutboxStatusNew).
		Updates(map[string]interface{}{
			"retry_count":   gorm.Expr("retry_count + 1"),
			"next_retry_at": now.Add(30 * time.Second),
			"update_time":   now,
		}).Error
	if err != nil {
		return werror.DataError.WithCustomMessage(err.Error())
	}
	return nil
}
