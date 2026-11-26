package middleware

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Logger 请求日志中间件，记录方法、路径、耗时、状态码、客户端 IP
func Logger(r *ghttp.Request) {
	start := time.Now()
	r.Middleware.Next()

	latency := time.Since(start)
	g.Log().Infof(r.GetCtx(),
		"[HTTP] %s %s %d %s %v",
		r.Method,
		r.URL.Path,
		r.Response.Status,
		r.GetClientIp(),
		latency,
	)
}
