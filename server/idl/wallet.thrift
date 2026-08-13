namespace go wallet
include "common.thrift"

struct Wallet {
    1: i64 id (go.tag = 'json:"id"')
    2: i64 userId (go.tag = 'json:"userId"')
    3: string availableAmount (go.tag = 'json:"availableAmount"')
    4: string frozenAmount (go.tag = 'json:"frozenAmount"')
    5: string createTime (go.tag = 'json:"createTime"')
    6: string updateTime (go.tag = 'json:"updateTime"')
}

struct WalletFlow {
    1: i64 id (go.tag = 'json:"id"')
    2: i64 userId (go.tag = 'json:"userId"')
    3: i64 orderId (go.tag = 'json:"orderId,omitempty"')
    4: string orderNo (go.tag = 'json:"orderNo,omitempty"')
    5: string flowNo (go.tag = 'json:"flowNo"')
    6: string flowType (go.tag = 'json:"flowType"')
    7: string amount (go.tag = 'json:"amount"')
    8: string balanceAfter (go.tag = 'json:"balanceAfter"')
    9: string remark (go.tag = 'json:"remark,omitempty"')
    10: string createTime (go.tag = 'json:"createTime"')
}

struct GetWalletResp {
    1: common.BaseResp base
    2: Wallet wallet
}

struct ListFlowsReq {
    1: i32 limit
}

struct ListFlowsResp {
    1: common.BaseResp base
    2: list<WalletFlow> flows
}

struct WithdrawReq {
    1: string amount
}

// WithdrawInfo mirrors the legacy WithdrawResponse JSON body.
struct WithdrawInfo {
    1: i64 userId (go.tag = 'json:"userId"')
    2: string withdrawAmount (go.tag = 'json:"withdrawAmount"')
    3: string availableAmount (go.tag = 'json:"availableAmount"')
    4: string flowType (go.tag = 'json:"flowType"')
    5: string message (go.tag = 'json:"message"')
}

struct WithdrawResp {
    1: common.BaseResp base
    2: WithdrawInfo withdrawInfo
}

service WalletService {
    GetWalletResp GetWallet()
    ListFlowsResp ListFlows(1: ListFlowsReq req)
    WithdrawResp Withdraw(1: WithdrawReq req)
}
