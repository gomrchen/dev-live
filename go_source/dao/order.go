package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DaoOrder order 表数据访问对象
type DaoOrder struct{}

// Order 全局单例
var Order = DaoOrder{}

// Table 返回表名
func (d DaoOrder) Table() string {
	return "order"
}

// Ctx 返回带上下文的模型操作句柄
func (d DaoOrder) Ctx(ctx context.Context) *gdb.Model {
	return g.Model(d.Table()).Ctx(ctx)
}

// FindByOrderNo 通过商户订单号查找
func (d DaoOrder) FindByOrderNo(ctx context.Context, orderNo string) *gdb.Model {
	return d.Ctx(ctx).Where("order_no", orderNo)
}
