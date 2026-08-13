namespace go trade_storage
include "common.thrift"
include "trade.thrift"

struct CreateOrderReq {
    1: i64 goodsId
    2: i64 buyerId
    3: i64 sellerId
    4: string amount
    5: string orderNo
    6: string payExpireAt
}

struct CreateOrderResp {
    1: common.BaseResp base
    2: trade.Order order
}

struct GetByIDReq {
    1: i64 orderId
}

struct GetOrderResp {
    1: common.BaseResp base
    2: trade.Order order
    3: bool found
}

struct ListByBuyerReq {
    1: i64 buyerId
}

struct ListBySellerReq {
    1: i64 sellerId
}

struct ListOrdersResp {
    1: common.BaseResp base
    2: list<trade.Order> orders
}

struct LatestByGoodsReq {
    1: i64 goodsId
    2: i64 buyerId
    3: i64 sellerId
}

struct CancelReq {
    1: i64 orderId
    2: string reason
}

struct CancelResp {
    1: common.BaseResp base
    2: trade.Order order
    3: bool updated
}

struct MarkPaidReq {
    1: i64 orderId
    2: string eventBody
}

struct MarkPaidResp {
    1: common.BaseResp base
    2: trade.Order order
    3: bool updated
}

struct SettleReq {
    1: i64 orderId
    2: string payload
}

struct SettleResp {
    1: common.BaseResp base
    2: trade.Order order
    3: bool updated
}

struct OutboxEvent {
    1: i64 id
    2: string eventId
    3: string eventType
    4: string routingKey
    5: string payload
    6: string status
}

struct ListOutboxReq {
    1: i32 limit
}

struct ListOutboxResp {
    1: common.BaseResp base
    2: list<OutboxEvent> events
}

struct OutboxIDReq {
    1: i64 id
}

service TradeStorageService {
    CreateOrderResp CreateOrder(1: CreateOrderReq req)
    GetOrderResp GetByID(1: GetByIDReq req)
    ListOrdersResp ListByBuyer(1: ListByBuyerReq req)
    ListOrdersResp ListBySeller(1: ListBySellerReq req)
    GetOrderResp LatestByGoods(1: LatestByGoodsReq req)
    CancelResp CancelCreated(1: CancelReq req)
    MarkPaidResp MarkPaid(1: MarkPaidReq req)
    SettleResp SettlePaid(1: SettleReq req)
    ListOutboxResp ListPendingOutbox(1: ListOutboxReq req)
    common.BaseResp MarkOutboxSent(1: OutboxIDReq req)
    common.BaseResp MarkOutboxFailed(1: OutboxIDReq req)
}
