package entity

import "github.com/gogf/gf/v2/os/gtime"

// GameRoundEntity 游戏开奖轮次实体
type GameRoundEntity struct {
	ID        uint64      `json:"id"`
	Channel   string      `json:"channel"`
	RoundNo   string      `json:"round_no"`
	Result    string      `json:"result"`
	Status    uint8       `json:"status"` // 0待开奖 1已开奖
	OpenedAt  *gtime.Time `json:"opened_at"`
	CreatedAt *gtime.Time `json:"created_at"`
	UpdatedAt *gtime.Time `json:"updated_at"`
}
