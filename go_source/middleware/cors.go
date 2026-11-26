package middleware

import (
	"os"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
)

// CORS 跨域资源共享中间件。
// 允许源通过环境变量 CORS_ALLOW_ORIGINS（逗号分隔）配置：
//   - 未配置：开发模式，回显请求 Origin（并允许携带凭证），便于本地联调；
//   - 已配置：仅当请求 Origin 在白名单内才放行，避免生产任意源跨域。
func CORS(r *ghttp.Request) {
	allowed := parseAllowedOrigins(os.Getenv("CORS_ALLOW_ORIGINS"))
	origin := r.Header.Get("Origin")

	allowOrigin := ""
	if origin != "" {
		if len(allowed) == 0 {
			allowOrigin = origin // 开发：回显
		} else if allowed["*"] || allowed[origin] {
			allowOrigin = origin
		}
	}

	if allowOrigin != "" {
		r.Response.CORS(ghttp.CORSOptions{
			AllowOrigin:      allowOrigin,
			AllowCredentials: "true",
			AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
			AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Requested-With",
			MaxAge:           3600,
		})
	} else if origin == "" {
		// 同源/非浏览器请求无需跨域响应头。
		r.Response.CORSDefault()
	}

	if r.Method == "OPTIONS" {
		r.Response.WriteStatus(204)
		r.ExitAll()
		return
	}
	r.Middleware.Next()
}

func parseAllowedOrigins(s string) map[string]bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	m := make(map[string]bool)
	for _, o := range strings.Split(s, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			m[o] = true
		}
	}
	return m
}
