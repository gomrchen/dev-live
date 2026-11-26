package v1

import (
	"context"

	apiV1 "go_source/api/v1"
	logicV1 "go_source/logic/v1"
)

type authController struct{}

// Auth 认证控制器单例（免鉴权：登录、注册）
var Auth = authController{}

// Login 用户登录
func (c *authController) Login(ctx context.Context, req *apiV1.UserLoginReq) (res *apiV1.UserLoginRes, err error) {
	return logicV1.User().Login(ctx, req)
}

// Register 用户注册
func (c *authController) Register(ctx context.Context, req *apiV1.UserRegisterReq) (res *apiV1.UserRegisterRes, err error) {
	return logicV1.User().Register(ctx, req)
}

// SendCode 发送短信验证码
func (c *authController) SendCode(ctx context.Context, req *apiV1.SendCodeReq) (res *apiV1.SendCodeRes, err error) {
	return logicV1.User().SendCode(ctx, req)
}

// CodeLogin 验证码登录
func (c *authController) CodeLogin(ctx context.Context, req *apiV1.CodeLoginReq) (res *apiV1.CodeLoginRes, err error) {
	return logicV1.User().CodeLogin(ctx, req)
}
