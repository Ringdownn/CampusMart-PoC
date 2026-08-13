namespace go goods
include "common.thrift"

struct PageGoodsReq {
    1: i64 current
    2: i64 size
}

struct SearchGoodsReq {
    1: i64 current
    2: i64 size
    3: string titleKeyword
}

struct PosterGoodsReq {
    1: i64 current
    2: i64 size
    3: i64 posterId
}

struct GetGoodsReq {
    1: i64 id
}

struct GetGoodsResp {
    1: common.BaseResp base
    2: common.GoodsVo goods
    3: bool found
}

struct GoodsPageResp {
    1: common.BaseResp base
    2: common.GoodsPage page
}

struct AddGoodsReq {
    1: common.Goods goods
}

struct AddGoodsResp {
    1: common.BaseResp base
    2: i64 goodID
}

struct UpdateGoodsReq {
    1: common.Goods goods
}

struct DeleteGoodsReq {
    1: i64 id
}

struct ToggleReq {
    1: i64 goodID
}

struct LikeResp {
    1: common.BaseResp base
    2: common.LikeResultVo likeInfo
}

struct CollectionResp {
    1: common.BaseResp base
    2: common.CollectionResultVo collectionInfo
}

struct CountResp {
    1: common.BaseResp base
    2: i32 count
}

struct CheckResp {
    1: common.BaseResp base
    2: bool value
}

struct UploadGoodsPictureReq {
    1: i64 goodID
    2: binary file
    3: string filename
    4: string contentType
}

struct UploadFileResp {
    1: common.BaseResp base
    2: string publicURL
}

struct GetFileReq {
    1: string objectName
}

struct GetFileResp {
    1: common.BaseResp base
    2: binary data
    3: string contentType
}

struct GetGoodsForOrderReq {
    1: i64 goodID
}

struct GetGoodsForOrderResp {
    1: common.BaseResp base
    2: i64 goodID
    3: i64 publishUserID
    4: i64 price
    5: string title
    6: bool found
}

struct MGetGoodsBriefReq {
    1: list<i64> goodIDs
}

struct GoodsBrief {
    1: i64 goodID
    2: string title
    3: string pictureURL
    4: i64 publishUserID
    5: i64 price
}

struct MGetGoodsBriefResp {
    1: common.BaseResp base
    2: map<i64, GoodsBrief> goods
}

service GoodsService {
    GoodsPageResp PageGoods(1: PageGoodsReq req)
    GoodsPageResp SearchGoods(1: SearchGoodsReq req)
    GoodsPageResp PosterGoods(1: PosterGoodsReq req)
    GetGoodsResp GetGoodsById(1: GetGoodsReq req)
    AddGoodsResp AddGoods(1: AddGoodsReq req)
    common.BaseResp UpdateGoods(1: UpdateGoodsReq req)
    common.BaseResp DeleteGoods(1: DeleteGoodsReq req)

    LikeResp ToggleLike(1: ToggleReq req)
    CountResp LikeCount(1: ToggleReq req)
    CheckResp LikeCheck(1: ToggleReq req)

    CollectionResp ToggleCollection(1: ToggleReq req)
    CountResp CollectionCount(1: ToggleReq req)
    CheckResp CollectionCheck(1: ToggleReq req)
    GoodsPageResp CollectionList(1: PageGoodsReq req)

    UploadFileResp UploadGoodsPicture(1: UploadGoodsPictureReq req)
    GetFileResp GetFile(1: GetFileReq req)

    GetGoodsForOrderResp GetGoodsForOrder(1: GetGoodsForOrderReq req)
    MGetGoodsBriefResp MGetGoodsBrief(1: MGetGoodsBriefReq req)
}
