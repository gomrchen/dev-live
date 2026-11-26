package v1

import "github.com/gogf/gf/v2/frame/g"

// PayRechargeReq 充值下单请求
type PayRechargeReq struct {
	g.Meta  `path:"/pay/recharge" method:"post" tags:"支付"`
	Channel string `json:"channel" v:"required|in:alipay,wx,okpay,usdt#渠道不能为空|渠道不合法"`
	Amount  uint64 `json:"amount"  v:"required#金额不能为空|金额至少为1分"`
	Coin    uint64 `json:"coin"    v:"required#钻石数不能为空|钻石数至少为1"`
}

// PayRechargeRes 充值下单响应
type PayRechargeRes struct {
	OrderNo   string `json:"order_no"`
	PayParams string `json:"pay_params"`
}

// PayNotifyReq 支付回调请求（渠道服务端回调，无需登录，需验签）
type PayNotifyReq struct {
	g.Meta  `path:"/pay/notify" method:"post" tags:"支付"`
	OrderNo string `json:"order_no" v:"required#订单号不能为空"`
	TradeNo string `json:"trade_no"`
	Amount  uint64 `json:"amount"   v:"required#金额不能为空|金额至少为1分"`
	Sign    string `json:"sign"     v:"required#签名不能为空"`
}

// PayNotifyRes 支付回调响应
type PayNotifyRes struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
