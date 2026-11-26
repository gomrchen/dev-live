package middleware

import (
	"sync"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"

	"go_source/api/common"
)

// limitBucket 固定窗口计数器
type limitBucket struct {
	count   int
	resetAt time.Time
}

var (
	limitMu      sync.Mutex
	limitBuckets = make(map[string]*limitBucket)
	limitJanitor sync.Once
)

// startJanitor 定期清理过期桶，避免内存无限增长
func startJanitor() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			now := time.Now()
			limitMu.Lock()
			for k, b := range limitBuckets {
				if now.After(b.resetAt) {
					delete(limitBuckets, k)
				}
			}
			limitMu.Unlock()
		}
	}()
}

// RateLimit 基于 IP+路径 的固定窗口限流骨架，默认每分钟 100 次
// 生产环境建议替换为 Redis 令牌桶/滑动窗口，支持多节点
func RateLimit(r *ghttp.Request) {
	const (
		maxCount = 100
		window   = time.Minute
	)

	key := r.GetClientIp() + ":" + r.URL.Path
	now := time.Now()

	limitJanitor.Do(startJanitor)

	limitMu.Lock()
	b, ok := limitBuckets[key]
	if !ok || now.After(b.resetAt) {
		b = &limitBucket{count: 0, resetAt: now.Add(window)}
		limitBuckets[key] = b
	}
	b.count++
	over := b.count > maxCount
	limitMu.Unlock()

	if over {
		common.Error(r, common.CodeTooManyRequests, "请求过于频繁，请稍后再试")
		r.ExitAll()
		return
	}
	r.Middleware.Next()
}
