package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DaoUser user 表数据访问对象
type DaoUser struct{}

// User 全局单例
var User = DaoUser{}

// Table 返回表名
func (d DaoUser) Table() string {
	return "user"
}

// Ctx 返回带上下文的模型操作句柄
func (d DaoUser) Ctx(ctx context.Context) *gdb.Model {
	return g.Model(d.Table()).Ctx(ctx)
}

// FindByAccount 通过账号或手机号查找用户
func (d DaoUser) FindByAccount(ctx context.Context, account string) *gdb.Model {
	return d.Ctx(ctx).Where("username = ? OR mobile = ?", account, account)
}

// FindById 通过 ID 查找用户
func (d DaoUser) FindById(ctx context.Context, id uint64) *gdb.Model {
	return d.Ctx(ctx).Where("id", id)
}

// Insert 插入新用户，返回自增 ID
func (d DaoUser) Insert(ctx context.Context, data map[string]interface{}) (uint64, error) {
	result, err := d.Ctx(ctx).Data(data).Insert()
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint64(id), nil
}
