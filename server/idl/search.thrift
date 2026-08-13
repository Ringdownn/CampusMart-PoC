namespace go search
include "common.thrift"

// SearchGoodsDoc is the flattened `document` payload stored in the search index.
// Field names match the legacy JSON so the index stays compatible with documents
// written by ai-tagging over RabbitMQ.
struct SearchGoodsDoc {
    1: i64 goodID (go.tag = 'json:"goodID"')
    2: i64 publishUserID (go.tag = 'json:"publishUserID"')
    3: string title (go.tag = 'json:"title"')
    4: string appearance (go.tag = 'json:"appearance"')
    5: string itemDescription (go.tag = 'json:"itemDescription"')
    6: i64 price (go.tag = 'json:"price"')
    7: string pictureURL (go.tag = 'json:"pictureURL"')
    8: string nickname (go.tag = 'json:"nickname"')
    9: string avatarURL (go.tag = 'json:"avatarURL"')
}

struct QueryReq {
    1: string database
    2: string query
    3: i64 page
    4: i64 limit
}

struct QueryResp {
    1: common.BaseResp base
    2: list<SearchGoodsDoc> documents
    3: i64 total
    4: i64 pageCount
}

// IndexDoc mirrors searcher/model.IndexDoc. id is the uint32 index key derived
// from the goods id; document carries the SearchGoodsDoc payload.
struct IndexDoc {
    1: i64 id
    2: string text
    3: string imageURL
    4: SearchGoodsDoc document
}

struct AddIndexReq {
    1: string database
    2: string collection
    3: IndexDoc doc
}

struct BatchAddIndexReq {
    1: string database
    2: string collection
    3: list<IndexDoc> docs
}

struct RemoveIndexReq {
    1: string database
    2: string collection
    3: i64 id
}

service SearchService {
    QueryResp Query(1: QueryReq req)
    common.BaseResp AddIndex(1: AddIndexReq req)
    common.BaseResp BatchAddIndex(1: BatchAddIndexReq req)
    common.BaseResp RemoveIndex(1: RemoveIndexReq req)
}
