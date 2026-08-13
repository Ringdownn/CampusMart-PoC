package websocket

import (
	"context"
	"encoding/json"

	"campusmart/pkg/logs"

	goredis "github.com/redis/go-redis/v9"
)

// deliverChannel 是跨实例投递用的 Redis 频道，所有实例都订阅它。
const deliverChannel = "campusmart:ws:deliver"

// envelope 给一帧消息包上投递目标。data 保持原始字节，订阅端不需要再解一层内层结构。
type envelope struct {
	UserID int64           `json:"userId"`
	Data   json.RawMessage `json:"data"`
}

// Fanout 负责把一帧消息送达指定用户，屏蔽掉"用户连在哪个实例上"这件事。
//
// 抽成接口是为了留出演进空间：现在是 Redis 广播，将来换成按用户订阅或者
// 路由表 + 定向 RPC 时，只需要换实现，readPump 那边一行都不用动。
type Fanout interface {
	// Publish 投递一帧。实现方自己决定是本地推还是跨实例分发。
	Publish(ctx context.Context, userID int64, payload any)

	// Run 阻塞运行后台循环（如订阅），直到 ctx 取消。无后台任务的实现可以直接返回。
	Run(ctx context.Context)
}

// NewFanout 按是否配置了 Redis 选择实现：没有 Redis 就退化成单实例模式。
func NewFanout(rdb *goredis.Client, hub *Hub) Fanout {
	if rdb == nil {
		logs.Info("[ws] 未配置 Redis，以单实例模式运行，消息不跨实例投递")
		return &localFanout{hub: hub}
	}
	return &redisFanout{rdb: rdb, hub: hub}
}

// localFanout 只投递给本进程持有的连接，用于单副本部署和本地开发。
type localFanout struct {
	hub *Hub
}

func (f *localFanout) Publish(_ context.Context, userID int64, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	f.hub.Deliver(userID, data)
}

func (f *localFanout) Run(context.Context) {}

// redisFanout 通过 Redis 发布订阅把消息广播到所有实例。
//
// 这里刻意不做"本地直推 + 同时广播"：那样收发双方在同一实例时会推两遍。
// 唯一的投递入口是 Publish，唯一的投递出口是 Run 里的订阅回调，
// 本实例的消息也要绕一圈 Redis 回来，保证只有一条代码路径。
type redisFanout struct {
	rdb *goredis.Client
	hub *Hub
}

func (f *redisFanout) Publish(ctx context.Context, userID int64, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		logs.CtxError(ctx, "[ws] 序列化消息帧失败, userID=%d, err=%v", userID, err)
		return
	}

	body, err := json.Marshal(envelope{UserID: userID, Data: data})
	if err != nil {
		return
	}
	if err := f.rdb.Publish(ctx, deliverChannel, body).Err(); err != nil {
		// Redis 挂了的时候，能推到本实例的用户也比谁都推不到强。
		logs.CtxWarn(ctx, "[ws] 广播失败，退化为本地投递: %v", err)
		f.hub.Deliver(userID, data)
	}
}

func (f *redisFanout) Run(ctx context.Context) {
	sub := f.rdb.Subscribe(ctx, deliverChannel)
	defer sub.Close()

	// 缓冲比默认的 100 大一些，用来吸收突发流量；
	// go-redis 会丢弃在这里积压超过一分钟的帧。
	ch := sub.Channel(goredis.WithChannelSize(512))
	logs.Info("[ws] 已订阅 %s", deliverChannel)

	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			var e envelope
			if err := json.Unmarshal([]byte(msg.Payload), &e); err != nil {
				logs.CtxWarn(ctx, "[ws] 收到无法解析的广播消息，已丢弃: %v", err)
				continue
			}
			f.hub.Deliver(e.UserID, e.Data)
		}
	}
}
