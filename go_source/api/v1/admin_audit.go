package v1

import "github.com/gogf/gf/v2/frame/g"

// AdminAuditListReq 审计日志列表
type AdminAuditListReq struct {
	g.Meta `path:"/audit-logs" method:"get" tags:"管理"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

// AdminAuditItem 审计日志项
type AdminAuditItem struct {
	ID         uint64 `json:"id"`
	Username   string `json:"username"`
	Role       string `json:"role"`
	IP         string `json:"ip"`
	Method     string `json:"method"`
	Path       string `json:"path"`
	StatusCode int    `json:"status_code"`
	CreatedAt  string `json:"created_at"`
}

// AdminAuditListRes 审计日志列表响应
type AdminAuditListRes struct {
	List  []AdminAuditItem `json:"list"`
	Total int              `json:"total"`
}
