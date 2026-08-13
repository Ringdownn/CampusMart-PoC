namespace go goods_storage
include "common.thrift"

struct PageReq {
    1: i64 current
    2: i64 size
    3: string titleKeyword
    4: i64 publisherID
    5: i64 collectorUserID
}

struct GoodsRow {
    1: common.Goods goods
    2: string pictureURL
}

struct PageResp {
    1: common.BaseResp base
    2: list<GoodsRow> records
    3: i64 total
}

struct GetByIDReq {
    1: i64 goodID
}

struct GetByIDResp {
    1: common.BaseResp base
    2: common.Goods goods
    3: string pictureURL
    4: bool found
}

struct CreateGoodsReq {
    1: common.Goods goods
}

struct CreateGoodsResp {
    1: common.BaseResp base
    2: i64 goodID
}

struct UpdateGoodsReq {
    1: common.Goods goods
}

struct DeleteGoodsReq {
    1: i64 goodID
}

struct PictureReq {
    1: i64 goodID
    2: i64 userID
    3: string pictureURL
}

struct GetPictureReq {
    1: i64 goodID
}

struct GetPictureResp {
    1: common.BaseResp base
    2: string pictureURL
}

struct ToggleLikeReq {
    1: i64 userID
    2: i64 goodID
}

struct ToggleLikeResp {
    1: common.BaseResp base
    2: bool isLiked
    3: i32 likeCount
}

struct CountLikeReq {
    1: i64 goodID
}

struct CountResp {
    1: common.BaseResp base
    2: i32 count
}

struct CheckLikeReq {
    1: i64 userID
    2: i64 goodID
}

struct CheckResp {
    1: common.BaseResp base
    2: bool value
}

struct ToggleCollectionReq {
    1: i64 userID
    2: i64 goodID
}

struct ToggleCollectionResp {
    1: common.BaseResp base
    2: bool isCollected
    3: i32 collectionCount
}

struct MGetReq {
    1: list<i64> goodIDs
}

struct MGetResp {
    1: common.BaseResp base
    2: list<GoodsRow> records
}

service GoodsStorageService {
    PageResp PageGoods(1: PageReq req)
    GetByIDResp GetByID(1: GetByIDReq req)
    CreateGoodsResp Create(1: CreateGoodsReq req)
    common.BaseResp Update(1: UpdateGoodsReq req)
    common.BaseResp Delete(1: DeleteGoodsReq req)

    common.BaseResp ReplacePicture(1: PictureReq req)
    GetPictureResp GetPicture(1: GetPictureReq req)

    ToggleLikeResp ToggleLike(1: ToggleLikeReq req)
    CountResp CountLike(1: CountLikeReq req)
    CheckResp CheckLike(1: CheckLikeReq req)

    ToggleCollectionResp ToggleCollection(1: ToggleCollectionReq req)
    CountResp CountCollection(1: CountLikeReq req)
    CheckResp CheckCollection(1: CheckLikeReq req)

    MGetResp MGet(1: MGetReq req)
}
