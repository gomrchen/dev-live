package v1

import "github.com/gogf/gf/v2/frame/g"

// WalletInfoReq 钱包余额请求
type WalletInfoReq struct {
	g.Meta `path:"/wallet/info" method:"get" tags:"钱包"`
}

// WalletInfoRes 钱包余额响应
type WalletInfoRes struct {
	Coin uint64 `json:"coin"`
}

// WalletRecordsReq 收支明细请求
type WalletRecordsReq struct {
	g.Meta `path:"/wallet/records" method:"get" tags:"钱包"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

// WalletRecordItem 收支明细
type WalletRecordItem struct {
	ID        uint64 `json:"id"`
	Type      string `json:"type"`
	Amount    int64  `json:"amount"`
	Balance   uint64 `json:"balance"`
	Reference string `json:"reference"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"created_at"`
}

// WalletRecordsRes 收支明细响应
type WalletRecordsRes struct {
	List  []WalletRecordItem `json:"list"`
	Total int                `json:"total"`
}

// WithdrawApplyReq 提现申请请求
type WithdrawApplyReq struct {
	g.Meta      `path:"/wallet/withdraw" method:"post" tags:"钱包"`
	Amount      uint64 `json:"amount" v:"required#提现金额不能为空|提现金额必须大于0"`
	Channel     string `json:"channel" v:"required|in:bank,alipay,usdt#提现渠道不能为空|提现渠道不合法"`
	Account     string `json:"account" v:"required#收款账号不能为空"`
	AccountName string `json:"account_name" v:"required#收款人不能为空"`
}

// WithdrawApplyRes 提现申请响应
type WithdrawApplyRes struct {
	WithdrawNo string `json:"withdraw_no"`
	Status     uint8  `json:"status"`
}
