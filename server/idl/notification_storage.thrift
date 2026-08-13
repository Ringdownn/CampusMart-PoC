namespace go notification_storage
include "common.thrift"

struct PageReq {
    1: i64 current
    2: i64 size
}

struct PageResp {
    1: common.BaseResp base
    2: list<common.Notification> records
    3: i64 total
}

service NotificationStorageService {
    PageResp Page(1: PageReq req)
}
