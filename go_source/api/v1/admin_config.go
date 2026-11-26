package v1

import "github.com/gogf/gf/v2/frame/g"

// SysConfigListReq 系统参数列表
type SysConfigListReq struct {
	g.Meta `path:"/configs" method:"get" tags:"管理"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"50"`
}

// SysConfigItem 系统参数项
type SysConfigItem struct {
	ID          uint64 `json:"id"`
	ConfigKey   string `json:"config_key"`
	ConfigValue string `json:"config_value"`
	Remark      string `json:"remark"`
}

// SysConfigListRes 系统参数列表响应
type SysConfigListRes struct {
	List  []SysConfigItem `json:"list"`
	Total int             `json:"total"`
}

// SysConfigSetReq 设置系统参数
type SysConfigSetReq struct {
	g.Meta      `path:"/configs/{config_key}" method:"put" tags:"管理"`
	ConfigKey   string `json:"config_key" in:"path"`
	ConfigValue string `json:"config_value" v:"required#参数值不能为空"`
	Remark      string `json:"remark"`
}

// SysConfigSetRes 设置系统参数响应
type SysConfigSetRes struct {
	ConfigKey   string `json:"config_key"`
	ConfigValue string `json:"config_value"`
}
