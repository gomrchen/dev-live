package v1

import "github.com/gogf/gf/v2/frame/g"

// AdminProfileReq 当前管理员信息
type AdminProfileReq struct {
	g.Meta `path:"/profile" method:"get" tags:"管理"`
}

// AdminProfileRes 当前管理员信息响应
type AdminProfileRes struct {
	Username string `json:"username"`
	Role     string `json:"role"`
}

// AdminMenusReq 管理员菜单
type AdminMenusReq struct {
	g.Meta `path:"/menus" method:"get" tags:"管理"`
}

// AdminMenuItem 菜单项
type AdminMenuItem struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	Icon  string `json:"icon"`
	Order int    `json:"order"`
}

// AdminMenusRes 管理员菜单响应
type AdminMenusRes struct {
	Menus []AdminMenuItem `json:"menus"`
}
