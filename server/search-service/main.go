package main

import (
	"campusmart/pkg/bootstrap"
	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	"campusmart/search-service/core/client"
	"campusmart/search-service/core/engine"
	"campusmart/search-service/core/handler"
	"campusmart/search-service/core/queue"
	"campusmart/search-service/core/queue/consumer"
	"campusmart/search-service/core/queue/producer"
	"campusmart/search-service/core/service"
	searchservice "campusmart/search-service/kitex_gen/search/searchservice"
)

const serviceName = "search-service"

var mqClient *queue.RabbitMQClient

func init() {
	// 引擎自带 LevelDB 分片和 jieba 分词器，配置仍然来自 conf/config.yaml。
	engine.Initialize()
	client.InitRedisClient()

	var err error
	mqClient, err = queue.NewRabbitMQClient()
	if err != nil {
		// ai-tagging 是通过 MQ 给我们喂索引的，但没有 MQ 搜索照样能用，
		// 所以这里不能直接退出。
		logs.Error("[%s] rabbitmq unavailable, index consumer disabled: %v", serviceName, err)
		handler.Init(service.NewServices(producer.NewTaggingProducer(nil)))
		return
	}

	taggingProducer := producer.NewTaggingProducer(mqClient.Channel)
	svc := service.NewServices(taggingProducer)
	handler.Init(svc)

	// 消费 index.update.ai 和 index.update.base，与 gin 版本一致。
	consumer.NewIndexConsumer(mqClient.Channel, svc.Index, []string{"ai", "base"}).Consume()
}

func main() {
	if mqClient != nil {
		defer mqClient.Close()
	}

	port := config.EnvInt("PORT", 9008)
	options, err := bootstrap.NewServerOptions(serviceName, port)
	if err != nil {
		logs.Error("[%s] build server options failed: %v", serviceName, err)
		panic(err)
	}

	svr := searchservice.NewServer(new(SearchServiceImpl), options...)
	logs.Info("[%s] serving on :%d", serviceName, port)
	if err := svr.Run(); err != nil {
		logs.Error("[%s] server stopped: %v", serviceName, err)
	}
}
