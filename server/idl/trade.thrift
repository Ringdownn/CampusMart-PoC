namespace go trade
include "common.thrift"

struct Order {
    1: i64 orderId (go.tag = 'json:"orderId"')
    2: string orderNo (go.tag = 'json:"orderNo"')
    3: i64 goodsId (go.tag = 'json:"goodsId"')
    4: i64 buyerId (go.tag = 'json:"buyerId"')
    5: i64 sellerId (go.tag = 'json:"sellerId"')
    6: string amount (go.tag = 'json:"amount"')
    7: string status (go.tag = 'json:"status"')
    8: string payExpireAt (go.tag = 'json:"payExpireAt"')
    9: string paidAt (go.tag = 'json:"paidAt"')
    10: string settledAt (go.tag = 'json:"settledAt"')
    11: string cancelledAt (go.tag = 'json:"cancelledAt"')
    12: string cancelReason (go.tag = 'json:"cancelReason"')
    13: string createTime (go.tag = 'json:"createTime"')
    14: string updateTime (go.tag = 'json:"updateTime"')
}

struct CreateOrderReq {
    1: i64 goodsId
}

struct CreateOrderResp {
    1: common.BaseResp base
    2: Order order
}

struct OrderIDReq {
    1: i64 orderId
}

struct GetOrderResp {
    1: common.BaseResp base
    2: Order order
    3: bool found
}

struct ListOrdersResp {
    1: common.BaseResp base
    2: list<Order> orders
}

struct ByGoodsReq {
    1: i64 goodsId
    2: i64 buyerId
    3: i64 sellerId
}

struct CancelReq {
    1: i64 orderId
    2: string reason
}

service TradeService {
    CreateOrderResp CreateOrder(1: CreateOrderReq req)
    ListOrdersResp BuyerOrders()
    ListOrdersResp SellerOrders()
    GetOrderResp LatestOrderByGoods(1: ByGoodsReq req)
    GetOrderResp GetOrder(1: OrderIDReq req)
    common.BaseResp CancelOrder(1: CancelReq req)
    common.BaseResp ConfirmReceipt(1: OrderIDReq req)
}
