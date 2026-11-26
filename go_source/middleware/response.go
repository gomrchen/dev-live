package middleware

import (
	"errors"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gvalid"

	"go_source/api/common"
)

// ResolveErrorCode 根据错误类型解析业务状态码（便于单测，不依赖 HTTP 上下文）
func ResolveErrorCode(err error) int {
	if err == nil {
		return common.CodeSuccess
	}
	code := common.CodeServerError
	var gErr *gerror.Error
	var validErr gvalid.Error
	switch {
	case errors.As(err, &gErr):
		code = gErr.Code().Code()
	case errors.As(err, &validErr):
		code = common.CodeInvalidParam
	}
	return code
}

// Response 统一响应包装中间件：
// - 业务已直接写入响应（如鉴权失败）则跳过
// - 有错误时统一输出标准错误体
// - 成功时把 handler 返回值包装进 data 字段
func Response(r *ghttp.Request) {
	r.Middleware.Next()

	// 已有中间件/处理函数直接写入响应，避免重复
	if r.Response.BufferLength() > 0 {
		return
	}

	if err := r.GetError(); err != nil {
		common.Error(r, ResolveErrorCode(err), err.Error())
		return
	}

	common.Success(r, r.GetHandlerResponse())
}
