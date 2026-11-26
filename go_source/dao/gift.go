package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DaoGift gift 表数据访问对象
type DaoGift struct{}

// Gift 全局单例
var Gift = DaoGift{}

// Table 返回表名
func (d DaoGift) Table() string {
	return "gift"
}

// Ctx 返回带上下文的模型操作句柄
func (d DaoGift) Ctx(ctx context.Context) *gdb.Model {
	return g.Model(d.Table()).Ctx(ctx)
}

// FindByGiftId 通过业务礼物 ID 查找
func (d DaoGift) FindByGiftId(ctx context.Context, giftId uint64) *gdb.Model {
	return d.Ctx(ctx).Where("gift_id", giftId)
}

// ListOnSale 查询上架礼物
func (d DaoGift) ListOnSale(ctx context.Context) *gdb.Model {
	return d.Ctx(ctx).Where("status", 1).OrderAsc("price")
}
