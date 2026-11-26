package v1

import (
	"context"

	apiV1 "go_source/api/v1"
	logicV1 "go_source/logic/v1"
)

type userController struct{}

// User 用户控制器单例（需鉴权，仅保留 Info）
var User = userController{}

// Info 获取当前用户信息
func (c *userController) Info(ctx context.Context, req *apiV1.UserInfoReq) (res *apiV1.UserInfoRes, err error) {
	return logicV1.User().Info(ctx, req)
}
