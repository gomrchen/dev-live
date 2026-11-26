package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderEntity order 表实体结构
type OrderEntity struct {
	ID        uint64      `json:"id"         dc:"自增ID"`
	OrderNo   string      `json:"order_no"   dc:"商户订单号"`
	UserID    uint64      `json:"user_id"    dc:"用户ID"`
	Amount    uint64      `json:"amount"     dc:"支付金额（分）"`
	Coin      uint64      `json:"coin"       dc:"充值钻石数"`
	Channel   string      `json:"channel"    dc:"支付渠道 alipay/wx/okpay/usdt"`
	Status    uint8       `json:"status"     dc:"状态 0:待支付 1:已支付 2:已关闭"`
	CreatedAt *gtime.Time `json:"created_at" dc:"创建时间"`
	UpdatedAt *gtime.Time `json:"updated_at" dc:"更新时间"`
	PaidAt    *gtime.Time `json:"paid_at"    dc:"支付时间"`
}
