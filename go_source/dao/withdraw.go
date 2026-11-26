package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DaoWithdraw withdraw 表数据访问对象
type DaoWithdraw struct{}

// Withdraw 全局单例
var Withdraw = DaoWithdraw{}

// Table 返回表名
func (d DaoWithdraw) Table() string { return "withdraw" }

// Ctx 返回带上下文的模型操作句柄
func (d DaoWithdraw) Ctx(ctx context.Context) *gdb.Model {
	return g.Model(d.Table()).Ctx(ctx)
}

// FindByNo 按提现单号查询
func (d DaoWithdraw) FindByNo(ctx context.Context, no string) *gdb.Model {
	return d.Ctx(ctx).Where("withdraw_no", no)
}
