package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserEntity user 表实体结构
type UserEntity struct {
	Id        uint64      `json:"id"         dc:"自增ID"`
	Username  string      `json:"username"   dc:"登录账号"`
	Password  string      `json:"-"          dc:"登录密码（不返回前端）"`
	Nickname  string      `json:"nickname"   dc:"昵称"`
	Mobile    string      `json:"mobile"     dc:"手机号"`
	Avatar    string      `json:"avatar"     dc:"头像"`
	Coin      uint64      `json:"coin"       dc:"余额（分）"`
	Status    uint8       `json:"status"     dc:"状态 1:正常 2:禁用"`
	CreatedAt *gtime.Time `json:"created_at" dc:"创建时间"`
	UpdatedAt *gtime.Time `json:"updated_at" dc:"更新时间"`
}
