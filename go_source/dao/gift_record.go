package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DaoGiftRecord gift_record 表数据访问对象
type DaoGiftRecord struct{}

// GiftRecord 全局单例
var GiftRecord = DaoGiftRecord{}

// Table 返回表名
func (d DaoGiftRecord) Table() string { return "gift_record" }

// Ctx 返回带上下文的模型操作句柄
func (d DaoGiftRecord) Ctx(ctx context.Context) *gdb.Model {
	return g.Model(d.Table()).Ctx(ctx)
}
