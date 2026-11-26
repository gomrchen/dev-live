package sms

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// Sender 短信发送适配接口，生产可替换为真实短信服务商实现
type Sender interface {
	Send(ctx context.Context, mobile, content string) error
}

// MockSender 开发用发送器，仅回调记录，不真正发送
type MockSender struct {
	Log func(ctx context.Context, mobile, content string)
}

// Send 实现 Sender 接口
func (m *MockSender) Send(ctx context.Context, mobile, content string) error {
	if m.Log != nil {
		m.Log(ctx, mobile, content)
	}
	return nil
}

// CodeStore 验证码存储接口（进程内实现可替换为 Redis）
type CodeStore interface {
	Set(ctx context.Context, mobile, code string, ttl time.Duration) error
	Get(ctx context.Context, mobile string) (code string, ok bool, err error)
	Consume(ctx context.Context, mobile, expected string) (ok bool, err error)
	Remove(ctx context.Context, mobile string) error
	// CanSend 判断是否允许发送并记录本次发送时间，用于发送限频
	CanSend(ctx context.Context, mobile string, interval time.Duration) (bool, error)
}

type codeEntry struct {
	code     string
	expireAt time.Time
}

// MemoryCodeStore 进程内验证码存储
type MemoryCodeStore struct {
	mu    sync.Mutex
	codes map[string]codeEntry
	sent  map[string]time.Time
}

// NewMemoryCodeStore 创建内存验证码存储
func NewMemoryCodeStore() *MemoryCodeStore {
	return &MemoryCodeStore{
		codes: make(map[string]codeEntry),
		sent:  make(map[string]time.Time),
	}
}

// Set 写入验证码
func (s *MemoryCodeStore) Set(ctx context.Context, mobile, code string, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.codes[mobile] = codeEntry{code: code, expireAt: time.Now().Add(ttl)}
	return nil
}

// Get 读取验证码
func (s *MemoryCodeStore) Get(ctx context.Context, mobile string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.codes[mobile]
	if !ok {
		return "", false, nil
	}
	if time.Now().After(entry.expireAt) {
		delete(s.codes, mobile)
		return "", false, nil
	}
	return entry.code, true, nil
}

// Consume 原子校验并删除验证码，防止并发重复消费；错误的码不会被删除，便于合法重试
func (s *MemoryCodeStore) Consume(ctx context.Context, mobile, expected string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.codes[mobile]
	if !ok {
		return false, nil
	}
	if time.Now().After(entry.expireAt) {
		delete(s.codes, mobile)
		return false, nil
	}
	if entry.code != expected {
		return false, nil
	}
	delete(s.codes, mobile)
	return true, nil
}

// Remove 删除验证码
func (s *MemoryCodeStore) Remove(ctx context.Context, mobile string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.codes, mobile)
	return nil
}

// CanSend 发送限频：距上次发送不足 interval 则拒绝
func (s *MemoryCodeStore) CanSend(ctx context.Context, mobile string, interval time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	last, ok := s.sent[mobile]
	now := time.Now()
	if ok && now.Sub(last) < interval {
		return false, nil
	}
	s.sent[mobile] = now
	return true, nil
}

// GenerateCode 生成 6 位数字验证码（使用 crypto/rand）
func GenerateCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "000000"
	}
	return fmt.Sprintf("%06d", n.Int64())
}

var (
	defaultStore  CodeStore = NewMemoryCodeStore()
	defaultSender Sender    = &MockSender{}
)

// Store 返回默认验证码存储
func Store() CodeStore { return defaultStore }

// SetStore 替换默认验证码存储（如接 Redis）
func SetStore(s CodeStore) { defaultStore = s }

// Sender 返回默认短信发送器
func DefaultSender() Sender { return defaultSender }

// SetSender 替换默认短信发送器（生产接真实服务）
func SetSender(s Sender) { defaultSender = s }
