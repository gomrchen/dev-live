package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DaoGameThirdAccount 第三方游戏账号表数据访问对象
type DaoGameThirdAccount struct{}

// GameThirdAccount 全局单例
var GameThirdAccount = DaoGameThirdAccount{}

// Table 返回表名
func (d DaoGameThirdAccount) Table() string { return "game_third_account" }

// Ctx 返回带上下文的模型操作句柄
func (d DaoGameThirdAccount) Ctx(ctx context.Context) *gdb.Model {
	return g.Model(d.Table()).Ctx(ctx)
}

// FindByUserChannel 通过用户和渠道查找
func (d DaoGameThirdAccount) FindByUserChannel(ctx context.Context, userID uint64, channel string) *gdb.Model {
	return d.Ctx(ctx).Where("user_id", userID).Where("channel", channel)
}
