package v1

import (
	"go_source/model/vo"

	"github.com/gogf/gf/v2/frame/g"
)

// SendCodeReq 发送短信验证码请求
type SendCodeReq struct {
	g.Meta `path:"/user/send-code" method:"post" tags:"用户"`
	Mobile string `json:"mobile" v:"required|phone#手机号不能为空|手机号格式不正确"`
}

// SendCodeRes 发送短信验证码响应
type SendCodeRes struct{}

// CodeLoginReq 验证码登录请求
type CodeLoginReq struct {
	g.Meta `path:"/user/code-login" method:"post" tags:"用户"`
	Mobile string `json:"mobile" v:"required|phone#手机号不能为空|手机号格式不正确"`
	Code   string `json:"code"   v:"required#验证码不能为空"`
}

// CodeLoginRes 验证码登录响应
type CodeLoginRes struct {
	Token  string     `json:"token"`
	UserId uint64     `json:"user_id"`
	User   *vo.UserVO `json:"user"`
}
