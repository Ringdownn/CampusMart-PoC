namespace go payment
include "common.thrift"

struct Payment {
    1: i64 id (go.tag = 'json:"id"')
    2: i64 orderId (go.tag = 'json:"orderId"')
    3: string orderNo (go.tag = 'json:"orderNo"')
    4: string payNo (go.tag = 'json:"payNo"')
    5: i64 buyerId (go.tag = 'json:"buyerId"')
    6: string amount (go.tag = 'json:"amount"')
    7: string channel (go.tag = 'json:"channel"')
    8: string status (go.tag = 'json:"status"')
    9: string alipayTradeNo (go.tag = 'json:"alipayTradeNo,omitempty"')
    10: string paidAt (go.tag = 'json:"paidAt,omitempty"')
    11: string closedAt (go.tag = 'json:"closedAt,omitempty"')
    12: string createTime (go.tag = 'json:"createTime"')
    13: string updateTime (go.tag = 'json:"updateTime"')
}

struct AlipayBind {
    1: i64 id (go.tag = 'json:"id"')
    2: i64 userId (go.tag = 'json:"userId"')
    3: string alipayUserId (go.tag = 'json:"alipayUserId"')
    4: string alipayLoginId (go.tag = 'json:"alipayLoginId,omitempty"')
    5: string nickname (go.tag = 'json:"nickname,omitempty"')
    6: string bindTime (go.tag = 'json:"bindTime"')
}

struct BindMockReq {
    1: string alipayUserId
    2: string alipayLoginId
    3: string nickname
}

// AlipayBindInfo mirrors the legacy AlipayBindResponse JSON body: an unbound user
// gets {"bound":false} with the other fields omitted.
struct AlipayBindInfo {
    1: bool bound (go.tag = 'json:"bound"')
    2: string alipayUserId (go.tag = 'json:"alipayUserId,omitempty"')
    3: string alipayLoginId (go.tag = 'json:"alipayLoginId,omitempty"')
    4: string nickname (go.tag = 'json:"nickname,omitempty"')
}

struct BindResp {
    1: common.BaseResp base
    2: AlipayBindInfo bindInfo
}

struct GetBindByUserReq {
    1: i64 userId
}

struct CreatePaymentReq {
    1: i64 orderId
    2: string orderNo
    3: i64 buyerId
    4: string amount
}

// CreatePaymentInfo mirrors the legacy CreatePaymentResponse JSON body.
struct CreatePaymentInfo {
    1: i64 orderId (go.tag = 'json:"orderId"')
    2: string orderNo (go.tag = 'json:"orderNo"')
    3: string payNo (go.tag = 'json:"payNo"')
    4: string status (go.tag = 'json:"status"')
    5: string amount (go.tag = 'json:"amount"')
}

struct CreatePaymentResp {
    1: common.BaseResp base
    2: CreatePaymentInfo createInfo
}

struct ClosePaymentReq {
    1: i64 orderId
}

// ClosePaymentInfo mirrors the legacy ClosePaymentResponse JSON body.
struct ClosePaymentInfo {
    1: i64 orderId (go.tag = 'json:"orderId"')
    2: bool closed (go.tag = 'json:"closed"')
    3: string status (go.tag = 'json:"status"')
}

struct ClosePaymentResp {
    1: common.BaseResp base
    2: ClosePaymentInfo closeInfo
}

struct PayAlipayReq {
    1: i64 orderId
}

// AlipayPayInfo mirrors the legacy AlipayPayResponse JSON body.
struct AlipayPayInfo {
    1: i64 orderId (go.tag = 'json:"orderId"')
    2: string orderNo (go.tag = 'json:"orderNo"')
    3: string payNo (go.tag = 'json:"payNo"')
    4: string orderString (go.tag = 'json:"orderString"')
}

struct PayAlipayResp {
    1: common.BaseResp base
    2: AlipayPayInfo payInfo
}

// AlipayNotifyReq carries the raw alipay callback form so the signature can be
// verified inside payment-service.
struct AlipayNotifyReq {
    1: map<string, string> params
    2: string rawBody
}

struct AlipayNotifyResp {
    1: common.BaseResp base
    2: bool success
}

service PaymentService {
    BindResp BindMock(1: BindMockReq req)
    BindResp GetBind()
    common.BaseResp Unbind()
    BindResp InternalGetBind(1: GetBindByUserReq req)
    CreatePaymentResp CreatePayment(1: CreatePaymentReq req)
    ClosePaymentResp ClosePayment(1: ClosePaymentReq req)
    PayAlipayResp BuildAlipayOrderString(1: PayAlipayReq req)
    AlipayNotifyResp AlipayNotify(1: AlipayNotifyReq req)
}
