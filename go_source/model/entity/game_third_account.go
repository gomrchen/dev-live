package entity

import "github.com/gogf/gf/v2/os/gtime"

// GameThirdAccountEntity 第三方游戏账号映射实体
type GameThirdAccountEntity struct {
	ID        uint64      `json:"id"`
	UserID    uint64      `json:"user_id"`
	Channel   string      `json:"channel"`
	ThirdUID  string      `json:"third_uid"`
	GameCoin  uint64      `json:"game_coin"`
	Status    uint8       `json:"status"`
	CreatedAt *gtime.Time `json:"created_at"`
	UpdatedAt *gtime.Time `json:"updated_at"`
}
