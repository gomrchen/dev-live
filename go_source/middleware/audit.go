package middleware

import (
	"os"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
)

// AuditLog 对管理端写操作（POST/PUT/DELETE）做审计，失败只记日志、不影响请求。
func AuditLog(r *ghttp.Request) {
	r.Middleware.Next()
	m := r.Method
	if m != "POST" && m != "PUT" && m != "DELETE" {
		return
	}
	ctx := r.Context()
	username := os.Getenv("ADMIN_USERNAME")
	if username == "" {
		username = "admin"
	}
	role := ""
	if v := r.GetCtxVar("role"); !v.IsNil() {
		role = v.String()
	}
	data := g.Map{
		"username":    username,
		"role":        role,
		"ip":          r.GetClientIp(),
		"method":      m,
		"path":        r.URL.Path,
		"status_code": r.Response.Status,
		"created_at":  gtime.Now(),
	}
	if _, err := g.Model("audit_log").Ctx(ctx).Data(data).Insert(); err != nil {
		g.Log().Errorf(ctx, "[audit] insert failed: %v", err)
	}
}
