package service

import "campusmart/search-service/core/queue/producer"

// Services 是基于引擎的 service 容器，替代 gin controller 里的包级变量 srv。
type Services struct {
	Base     *Base
	Database *Database
	Index    *Index
}

// NewServices 装配各 service，并注入打标生产者，
// 让 AddIndex 在存图片文档前先交给 ai-tagging 处理。
func NewServices(taggingProducer *producer.TaggingProducer) *Services {
	return &Services{
		Base:     NewBase(),
		Database: NewDatabase(),
		Index:    NewIndex(taggingProducer),
	}
}
