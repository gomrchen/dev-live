package middleware

import (
	"go_source/api/common"

	"github.com/gogf/gf/v2/net/ghttp"
)

// RequireAdmin 拒绝非管理员角色访问后台 API
func RequireAdmin(r *ghttp.Request) {
	if r.GetCtxVar("role").String() != "admin" {
		common.Error(r, common.CodeForbidden, "无后台管理权限")
		r.ExitAll()
		return
	}
	r.Middleware.Next()
}
