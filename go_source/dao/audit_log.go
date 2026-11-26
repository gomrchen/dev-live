package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DaoAuditLog audit_log 表数据访问对象
type DaoAuditLog struct{}

// AuditLog 全局单例
var AuditLog = DaoAuditLog{}

// Table 返回表名
func (d DaoAuditLog) Table() string { return "audit_log" }

// Ctx 返回带上下文的模型操作句柄
func (d DaoAuditLog) Ctx(ctx context.Context) *gdb.Model {
	return g.Model(d.Table()).Ctx(ctx)
}
