package middleware

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"

	"go_source/api/common"
)

// Recovery 全局异常恢复中间件，防止 panic 导致连接中断，并返回标准错误体
func Recovery(r *ghttp.Request) {
	defer func() {
		if err := recover(); err != nil {
			code := common.CodeServerError
			msg := "服务器内部错误"

			// 若 recover 的是 gerror，提取其 code 与 message
			if gErr, ok := err.(*gerror.Error); ok {
				code = gErr.Code().Code()
				msg = gErr.Error()
			} else if str, ok := err.(string); ok {
				msg = str
			}

			common.Error(r, code, msg)
			r.ExitAll()
		}
	}()

	r.Middleware.Next()
}
