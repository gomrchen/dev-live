package common

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

// ApiResponse 统一 JSON 响应体
type ApiResponse struct {
	Code    int         `json:"code"`    // 业务状态码：0 成功，>0 失败
	Message string      `json:"message"` // 提示信息
	Data    interface{} `json:"data"`    // 业务数据
}

// WriteJson 统一写入 JSON 响应
func WriteJson(r *ghttp.Request, code int, message string, data interface{}) {
	r.Response.WriteJson(ApiResponse{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

// Success 成功响应
func Success(r *ghttp.Request, data interface{}) {
	WriteJson(r, 0, "success", data)
}

// Error 失败响应
func Error(r *ghttp.Request, code int, message string) {
	WriteJson(r, code, message, nil)
}
