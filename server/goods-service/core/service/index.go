package service

import (
	"context"
	"encoding/json"

	"campusmart/goods-service/core/client"
	"campusmart/goods-service/core/constdef"
	"campusmart/goods-service/core/rpc"
	"campusmart/goods-service/core/util"
	"campusmart/pkg/logs"
	pkgminio "campusmart/pkg/minio"
	"campusmart/pkg/mq"
)

// indexTask 是 search-service 消费的 RabbitMQ 消息体，
// JSON 结构与原 Java SearchEngineService 发出的完全一致。
type indexTask struct {
	Database string    `json:"database"`
	Doc      *indexDoc `json:"doc"`
	Source   string    `json:"source"`
}

type indexDoc struct {
	ID       int64                  `json:"id"`
	Text     string                 `json:"text"`
	ImageURL string                 `json:"imageURL,omitempty"`
	Document map[string]interface{} `json:"document"`
}

// PublishIndexUpdate 重建商品索引文档，用 index.update.base 这个 routing key
// 投递到 index_exchange。建索引是尽力而为：broker 或查询失败只记日志，
// 不影响调用方的写操作。
func PublishIndexUpdate(ctx context.Context, goodID int64) {
	ch := client.MQChannel()
	if ch == nil {
		logs.CtxWarn(ctx, "[PublishIndexUpdate] rabbitmq unavailable, skip goodID=%d", goodID)
		return
	}

	doc, err := buildIndexDocument(ctx, goodID)
	if err != nil || doc == nil {
		logs.CtxWarn(ctx, "[PublishIndexUpdate] build doc failed, goodID=%d, err=%v", goodID, err)
		return
	}

	body, err := json.Marshal(indexTask{
		Database: constdef.SearchDatabase,
		Doc:      doc,
		Source:   constdef.IndexSource,
	})
	if err != nil {
		logs.CtxWarn(ctx, "[PublishIndexUpdate] marshal failed, goodID=%d, err=%v", goodID, err)
		return
	}

	if err := mq.PublishJSON(ch, mq.IndexExchange, mq.IndexUpdateBase, body); err != nil {
		logs.CtxWarn(ctx, "[PublishIndexUpdate] publish failed, goodID=%d, err=%v", goodID, err)
		return
	}
	logs.CtxInfo(ctx, "[PublishIndexUpdate] published, goodID=%d", goodID)
}

// buildIndexDocument 复刻 SearchEngineService#buildIndexDocument，
// 包括把图片和发布者头像重写成公网 URL。
func buildIndexDocument(ctx context.Context, goodID int64) (*indexDoc, error) {
	goods, pictureObject, err := rpc.GetGoodsByID(ctx, goodID)
	if err != nil {
		return nil, err
	}
	if goods == nil {
		return nil, nil
	}

	base := client.PublicBaseURL()
	publicPictureURL := pkgminio.PublicURL(base, pictureObject)

	nickname, avatarURL := "", ""
	if briefs := rpc.MGetUserBrief(ctx, []int64{goods.GetPublishUserID()}); briefs != nil {
		if b, ok := briefs[goods.GetPublishUserID()]; ok && b != nil {
			nickname = b.GetNickname()
			avatarURL = b.GetAvatarURL()
		}
	}

	doc := &indexDoc{
		ID:       util.SearchIndexID(goodID),
		Text:     goods.GetTitle() + " " + goods.GetItemDescription(),
		ImageURL: publicPictureURL,
		Document: map[string]interface{}{
			"id":              goods.GetGoodID(),
			"goodID":          goods.GetGoodID(),
			"publishUserID":   goods.GetPublishUserID(),
			"title":           goods.GetTitle(),
			"appearance":      goods.GetAppearance(),
			"itemDescription": goods.GetItemDescription(),
			"price":           goods.GetPrice(),
			"pictureURL":      publicPictureURL,
			"nickname":        nickname,
			"avatarURL":       avatarURL,
		},
	}
	return doc, nil
}

// RemoveIndex 在删除商品时调用，失败只记日志。
func RemoveIndex(ctx context.Context, goodID int64) {
	if err := rpc.RemoveIndex(ctx, goodID); err != nil {
		logs.CtxWarn(ctx, "[RemoveIndex] failed, goodID=%d, err=%v", goodID, err)
	}
}
