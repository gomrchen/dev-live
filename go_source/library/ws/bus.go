package ws

import (
	"encoding/json"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// Bus 跨节点广播总线。进程内单机默认使用 noopBus；
// 多节点部署时注入实现（如基于 Redis Pub/Sub），使任一副本的消息广播到全部副本。
type Bus interface {
	// Publish 将消息发布到总线（供其他节点接收）
	Publish(roomID uint64, msg Message)
	// Start 启动总线订阅，收到远端消息后回调 deliver（通常为 Hub.BroadcastRoom）
	Start(deliver func(roomID uint64, msg Message))
}

// noopBus 单节点模式：发布为空，不订阅
type noopBus struct{}

func (noopBus) Publish(uint64, Message)     {}
func (noopBus) Start(func(uint64, Message)) {}

var activeBus Bus = noopBus{}

// SetBus 注入总线实现（在启动前调用）
func SetBus(b Bus) {
	if b != nil {
		activeBus = b
	}
}

// bus 返回当前总线
func bus() Bus { return activeBus }

// StartBus 启动总线订阅，把远端消息投递给本地 Hub
func StartBus() {
	activeBus.Start(func(roomID uint64, msg Message) {
		DefaultHub.BroadcastRoom(roomID, msg)
	})
}

// RedisBus 基于 Redis Pub/Sub 的总线实现（发布可用；跨进程订阅需接入支持流式 SUBSCRIBE 的客户端）。
type RedisBus struct {
	Channel string
}

// NewRedisBus 创建 Redis 总线实现，channel 为广播频道
func NewRedisBus(channel string) *RedisBus {
	if channel == "" {
		channel = "live:ws:broadcast"
	}
	return &RedisBus{Channel: channel}
}

type envelope struct {
	RoomID uint64  `json:"room_id"`
	Msg    Message `json:"msg"`
}

// Publish 通过 Redis PUBLISH 广播消息
func (r *RedisBus) Publish(roomID uint64, msg Message) {
	payload, err := json.Marshal(envelope{RoomID: roomID, Msg: msg})
	if err != nil {
		g.Log().Errorf(gctx.New(), "[ws] marshal bus message failed: %v", err)
		return
	}
	if _, err := g.Redis().Do(gctx.New(), "PUBLISH", r.Channel, string(payload)); err != nil {
		g.Log().Errorf(gctx.New(), "[ws] redis publish failed: %v", err)
	}
}

// Start 预留：跨进程订阅需要支持阻塞式 SUBSCRIBE 的客户端；生产接入 Redis 订阅循环后在此回调 deliver。
func (r *RedisBus) Start(deliver func(roomID uint64, msg Message)) {
	g.Log().Warningf(gctx.New(), "[ws] RedisBus.Start 需接入 Redis 订阅循环；当前仅发布端可用，多节点接收请补齐 SUBSCRIBE 处理")
}
