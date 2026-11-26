package entity

import "github.com/gogf/gf/v2/os/gtime"

// AuditLogEntity 管理操作审计日志实体（敏感字段不返回前端）
type AuditLogEntity struct {
	ID         uint64      `json:"id"`
	Username   string      `json:"username"`
	Role       string      `json:"role"`
	IP         string      `json:"ip"`
	Method     string      `json:"method"`
	Path       string      `json:"path"`
	StatusCode int         `json:"status_code"`
	CreatedAt  *gtime.Time `json:"created_at"`
}
