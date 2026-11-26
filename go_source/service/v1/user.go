package v1

import (
	"context"

	apiV1 "go_source/api/v1"
)

// IUser 用户业务接口
type IUser interface {
	Login(ctx context.Context, req *apiV1.UserLoginReq) (res *apiV1.UserLoginRes, err error)
	Register(ctx context.Context, req *apiV1.UserRegisterReq) (res *apiV1.UserRegisterRes, err error)
	Info(ctx context.Context, req *apiV1.UserInfoReq) (res *apiV1.UserInfoRes, err error)
	SendCode(ctx context.Context, req *apiV1.SendCodeReq) (res *apiV1.SendCodeRes, err error)
	CodeLogin(ctx context.Context, req *apiV1.CodeLoginReq) (res *apiV1.CodeLoginRes, err error)
}
