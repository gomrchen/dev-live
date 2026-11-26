package entity

import "github.com/gogf/gf/v2/os/gtime"

// SysConfigEntity 系统参数配置实体
type SysConfigEntity struct {
	ID          uint64      `json:"id"`
	ConfigKey   string      `json:"config_key"`
	ConfigValue string      `json:"config_value"`
	Remark      string      `json:"remark"`
	CreatedAt   *gtime.Time `json:"created_at"`
	UpdatedAt   *gtime.Time `json:"updated_at"`
}
