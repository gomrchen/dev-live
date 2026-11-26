package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DaoWalletRecord wallet_record 表数据访问对象
type DaoWalletRecord struct{}

// WalletRecord 全局单例
var WalletRecord = DaoWalletRecord{}

// Table 返回表名
func (d DaoWalletRecord) Table() string { return "wallet_record" }

// Ctx 返回带上下文的模型操作句柄
func (d DaoWalletRecord) Ctx(ctx context.Context) *gdb.Model {
	return g.Model(d.Table()).Ctx(ctx)
}
