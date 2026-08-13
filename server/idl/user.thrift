namespace go user
include "common.thrift"

struct GetCodeReq {
    1: string phone
}

struct LoginReq {
    1: string username
    2: string password
}

struct LoginResp {
    1: common.BaseResp base
    2: string token
}

struct RegisterReq {
    1: string username
    2: string password
    3: i64 phone
    4: string schoolName
    5: i64 studentID
    6: string code
}

struct GetInfoResp {
    1: common.BaseResp base
    2: common.User user
}

struct UpdateUserReq {
    1: common.User user
}

struct GetAvatarReq {
    1: i64 id
}

struct GetAvatarResp {
    1: common.BaseResp base
    2: string avatarURL
}

struct UploadAvatarReq {
    1: i64 userID
    2: binary file
    3: string filename
    4: string contentType
}

struct UploadAvatarResp {
    1: common.BaseResp base
    2: string publicURL
}

struct MGetUserBriefReq {
    1: list<i64> userIDs
}

struct MGetUserBriefResp {
    1: common.BaseResp base
    2: map<i64, common.UserBrief> users
}

service UserService {
    common.BaseResp GetCode(1: GetCodeReq req)
    LoginResp Login(1: LoginReq req)
    common.BaseResp Register(1: RegisterReq req)
    GetInfoResp GetInfo()
    common.BaseResp UpdateUserInfo(1: UpdateUserReq req)
    GetAvatarResp GetAvatar(1: GetAvatarReq req)
    UploadAvatarResp UploadAvatar(1: UploadAvatarReq req)
    MGetUserBriefResp MGetUserBrief(1: MGetUserBriefReq req)
}
