package v1

import "github.com/gogf/gf/v2/frame/g"

// AdminLoginReq 管理员登录请求（凭据来自服务端环境变量，不接受客户端注册管理员）
type AdminLoginReq struct {
	g.Meta   `path:"/admin/login" method:"post" tags:"管理"`
	Username string `json:"username" v:"required#用户名不能为空"`
	Password string `json:"password" v:"required#密码不能为空"`
}

// AdminLoginRes 管理员登录响应
type AdminLoginRes struct {
	Token string `json:"token"`
	Role  string `json:"role"`
}

// AdminUserListReq 管理端用户列表
type AdminUserListReq struct {
	g.Meta `path:"/users" method:"get" tags:"管理"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

// AdminUserListRes 用户列表响应
type AdminUserListRes struct {
	List  []AdminUserItem `json:"list"`
	Total int             `json:"total"`
}

// AdminUserItem 管理端用户项
type AdminUserItem struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	Mobile   string `json:"mobile"`
	Status   uint8  `json:"status"`
	Coin     uint64 `json:"coin"`
}

// AdminUserStatusReq 修改用户状态
type AdminUserStatusReq struct {
	g.Meta `path:"/users/{id}/status" method:"put" tags:"管理"`
	ID     uint64 `json:"id" in:"path" v:"required#用户ID不能为空"`
	Status uint8  `json:"status" v:"required|in:1,2#状态不能为空|状态不合法"`
}

// AdminOrderListReq 管理端订单列表
type AdminOrderListReq struct {
	g.Meta `path:"/orders" method:"get" tags:"管理"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

// AdminOrderListRes 订单列表响应
type AdminOrderListRes struct {
	List  []AdminOrderItem `json:"list"`
	Total int              `json:"total"`
}

// AdminOrderItem 管理端订单项
type AdminOrderItem struct {
	OrderNo string `json:"order_no"`
	UserID  uint64 `json:"user_id"`
	Amount  uint64 `json:"amount"`
	Coin    uint64 `json:"coin"`
	Status  uint8  `json:"status"`
}
