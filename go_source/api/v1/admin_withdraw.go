package v1

import "github.com/gogf/gf/v2/frame/g"

// AdminWithdrawListReq 管理端提现列表
type AdminWithdrawListReq struct {
	g.Meta `path:"/withdraws" method:"get" tags:"管理"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
	Status int `json:"status"`
}

// AdminWithdrawItem 管理端提现项
type AdminWithdrawItem struct {
	WithdrawNo string `json:"withdraw_no"`
	UserID     uint64 `json:"user_id"`
	Amount     uint64 `json:"amount"`
	Channel    string `json:"channel"`
	Status     uint8  `json:"status"`
	CreatedAt  string `json:"created_at"`
}

// AdminWithdrawListRes 提现列表响应
type AdminWithdrawListRes struct {
	List  []AdminWithdrawItem `json:"list"`
	Total int                 `json:"total"`
}

// AdminWithdrawReviewReq 审核提现
type AdminWithdrawReviewReq struct {
	g.Meta     `path:"/withdraws/{withdraw_no}/review" method:"put" tags:"管理"`
	WithdrawNo string `json:"withdraw_no" in:"path" v:"required#提现单号不能为空"`
	Approved   bool   `json:"approved"`
	Remark     string `json:"remark"`
}
