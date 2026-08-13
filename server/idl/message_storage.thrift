namespace go message_storage
include "common.thrift"

struct CreateReq {
    1: common.Message message
}

struct CreateResp {
    1: common.BaseResp base
    2: common.Message message
}

struct ListReq {
    1: i64 senderId
    2: i64 receiverId
    3: i64 goodId
}

struct ListResp {
    1: common.BaseResp base
    2: list<common.Message> messages
}

struct RecentPair {
    1: i64 otherID
    2: i64 goodID
    3: string lastestMessage
    4: i64 lastestMessageTime
}

struct RecentReq {
    1: i64 userId
}

struct RecentResp {
    1: common.BaseResp base
    2: list<RecentPair> pairs
}

service MessageStorageService {
    CreateResp Create(1: CreateReq req)
    ListResp List(1: ListReq req)
    RecentResp Recent(1: RecentReq req)
}
