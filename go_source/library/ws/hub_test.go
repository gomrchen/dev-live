package ws

import (
	"sync"
	"testing"
)

type recorder struct {
	mu   sync.Mutex
	msgs []Message
}

func (r *recorder) fn(v interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if m, ok := v.(Message); ok {
		r.msgs = append(r.msgs, m)
	}
	return nil
}

func (r *recorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.msgs)
}

func TestHubRoomIsolation(t *testing.T) {
	h := NewHub()
	r1 := &recorder{}
	r2 := &recorder{}
	r3 := &recorder{}

	c1 := &Client{writeFn: r1.fn}
	c1.setRoomID(1)
	c2 := &Client{writeFn: r2.fn}
	c2.setRoomID(2)
	c3 := &Client{writeFn: r3.fn}
	c3.setRoomID(1)

	h.Add(c1)
	h.Add(c2)
	h.Add(c3)

	h.BroadcastRoom(1, Message{Type: "danmu", RoomID: 1})

	if r1.count() != 1 || r3.count() != 1 {
		t.Fatalf("room 1 clients should each receive 1 msg, got r1=%d r3=%d", r1.count(), r3.count())
	}
	if r2.count() != 0 {
		t.Fatalf("room 2 client must not receive room 1 msg, got %d", r2.count())
	}

	// 离开房间后不再接收
	h.Remove(c1)
	h.BroadcastRoom(1, Message{Type: "danmu", RoomID: 1})
	if r1.count() != 1 {
		t.Fatalf("removed client should not receive more messages, got %d", r1.count())
	}
	if r3.count() != 2 {
		t.Fatalf("remaining room 1 client should receive second msg, got %d", r3.count())
	}
}

func TestHubRemoveIdempotent(t *testing.T) {
	h := NewHub()
	c := &Client{writeFn: (&recorder{}).fn}
	h.Add(c)
	h.Remove(c)
	h.Remove(c) // 二次移除不应 panic
}
