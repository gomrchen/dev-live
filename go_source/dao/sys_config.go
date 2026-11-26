package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DaoSysConfig sys_config 表数据访问对象
type DaoSysConfig struct{}

// SysConfig 全局单例
var SysConfig = DaoSysConfig{}

// Table 返回表名
func (d DaoSysConfig) Table() string { return "sys_config" }

// Ctx 返回带上下文的模型操作句柄
func (d DaoSysConfig) Ctx(ctx context.Context) *gdb.Model {
	return g.Model(d.Table()).Ctx(ctx)
}

// FindByKey 按配置键查询
func (d DaoSysConfig) FindByKey(ctx context.Context, key string) *gdb.Model {
	return d.Ctx(ctx).Where("config_key", key)
}
