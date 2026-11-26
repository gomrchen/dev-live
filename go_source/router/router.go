package router

import (
	"context"
	"strings"

	controllerV1 "go_source/controller/v1"
	wsLib "go_source/library/ws"
	"go_source/middleware"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Register 注册全局 HTTP 路由
func Register(s *ghttp.Server) {
	group := s.Group("/api/v1")
	group.Middleware(middleware.Response, middleware.CORS, middleware.Logger, middleware.Recovery, middleware.IPBlacklist, middleware.RateLimit)

	// 免鉴权：认证、支付回调、管理员登录
	group.Bind(controllerV1.Auth, controllerV1.PayNotify, controllerV1.AdminLogin)

	// 普通用户鉴权
	authGroup := group.Group("")
	authGroup.Middleware(middleware.Auth)
	authGroup.Bind(controllerV1.User, controllerV1.Live, controllerV1.Pay, controllerV1.Wallet, controllerV1.Game)

	// 后台鉴权（当前仍复用 JWT；上线前应配置独立管理员角色白名单与权限模型）
	adminGroup := group.Group("/admin")
	adminGroup.Middleware(middleware.Auth, middleware.RequireAdmin, middleware.AuditLog)
	adminGroup.Bind(controllerV1.Admin, controllerV1.AdminGame)

	// WebSocket 实时通道（握手需鉴权）
	wsGroup := s.Group("/")
	wsGroup.Middleware(middleware.CORS, middleware.Recovery, middleware.AuthWS)
	wsGroup.ALL("/ws", func(r *ghttp.Request) {
		userID := r.GetCtxVar("user_id").Uint64()
		wsLib.Serve(r, userID)
	})

	// 健康检查（免鉴权）
	s.BindHandler("/healthz", func(r *ghttp.Request) {
		r.Response.WriteJson(g.Map{"status": "ok"})
	})
	s.BindHandler("/readyz", func(r *ghttp.Request) {
		ctx := r.Context()
		checks := g.Map{"database": probeDB(ctx), "redis": probeRedis(ctx)}
		ready := checks["database"] == "ok" && checks["redis"] != "error"
		if !ready {
			r.Response.WriteStatus(503)
			r.Response.WriteJson(g.Map{"status": "not_ready", "checks": checks})
			return
		}
		r.Response.WriteJson(g.Map{"status": "ready", "checks": checks})
	})
}

// probeDB 探测数据库连通性，未配置或异常均安全返回状态字符串
func probeDB(ctx context.Context) (status string) {
	status = "error"
	defer func() {
		if recover() != nil {
			status = "error"
		}
	}()
	if _, err := g.DB().Ctx(ctx).Query(ctx, "SELECT 1"); err != nil {
		return "error"
	}
	return "ok"
}

// probeRedis 探测 Redis 连通性；未配置视为 disabled（非致命，Redis 仅用于可选的多节点广播）
func probeRedis(ctx context.Context) (status string) {
	status = "error"
	defer func() {
		if recover() != nil {
			status = "disabled"
		}
	}()
	if _, err := g.Redis().Do(ctx, "PING"); err != nil {
		if strings.Contains(err.Error(), "no configuration") {
			return "disabled"
		}
		return "error"
	}
	return "ok"
}
