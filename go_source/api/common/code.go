package common

import "github.com/gogf/gf/v2/errors/gcode"

// HTTP 响应中的业务状态码（int，用于统一响应体）
const (
	CodeSuccess         = 0
	CodeServerError     = 1
	CodeInvalidParam    = 2
	CodeUnauthorized    = 401
	CodeForbidden       = 403
	CodeNotFound        = 404
	CodeTooManyRequests = 429
	CodeTokenInvalid    = 7001
)

// 业务错误（gcode.Code，供 gerror.NewCode / WrapCode 使用）
var (
	ErrServerError     = gcode.New(CodeServerError, "服务器内部错误", nil)
	ErrInvalidParam    = gcode.New(CodeInvalidParam, "参数错误", nil)
	ErrUnauthorized    = gcode.New(CodeUnauthorized, "未授权", nil)
	ErrForbidden       = gcode.New(CodeForbidden, "禁止访问", nil)
	ErrTokenInvalid    = gcode.New(CodeTokenInvalid, "Token 无效或过期", nil)
	ErrTooManyRequests = gcode.New(CodeTooManyRequests, "请求过于频繁", nil)
	ErrDbError         = gcode.New(5001, "数据库操作错误", nil)
	ErrUserNotExist    = gcode.New(6001, "用户不存在", nil)
	ErrUserPasswordErr = gcode.New(6002, "密码错误", nil)
	ErrLiveNotFound    = gcode.New(8001, "直播间不存在", nil)
	ErrNotFound        = gcode.New(CodeNotFound, "资源不存在", nil)
)
