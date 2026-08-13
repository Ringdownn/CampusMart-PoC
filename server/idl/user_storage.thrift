namespace go user_storage
include "common.thrift"

struct GetByUsernameReq {
    1: string username
}

struct GetByIDReq {
    1: i64 userID
}

struct CreateUserReq {
    1: common.User user
}

struct CreateUserResp {
    1: common.BaseResp base
    2: i64 userID
}

struct UpdateUserReq {
    1: common.User user
}

struct GetUserResp {
    1: common.BaseResp base
    2: common.User user
    3: bool found
}

struct MGetReq {
    1: list<i64> userIDs
}

struct MGetResp {
    1: common.BaseResp base
    2: map<i64, common.User> users
}

service UserStorageService {
    GetUserResp GetByUsername(1: GetByUsernameReq req)
    GetUserResp GetByID(1: GetByIDReq req)
    CreateUserResp Create(1: CreateUserReq req)
    common.BaseResp Update(1: UpdateUserReq req)
    MGetResp MGet(1: MGetReq req)
}
