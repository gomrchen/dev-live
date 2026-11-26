package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DaoGameRound 游戏开奖轮次表数据访问对象
type DaoGameRound struct{}

// GameRound 全局单例
var GameRound = DaoGameRound{}

// Table 返回表名
func (d DaoGameRound) Table() string { return "game_round" }

// Ctx 返回带上下文的模型操作句柄
func (d DaoGameRound) Ctx(ctx context.Context) *gdb.Model {
	return g.Model(d.Table()).Ctx(ctx)
}

// FindByRound 按期号查询
func (d DaoGameRound) FindByRound(ctx context.Context, channel, roundNo string) *gdb.Model {
	return d.Ctx(ctx).Where("channel", channel).Where("round_no", roundNo)
}
