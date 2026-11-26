package entity

import "github.com/gogf/gf/v2/os/gtime"

// GameBetEntity 游戏下注记录实体
type GameBetEntity struct {
	ID        uint64      `json:"id"`
	BetNo     string      `json:"bet_no"`
	UserID    uint64      `json:"user_id"`
	Channel   string      `json:"channel"`
	RoundNo   string      `json:"round_no"`
	BetType   string      `json:"bet_type"`
	BetAmount uint64      `json:"bet_amount"`
	WinAmount uint64      `json:"win_amount"`
	Status    uint8       `json:"status"` // 0待开奖 1已中奖 2未中奖
	CreatedAt *gtime.Time `json:"created_at"`
}
