package websocket

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"campusmart/message-service/core/service"
	"campusmart/message-service/kitex_gen/common"
	"campusmart/pkg/logs"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/hertz-contrib/websocket"
)

var upgrader = websocket.HertzUpgrader{
	CheckOrigin: func(ctx *app.RequestContext) bool { return true },
}

// wsMessage 是和客户端往返的消息帧，字段和历史实现完全一致，
// 包括可选的 messageID 和 sendTime 的格式。
type wsMessage struct {
	MessageID      *int64 `json:"messageID,omitempty"`
	SenderID       int64  `json:"senderID"`
	ReceiverID     int64  `json:"receiverID"`
	GoodID         int64  `json:"goodID"`
	MessageContent string `json:"messageContent"`
	SendTime       string `json:"sendTime,omitempty"`
}

// Handler 处理 /ws 的握手升级。网关验完 JWT 后会注入 X-User-Id，
// 这里校验它和 query 里的 userId 一致。
func Handler(h *Hub, f Fanout) app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		userID, ok := parseInt64Query(ctx, "userId")
		if !ok || userID <= 0 {
			ctx.String(consts.StatusBadRequest, "invalid userId")
			return
		}
		if !forwardedUserAllowed(ctx, userID) {
			ctx.String(consts.StatusForbidden, "userId does not match token")
			return
		}

		err := upgrader.Upgrade(ctx, func(conn *websocket.Conn) {
			cl := &client{userID: userID, conn: conn, send: make(chan []byte, 64)}
			h.register <- cl
			go cl.writePump(h)
			cl.readPump(h, f)
		})
		if err != nil {
			logs.CtxWarn(c, "[ws] 握手升级失败, userID=%d, err=%v", userID, err)
		}
	}
}

// readPump 处理这条连接上的所有上行消息，返回即代表连接结束。
func (c *client) readPump(h *Hub, f Fanout) {
	defer func() {
		h.unregister <- c
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(1 << 20)
	_ = c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}

		var msg wsMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		msg.MessageContent = strings.TrimSpace(msg.MessageContent)
		if msg.SenderID == 0 {
			msg.SenderID = c.userID
		}
		// 连接建立时身份就定死了，客户端不能冒充别人发消息。
		if msg.SenderID != c.userID || msg.ReceiverID == 0 || msg.GoodID == 0 || msg.MessageContent == "" {
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		stored, err := service.Send(ctx, &common.Message{
			SenderID:       msg.SenderID,
			ReceiverID:     msg.ReceiverID,
			GoodID:         msg.GoodID,
			MessageContent: msg.MessageContent,
			SendTime:       msg.SendTime,
		})
		if err != nil {
			cancel()
			// 单条消息失败不断连，跳过继续读下一条。
			logs.Error("[ws] 消息落库失败, sender=%d, err=%v", msg.SenderID, err)
			continue
		}

		// 回填数据库生成的 ID 和规范化后的时间，发送方也要收到，
		// 这样它才能拿到真实的 messageID。
		id := stored.GetMessageID()
		msg.MessageID = &id
		msg.SendTime = stored.GetSendTime()

		// 只发布，不本地直推：本实例的投递由 Fanout 的订阅回调统一完成，
		// 收发双方在同一实例时才不会收到两遍。
		f.Publish(ctx, msg.ReceiverID, msg)
		f.Publish(ctx, msg.SenderID, msg)
		cancel()
	}
}

func parseInt64Query(ctx *app.RequestContext, name string) (int64, bool) {
	v := ctx.Query(name)
	if v == "" {
		return 0, false
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

// forwardedUserAllowed 在网关给出身份时强制校验一致性；
// 没有该请求头说明是本地直连调试，放行。
func forwardedUserAllowed(ctx *app.RequestContext, queryUserID int64) bool {
	forwarded := strings.TrimSpace(string(ctx.GetHeader("X-User-Id")))
	if forwarded == "" {
		return true
	}
	n, err := strconv.ParseInt(forwarded, 10, 64)
	return err == nil && n == queryUserID
}
