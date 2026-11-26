package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"go_source/api/common"
	"go_source/library/token"
)

// bearerToken 从 Authorization: Bearer <token> 中提取 token
func bearerToken(r *ghttp.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

// Auth JWT 鉴权中间件。要求请求头：Authorization: Bearer <token>
// 鉴权通过后，将 user_id / role 注入上下文供后续层读取
func Auth(r *ghttp.Request) {
	tokenStr := bearerToken(r)
	if tokenStr == "" {
		common.Error(r, common.CodeUnauthorized, "未登录或登录已过期")
		r.ExitAll()
		return
	}

	claims, err := token.Parse(tokenStr)
	if err != nil {
		common.Error(r, common.CodeTokenInvalid, "Token 无效或已过期")
		r.ExitAll()
		return
	}

	r.SetCtxVar("user_id", claims.UserID)
	r.SetCtxVar("role", claims.Role)
	r.Middleware.Next()
}

// AuthWS WebSocket 握手鉴权：浏览器无法设置自定义头，允许用 ?token= 作为回退。
// 注意：token 出现在 URL 可能进入代理/访问日志，生产建议用 Sec-WebSocket-Protocol 或一次性票据。
func AuthWS(r *ghttp.Request) {
	tokenStr := bearerToken(r)
	if tokenStr == "" {
		tokenStr = strings.TrimSpace(r.Get("token").String())
	}
	if tokenStr == "" {
		common.Error(r, common.CodeUnauthorized, "未登录或登录已过期")
		r.ExitAll()
		return
	}

	claims, err := token.Parse(tokenStr)
	if err != nil {
		common.Error(r, common.CodeTokenInvalid, "Token 无效或已过期")
		r.ExitAll()
		return
	}

	r.SetCtxVar("user_id", claims.UserID)
	r.SetCtxVar("role", claims.Role)
	r.Middleware.Next()
}
