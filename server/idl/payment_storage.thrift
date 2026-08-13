namespace go payment_storage
include "common.thrift"
include "payment.thrift"

struct CreatePaymentReq {
    1: payment.Payment payment
}

struct GetPaymentResp {
    1: common.BaseResp base
    2: payment.Payment payment
    3: bool found
}

struct GetByOrderIDReq {
    1: i64 orderId
}

struct GetByPayNoReq {
    1: string payNo
}

// MarkSuccessReq is keyed by payNo because that is the alipay out_trade_no.
struct MarkSuccessReq {
    1: string payNo
    2: string alipayTradeNo
    3: string notifyBody
}

struct MarkSuccessResp {
    1: common.BaseResp base
    2: payment.Payment payment
    3: bool updated
    4: bool found
}

struct CloseReq {
    1: i64 orderId
}

struct CloseResp {
    1: common.BaseResp base
    2: bool closed
}

struct UpsertBindReq {
    1: payment.AlipayBind bind
}

struct GetBindReq {
    1: i64 userId
}

struct GetBindResp {
    1: common.BaseResp base
    2: payment.AlipayBind bind
    3: bool found
}

struct DeleteBindReq {
    1: i64 userId
}

struct OutboxEvent {
    1: i64 id
    2: string eventId
    3: string eventType
    4: string routingKey
    5: string payload
}

struct CreateOutboxReq {
    1: OutboxEvent event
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

service PaymentStorageService {
    GetPaymentResp CreatePayment(1: CreatePaymentReq req)
    GetPaymentResp GetByOrderID(1: GetByOrderIDReq req)
    GetPaymentResp GetByPayNo(1: GetByPayNoReq req)
    MarkSuccessResp MarkSuccess(1: MarkSuccessReq req)
    CloseResp ClosePayment(1: CloseReq req)

    GetBindResp UpsertBind(1: UpsertBindReq req)
    GetBindResp GetBind(1: GetBindReq req)
    common.BaseResp DeleteBind(1: DeleteBindReq req)

    common.BaseResp CreateOutbox(1: CreateOutboxReq req)
    ListOutboxResp ListPendingOutbox(1: ListOutboxReq req)
    common.BaseResp MarkOutboxSent(1: OutboxIDReq req)
    common.BaseResp MarkOutboxFailed(1: OutboxIDReq req)
}
