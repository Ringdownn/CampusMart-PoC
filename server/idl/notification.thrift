namespace go notification
include "common.thrift"

struct PageReq {
    1: i64 current
    2: i64 size
}

struct PageResp {
    1: common.BaseResp base
    2: common.NotificationPage page
}

service NotificationService {
    PageResp Page(1: PageReq req)
}
