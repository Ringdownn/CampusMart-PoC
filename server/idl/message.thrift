namespace go message
include "common.thrift"

struct ListReq {
    1: i64 senderId
    2: i64 receiverId
    3: i64 goodId
}

struct ListResp {
    1: common.BaseResp base
    2: list<common.MessageVo> messages
}

struct RecentReq {
    1: i64 userId
}

struct RecentResp {
    1: common.BaseResp base
    2: list<common.RecentChatVo> chats
}

struct SendReq {
    1: common.Message message
}

struct SendResp {
    1: common.BaseResp base
    2: common.Message message
}

service MessageService {
    ListResp List(1: ListReq req)
    RecentResp Recent(1: RecentReq req)
    SendResp Send(1: SendReq req)
}
