package websocket

import (
	"sync"
	"time"

	"github.com/hertz-contrib/websocket"
)

// Hub 持有本实例上所有活着的 WebSocket 连接，按 userID 索引。
// 所有对连接表的改动都在 Run 这一个协程里串行完成，注册、注销和投递之间不会打架。
type Hub struct {
	register   chan *client
	unregister chan *client
	deliver    chan deliverReq

	mu sync.RWMutex
	// 两层 map：一个用户可能多端在线，所以值是连接集合而不是单个连接。
	clients map[int64]map[*client]struct{}
}

type deliverReq struct {
	userID int64
	data   []byte
}

func NewHub() *Hub {
	return &Hub{
		register:   make(chan *client, 64),
		unregister: make(chan *client, 64),
		deliver:    make(chan deliverReq, 256),
		clients:    make(map[int64]map[*client]struct{}),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			set := h.clients[c.userID]
			if set == nil {
				set = make(map[*client]struct{})
				h.clients[c.userID] = set
			}
			set[c] = struct{}{}
			h.mu.Unlock()

		case c := <-h.unregister:
			h.mu.Lock()
			if set := h.clients[c.userID]; set != nil {
				delete(set, c)
				// 该用户在本实例已无连接，把整个条目删掉，避免 map 无限增长。
				if len(set) == 0 {
					delete(h.clients, c.userID)
				}
			}
			h.mu.Unlock()

		case req := <-h.deliver:
			h.mu.RLock()
			for c := range h.clients[req.userID] {
				select {
				case c.send <- req.data:
				default:
					// 消费太慢的连接直接踢掉，不能让它把整个 Hub 堵住。
					// 这里必须异步投递，因为 unregister 的接收方就是本协程。
					go func(cc *client) { h.unregister <- cc }(c)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// Deliver 只投递给本实例持有的连接。跨实例分发是 Fanout 的职责，
// 所以正常情况下只有 Fanout 的订阅回调会调用它。
func (h *Hub) Deliver(userID int64, data []byte) {
	h.deliver <- deliverReq{userID: userID, data: data}
}

type client struct {
	userID int64
	conn   *websocket.Conn
	send   chan []byte
}

// writePump 负责这条连接上的所有写操作：消费 send 队列，并定期发心跳。
// 45 秒的 ping 间隔对上 readPump 那边 90 秒的读超时，留了一次丢包的余量。
func (c *client) writePump(h *Hub) {
	ticker := time.NewTicker(45 * time.Second)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, []byte("ping")); err != nil {
				return
			}
		}
	}
}
