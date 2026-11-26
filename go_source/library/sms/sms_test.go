package sms

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestStoreSetGetRemove(t *testing.T) {
	s := NewMemoryCodeStore()
	ctx := context.Background()

	if _, ok, err := s.Get(ctx, "13800000001"); err != nil || ok {
		t.Fatalf("Get empty should return ok=false, got %v,%v", err, ok)
	}

	if err := s.Set(ctx, "13800000001", "123456", time.Minute); err != nil {
		t.Fatal(err)
	}
	code, ok, err := s.Get(ctx, "13800000001")
	if err != nil || !ok || code != "123456" {
		t.Fatalf("Get after set mismatch: %v,%v,%v", err, ok, code)
	}
	if err := s.Remove(ctx, "13800000001"); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.Get(ctx, "13800000001"); ok {
		t.Fatal("Get after remove should be empty")
	}
}

func TestStoreExpire(t *testing.T) {
	s := NewMemoryCodeStore()
	ctx := context.Background()
	_ = s.Set(ctx, "13800000002", "654321", 50*time.Millisecond)
	time.Sleep(100 * time.Millisecond)
	if _, ok, _ := s.Get(ctx, "13800000002"); ok {
		t.Fatal("expired code should not be returned")
	}
}

func TestCanSendRateLimit(t *testing.T) {
	s := NewMemoryCodeStore()
	ctx := context.Background()

	ok, err := s.CanSend(ctx, "13800000003", time.Minute)
	if err != nil || !ok {
		t.Fatalf("first send should be allowed: %v,%v", err, ok)
	}
	ok, err = s.CanSend(ctx, "13800000003", time.Minute)
	if err != nil || ok {
		t.Fatal("second send within interval should be rejected")
	}
	// 另一个手机号不受影响
	ok, err = s.CanSend(ctx, "13800000004", time.Minute)
	if err != nil || !ok {
		t.Fatalf("different mobile should be allowed: %v,%v", err, ok)
	}
}

func TestGenerateCode(t *testing.T) {
	code := GenerateCode()
	if len(code) != 6 {
		t.Fatalf("code length should be 6, got %d: %s", len(code), code)
	}
	for _, c := range code {
		if c < '0' || c > '9' {
			t.Fatalf("code must be digits, got %c", c)
		}
	}
}

func TestMockSenderLogs(t *testing.T) {
	var sent atomic.Int32
	m := MockSender{Log: func(ctx context.Context, mobile, content string) { sent.Add(1) }}
	ctx := context.Background()
	if err := m.Send(ctx, "13800000005", "test"); err != nil {
		t.Fatal(err)
	}
	if sent.Load() != 1 {
		t.Fatal("mock sender should have been called once")
	}
}

func TestDefaultStoreAndSenderNotNil(t *testing.T) {
	if Store() == nil || DefaultSender() == nil {
		t.Fatal("default store/sender must not be nil")
	}
}

func TestConsumeAtomicOnce(t *testing.T) {
	s := NewMemoryCodeStore()
	ctx := context.Background()
	_ = s.Set(ctx, "13800000006", "abcdef", time.Minute)

	done := make(chan bool, 20)
	for i := 0; i < 20; i++ {
		go func() {
			ok, _ := s.Consume(ctx, "13800000006", "abcdef")
			done <- ok
		}()
	}
	success := 0
	for i := 0; i < 20; i++ {
		if <-done {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly one successful consume, got %d", success)
	}
	if ok, _ := s.Consume(ctx, "13800000006", "abcdef"); ok {
		t.Fatal("second consume should fail after deletion")
	}
}

func TestConsumeWrongCodeKeepsCode(t *testing.T) {
	s := NewMemoryCodeStore()
	ctx := context.Background()
	_ = s.Set(ctx, "13800000008", "123456", time.Minute)
	if ok, _ := s.Consume(ctx, "13800000008", "000000"); ok {
		t.Fatal("wrong code must not be accepted")
	}
	if ok, _ := s.Consume(ctx, "13800000008", "123456"); !ok {
		t.Fatal("correct code should still be consumable")
	}
}

func TestConsumeExpired(t *testing.T) {
	s := NewMemoryCodeStore()
	ctx := context.Background()
	_ = s.Set(ctx, "13800000007", "123456", 50*time.Millisecond)
	time.Sleep(100 * time.Millisecond)
	if ok, _ := s.Consume(ctx, "13800000007", "123456"); ok {
		t.Fatal("expired code consume should fail")
	}
}
