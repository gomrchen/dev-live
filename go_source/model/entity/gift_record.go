package entity

import "github.com/gogf/gf/v2/os/gtime"

// GiftRecordEntity gift_record 表实体结构
type GiftRecordEntity struct {
	ID        uint64      `json:"id"`
	RoomID    uint64      `json:"room_id"`
	UserID    uint64      `json:"user_id"`
	AnchorID  uint64      `json:"anchor_id"`
	GiftID    uint64      `json:"gift_id"`
	Num       uint64      `json:"num"`
	UnitPrice uint64      `json:"unit_price"`
	Total     uint64      `json:"total"`
	CreatedAt *gtime.Time `json:"created_at"`
}
