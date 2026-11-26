package entity

import "github.com/gogf/gf/v2/os/gtime"

// WalletRecordEntity wallet_record 表实体
type WalletRecordEntity struct {
	ID        uint64      `json:"id"`
	UserID    uint64      `json:"user_id"`
	Type      string      `json:"type"`
	Amount    int64       `json:"amount"`
	Balance   uint64      `json:"balance"`
	Reference string      `json:"reference"`
	Remark    string      `json:"remark"`
	CreatedAt *gtime.Time `json:"created_at"`
}
