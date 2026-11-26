package ws

import (
	"sync"
	"testing"
)

// testBus 记录发布并按需回调 deliver，用于验证总线接线
type testBus struct {
	mu      sync.Mutex
	pubs    []uint64
	deliver func(roomID uint64, msg Message)
}

func (b *testBus) Publish(roomID uint64, msg Message) {
	b.mu.Lock()
	b.pubs = append(b.pubs, roomID)
	b.mu.Unlock()
}

func (b *testBus) Start(deliver func(roomID uint64, msg Message)) {
	b.mu.Lock()
	b.deliver = deliver
	b.mu.Unlock()
}

func (b *testBus) pubCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.pubs)
}

func (b *testBus) remote(roomID uint64, msg Message) {
	b.mu.Lock()
	d := b.deliver
	b.mu.Unlock()
	if d != nil {
		d(roomID, msg)
	}
}

func TestPushRoomPublishesToBus(t *testing.T) {
	orig := activeBus
	defer SetBus(orig)

	tb := &testBus{}
	SetBus(tb)
	StartBus()

	PushRoom(42, Message{Type: "danmu", RoomID: 42})
	if tb.pubCount() != 1 {
		t.Fatalf("expected 1 publish, got %d", tb.pubCount())
	}
}

func TestBusRemoteDeliveryToHub(t *testing.T) {
	orig := activeBus
	defer SetBus(orig)

	tb := &testBus{}
	SetBus(tb)
	StartBus() // 注册 deliver -> DefaultHub.BroadcastRoom

	// 构造一个加入房间 7 的本地客户端，验证远端消息会广播到本地 Hub
	rec := &recorder{}
	c := &Client{writeFn: rec.fn}
	c.setRoomID(7)
	DefaultHub.Add(c)
	defer DefaultHub.Remove(c)

	tb.remote(7, Message{Type: "gift", RoomID: 7})
	if rec.count() != 1 {
		t.Fatalf("expected remote delivered to local hub once, got %d", rec.count())
	}
}
