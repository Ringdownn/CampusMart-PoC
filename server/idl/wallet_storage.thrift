namespace go wallet_storage
include "common.thrift"
include "wallet.thrift"

struct GetOrCreateReq {
    1: i64 userId
}

struct GetWalletResp {
    1: common.BaseResp base
    2: wallet.Wallet wallet
}

struct ListFlowsReq {
    1: i64 userId
    2: i32 limit
}

struct ListFlowsResp {
    1: common.BaseResp base
    2: list<wallet.WalletFlow> flows
}

struct WithdrawReq {
    1: i64 userId
    2: string amount
}

struct WithdrawResp {
    1: common.BaseResp base
    2: wallet.Wallet wallet
    3: wallet.WalletFlow flow
}

struct HandlePaymentPaidReq {
    1: i64 buyerId
    2: i64 orderId
    3: string orderNo
    4: string amount
}

struct HandleOrderSettledReq {
    1: i64 sellerId
    2: i64 orderId
    3: string orderNo
    4: string amount
}

service WalletStorageService {
    GetWalletResp GetOrCreate(1: GetOrCreateReq req)
    ListFlowsResp ListFlows(1: ListFlowsReq req)
    WithdrawResp Withdraw(1: WithdrawReq req)
    common.BaseResp HandlePaymentPaid(1: HandlePaymentPaidReq req)
    common.BaseResp HandleOrderSettled(1: HandleOrderSettledReq req)
}
