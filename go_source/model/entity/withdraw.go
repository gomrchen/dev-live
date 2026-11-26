package entity

import "github.com/gogf/gf/v2/os/gtime"

// WithdrawEntity withdraw 表实体
type WithdrawEntity struct {
	ID          uint64      `json:"id"`
	WithdrawNo  string      `json:"withdraw_no"`
	UserID      uint64      `json:"user_id"`
	Amount      uint64      `json:"amount"`
	Channel     string      `json:"channel"`
	Account     string      `json:"-"`
	AccountName string      `json:"-"`
	Status      uint8       `json:"status"`
	Remark      string      `json:"remark"`
	CreatedAt   *gtime.Time `json:"created_at"`
	UpdatedAt   *gtime.Time `json:"updated_at"`
}
