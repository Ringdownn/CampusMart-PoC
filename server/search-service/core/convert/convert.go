// Package convert 负责 Thrift 类型和搜索引擎那套弱类型文档模型之间的转换。
// 引擎里存的是 Document map[string]interface{}，因为 ai-tagging 会通过
// RabbitMQ 直接写同样结构的 JSON，所以这里的字段名必须和那份 payload 完全一致。
package convert

import (
	"encoding/json"

	"campusmart/search-service/core/searcher/model"
	"campusmart/search-service/kitex_gen/search"
)

// ToIndexDoc 把 Thrift 的 IndexDoc 转成引擎的文档类型。
func ToIndexDoc(doc *search.IndexDoc) *model.IndexDoc {
	if doc == nil {
		return nil
	}
	return &model.IndexDoc{
		Id:       uint32(doc.GetId()),
		Text:     doc.GetText(),
		ImageURL: doc.GetImageURL(),
		Document: goodsDocToMap(doc.GetDocument()),
	}
}

// FromDocumentMap 把引擎的文档 map 读回 Thrift 结构体。
// 引擎解码时开了 UseNumber，所以这里同时兼容 json.Number 和 float64。
func FromDocumentMap(m map[string]interface{}) *search.SearchGoodsDoc {
	if m == nil {
		return nil
	}
	return &search.SearchGoodsDoc{
		GoodID:          asInt64(m["goodID"]),
		PublishUserID:   asInt64(m["publishUserID"]),
		Title:           asString(m["title"]),
		Appearance:      asString(m["appearance"]),
		ItemDescription: asString(m["itemDescription"]),
		Price:           asInt64(m["price"]),
		PictureURL:      asString(m["pictureURL"]),
		Nickname:        asString(m["nickname"]),
		AvatarURL:       asString(m["avatarURL"]),
	}
}

func goodsDocToMap(d *search.SearchGoodsDoc) map[string]interface{} {
	if d == nil {
		return nil
	}
	return map[string]interface{}{
		"id":              d.GetGoodID(),
		"goodID":          d.GetGoodID(),
		"publishUserID":   d.GetPublishUserID(),
		"title":           d.GetTitle(),
		"appearance":      d.GetAppearance(),
		"itemDescription": d.GetItemDescription(),
		"price":           d.GetPrice(),
		"pictureURL":      d.GetPictureURL(),
		"nickname":        d.GetNickname(),
		"avatarURL":       d.GetAvatarURL(),
	}
}

func asString(v interface{}) string {
	s, _ := v.(string)
	return s
}

func asInt64(v interface{}) int64 {
	switch n := v.(type) {
	case json.Number:
		i, err := n.Int64()
		if err != nil {
			return 0
		}
		return i
	case int64:
		return n
	case int:
		return int64(n)
	case int32:
		return int64(n)
	case uint32:
		return int64(n)
	case float64:
		return int64(n)
	case float32:
		return int64(n)
	default:
		return 0
	}
}
