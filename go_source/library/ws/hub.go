package ws

import (
	"context"
	"net/http"
	"sync"
	"time"

	"go_source/dao"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = (pongWait * 9) / 10
	maxMessage = 4 * 1024
)

// Message 实时消息体
type Message struct {
	Type   string      `json:"type"`
	RoomID uint64      `json:"room_id,omitempty"`
	UserID uint64      `json:"user_id,omitempty"`
	Data   interface{} `json:"data,omitempty"`
}

// Client 单个 WebSocket 连接
type Client struct {
	conn    *websocket.Conn
	writeFn func(v interface{}) error // 测试注入，生产为空
	mu      sync.Mutex
	roomMu  sync.RWMutex
	RoomID  uint64
	UserID  uint64
}

func (c *Client) roomID() uint64 {
	c.roomMu.RLock()
	defer c.roomMu.RUnlock()
	return c.RoomID
}

func (c *Client) setRoomID(roomID uint64) {
	c.roomMu.Lock()
	c.RoomID = roomID
	c.roomMu.Unlock()
}

func (c *Client) writeJSON(v interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.writeFn != nil {
		return c.writeFn(v)
	}
	if c.conn == nil {
		return nil
	}
	_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
	return c.conn.WriteJSON(v)
}

func (c *Client) writePing() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return nil
	}
	_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
	return c.conn.WriteMessage(websocket.PingMessage, nil)
}

// Hub 连接管理器。多节点时应替换为 Redis Pub/Sub 广播。
type Hub struct {
	mu      sync.RWMutex
	clients map[*Client]struct{}
}

// DefaultHub 全局默认 Hub
var DefaultHub = NewHub()

// NewHub 创建 Hub
func NewHub() *Hub { return &Hub{clients: make(map[*Client]struct{})} }

// Add 注册连接
func (h *Hub) Add(c *Client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

// Remove 注销连接
func (h *Hub) Remove(c *Client) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
	if c.conn != nil {
		_ = c.conn.Close()
	}
}

// BroadcastRoom 向房间内广播消息
func (h *Hub) BroadcastRoom(roomID uint64, msg Message) {
	h.mu.RLock()
	targets := make([]*Client, 0, len(h.clients))
	for c := range h.clients {
		if c.roomID() == roomID {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range targets {
		if err := c.writeJSON(msg); err != nil {
			h.Remove(c)
		}
	}
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		return origin == "https://"+r.Host || origin == "http://"+r.Host
	},
}

// Serve 处理已通过 JWT 鉴权的 WebSocket 连接。
func Serve(r *ghttp.Request, userID uint64) {
	conn, err := upgrader.Upgrade(r.Response.Writer, r.Request, nil)
	if err != nil {
		return
	}

	client := &Client{conn: conn, UserID: userID}
	DefaultHub.Add(client)
	defer DefaultHub.Remove(client)

	conn.SetReadLimit(maxMessage)
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	stopPing := make(chan struct{})
	defer close(stopPing)
	go func() {
		ticker := time.NewTicker(pingPeriod)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if client.writePing() != nil {
					_ = conn.Close()
					return
				}
			case <-stopPing:
				return
			}
		}
	}()

	for {
		var msg Message
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}
		switch msg.Type {
		case "join":
			if msg.RoomID == 0 || !isActiveRoom(r.GetCtx(), msg.RoomID) {
				_ = client.writeJSON(Message{Type: "error", Data: map[string]string{"message": "直播间不存在或未开播"}})
				continue
			}
			client.setRoomID(msg.RoomID)
			DefaultHub.BroadcastRoom(msg.RoomID, Message{Type: "enter", RoomID: msg.RoomID, UserID: userID})
		case "leave":
			client.setRoomID(0)
		case "danmu", "chat":
			roomID := client.roomID()
			if roomID == 0 {
				continue
			}
			msg.RoomID = roomID
			msg.UserID = userID
			DefaultHub.BroadcastRoom(roomID, msg)
		case "ping":
			_ = client.writeJSON(Message{Type: "pong"})
		}
	}
}

func isActiveRoom(ctx context.Context, roomID uint64) bool {
	record, err := dao.LiveRoom.Ctx(ctx).Where("room_id", roomID).Where("status", 1).One()
	return err == nil && !record.IsEmpty()
}

// PushRoom 供业务层向房间推送消息（本地广播 + 跨节点总线发布）
func PushRoom(roomID uint64, msg Message) {
	DefaultHub.BroadcastRoom(roomID, msg)
	bus().Publish(roomID, msg)
}

// BroadcastActiveRoom 仅向开播中的房间广播，便于业务层复用并记录诊断
func BroadcastActiveRoom(ctx context.Context, roomID uint64, msg Message) {
	if isActiveRoom(ctx, roomID) {
		PushRoom(roomID, msg)
		return
	}
	g.Log().Warningf(ctx, "[ws] skip broadcast to inactive room %d", roomID)
}
