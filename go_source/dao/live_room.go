package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DaoLiveRoom live_room 表数据访问对象
type DaoLiveRoom struct{}

// LiveRoom 全局单例
var LiveRoom = DaoLiveRoom{}

// Table 返回表名
func (d DaoLiveRoom) Table() string {
	return "live_room"
}

// Ctx 返回带上下文的模型操作句柄
func (d DaoLiveRoom) Ctx(ctx context.Context) *gdb.Model {
	return g.Model(d.Table()).Ctx(ctx)
}
