package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DaoGameBet 游戏投注记录表数据访问对象
type DaoGameBet struct{}

// GameBet 全局单例
var GameBet = DaoGameBet{}

// Table 返回表名
func (d DaoGameBet) Table() string { return "game_bet" }

// Ctx 返回带上下文的模型操作句柄
func (d DaoGameBet) Ctx(ctx context.Context) *gdb.Model {
	return g.Model(d.Table()).Ctx(ctx)
}
