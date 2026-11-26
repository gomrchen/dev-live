package v1

import (
	"context"

	apiV1 "go_source/api/v1"
)

// IPay 支付业务接口
type IPay interface {
	Recharge(ctx context.Context, req *apiV1.PayRechargeReq) (res *apiV1.PayRechargeRes, err error)
	Notify(ctx context.Context, req *apiV1.PayNotifyReq) (res *apiV1.PayNotifyRes, err error)
}
