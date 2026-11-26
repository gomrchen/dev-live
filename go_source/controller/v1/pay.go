package v1

import (
	"context"

	apiV1 "go_source/api/v1"
	logicV1 "go_source/logic/v1"
)

type payController struct{}

// Pay 支付控制器单例（需鉴权：下单）
var Pay = payController{}

// Recharge 充值下单
func (c *payController) Recharge(ctx context.Context, req *apiV1.PayRechargeReq) (res *apiV1.PayRechargeRes, err error) {
	return logicV1.Pay().Recharge(ctx, req)
}

type payNotifyController struct{}

// PayNotify 支付回调控制器单例（免鉴权：渠道回调）
var PayNotify = payNotifyController{}

// Notify 支付回调
func (c *payNotifyController) Notify(ctx context.Context, req *apiV1.PayNotifyReq) (res *apiV1.PayNotifyRes, err error) {
	return logicV1.Pay().Notify(ctx, req)
}
