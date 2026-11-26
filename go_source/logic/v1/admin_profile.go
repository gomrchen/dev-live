package v1

import (
	"context"
	"os"

	apiV1 "go_source/api/v1"
)

// Profile 返回当前管理员信息（用户名来自环境变量）
func (s *sAdmin) Profile(ctx context.Context, req *apiV1.AdminProfileReq) (*apiV1.AdminProfileRes, error) {
	username := os.Getenv("ADMIN_USERNAME")
	if username == "" {
		username = "admin"
	}
	return &apiV1.AdminProfileRes{Username: username, Role: "admin"}, nil
}

// Menus 返回管理后台菜单树（静态定义，供前端按需渲染并做路由白名单）
func (s *sAdmin) Menus(ctx context.Context, req *apiV1.AdminMenusReq) (*apiV1.AdminMenusRes, error) {
	menus := []apiV1.AdminMenuItem{
		{Path: "/dashboard", Title: "仪表盘", Icon: "dashboard", Order: 1},
		{Path: "/users", Title: "用户管理", Icon: "people", Order: 2},
		{Path: "/orders", Title: "订单管理", Icon: "receipt", Order: 3},
		{Path: "/withdraws", Title: "提现审核", Icon: "cash", Order: 4},
		{Path: "/gifts", Title: "礼物管理", Icon: "gift", Order: 5},
		{Path: "/rooms", Title: "直播间管理", Icon: "video", Order: 6},
		{Path: "/configs", Title: "系统参数", Icon: "settings", Order: 7},
		{Path: "/game-round", Title: "游戏开奖", Icon: "game", Order: 8},
		{Path: "/audit-logs", Title: "操作审计", Icon: "document", Order: 9},
	}
	return &apiV1.AdminMenusRes{Menus: menus}, nil
}
