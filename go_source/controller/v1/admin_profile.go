package v1

import (
	"context"

	apiV1 "go_source/api/v1"
	logicV1 "go_source/logic/v1"
)

// Profile 当前管理员信息
func (c *adminController) Profile(ctx context.Context, req *apiV1.AdminProfileReq) (*apiV1.AdminProfileRes, error) {
	return logicV1.Admin().Profile(ctx, req)
}

// Menus 管理后台菜单
func (c *adminController) Menus(ctx context.Context, req *apiV1.AdminMenusReq) (*apiV1.AdminMenusRes, error) {
	return logicV1.Admin().Menus(ctx, req)
}
