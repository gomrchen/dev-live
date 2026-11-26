package v1

import (
	"go_source/model/vo"

	"github.com/gogf/gf/v2/frame/g"
)

// UserLoginReq 用户登录请求
type UserLoginReq struct {
	g.Meta   `path:"/user/login" method:"post" tags:"用户"`
	Account  string `json:"account"  v:"required#账号不能为空"`
	Password string `json:"password" v:"required#密码不能为空"`
}

// UserLoginRes 用户登录响应
type UserLoginRes struct {
	Token  string     `json:"token"`
	UserId uint64     `json:"user_id"`
	User   *vo.UserVO `json:"user"`
}

// UserRegisterReq 用户注册请求
type UserRegisterReq struct {
	g.Meta   `path:"/user/register" method:"post" tags:"用户"`
	Username string `json:"username" v:"required|length:4,20#用户名不能为空|用户名长度为4-20"`
	Password string `json:"password" v:"required|length:6,32#密码不能为空|密码长度为6-32"`
	Nickname string `json:"nickname"`
	Mobile   string `json:"mobile"   v:"phone#手机号格式不正确"`
}

// UserRegisterRes 用户注册响应
type UserRegisterRes struct {
	UserId uint64 `json:"user_id"`
}

// UserInfoReq 获取当前登录用户信息
type UserInfoReq struct {
	g.Meta `path:"/user/info" method:"get" tags:"用户"`
}

// UserInfoRes 当前用户信息响应
type UserInfoRes struct {
	UserId   uint64 `json:"user_id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Coin     uint64 `json:"coin"`
	Mobile   string `json:"mobile"`
}
