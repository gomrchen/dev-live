package v1

import (
	"context"
	"fmt"
	"strconv"
	"time"

	commonV1 "go_source/api/common"
	apiV1 "go_source/api/v1"
	daoV1 "go_source/dao"
	payLib "go_source/library/pay"
	serviceV1 "go_source/service/v1"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

var pay = &sPay{}

// sPay 支付业务逻辑实现
type sPay struct{}

// Pay 返回支付业务逻辑单例
func Pay() *sPay {
	return pay
}

var _ serviceV1.IPay = (*sPay)(nil)

// Recharge 充值下单
func (s *sPay) Recharge(ctx context.Context, req *apiV1.PayRechargeReq) (res *apiV1.PayRechargeRes, err error) {
	userId := ctxUserId(ctx)
	if userId == 0 {
		return nil, gerror.NewCode(commonV1.ErrUnauthorized, "未登录")
	}

	// 生成商户订单号：时间戳 + 用户ID
	orderNo := fmt.Sprintf("%d%d", time.Now().UnixNano(), userId)

	now := gtime.Now()
	_, err = daoV1.Order.Ctx(ctx).Data(map[string]interface{}{
		"order_no":   orderNo,
		"user_id":    userId,
		"amount":     req.Amount,
		"coin":       req.Coin,
		"channel":    req.Channel,
		"status":     0,
		"created_at": now,
		"updated_at": now,
	}).Insert()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "创建订单失败")
	}

	// TODO: 对接具体渠道下单，返回真实支付参数；此处返回签名串占位
	params := map[string]string{
		"order_no": orderNo,
		"amount":   strconv.FormatUint(req.Amount, 10),
		"channel":  req.Channel,
	}
	payParams := payLib.GenerateSign(params)

	return &apiV1.PayRechargeRes{OrderNo: orderNo, PayParams: payParams}, nil
}

// Notify 支付回调：验签 -> 幂等 -> 金额校验 -> 事务入账
func (s *sPay) Notify(ctx context.Context, req *apiV1.PayNotifyReq) (res *apiV1.PayNotifyRes, err error) {
	// 1. 验签
	params := map[string]string{
		"order_no": req.OrderNo,
		"trade_no": req.TradeNo,
		"amount":   strconv.FormatUint(req.Amount, 10),
	}
	if !payLib.VerifySign(params, req.Sign) {
		return &apiV1.PayNotifyRes{Code: "FAIL", Message: "签名校验失败"}, nil
	}

	// 2. 查询订单
	orderRec, err := daoV1.Order.FindByOrderNo(ctx, req.OrderNo).One()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询订单失败")
	}
	if orderRec.IsEmpty() {
		return &apiV1.PayNotifyRes{Code: "FAIL", Message: "订单不存在"}, nil
	}

	status := orderRec["status"].Uint8()
	userId := orderRec["user_id"].Uint64()
	orderCoin := orderRec["coin"].Uint64()
	orderAmount := orderRec["amount"].Uint64()

	if orderAmount == 0 || orderCoin == 0 {
		return &apiV1.PayNotifyRes{Code: "FAIL", Message: "订单金额不合法"}, nil
	}

	// 3. 幂等：已支付直接返回成功，不重复入账
	if status == 1 {
		return &apiV1.PayNotifyRes{Code: "SUCCESS", Message: "ok"}, nil
	}

	// 4. 金额校验
	if orderAmount != req.Amount {
		return &apiV1.PayNotifyRes{Code: "FAIL", Message: "金额不一致"}, nil
	}

	// 5. 事务：更新订单状态 + 加钻石
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 条件更新，只有待支付状态才更新，保证幂等
		result, e := tx.Model(daoV1.Order.Table()).
			Where("order_no", req.OrderNo).
			Where("status", 0).
			Data(map[string]interface{}{
				"status":     1,
				"paid_at":    gtime.Now(),
				"updated_at": gtime.Now(),
			}).Update()
		if e != nil {
			return e
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			// 已被其他回调处理，视为成功
			return nil
		}

		_, e = tx.Model(daoV1.User.Table()).
			Where("id", userId).
			Increment("coin", orderCoin)
		if e != nil {
			return e
		}
		balRow, e := tx.Model(daoV1.User.Table()).Fields("coin").Where("id", userId).One()
		if e != nil {
			return e
		}
		var bal uint64
		if !balRow.IsEmpty() {
			bal = balRow["coin"].Uint64()
		}
		_, e = tx.Model(daoV1.WalletRecord.Table()).Data(g.Map{
			"user_id":    userId,
			"type":       "recharge",
			"amount":     int64(orderCoin),
			"balance":    bal,
			"reference":  req.OrderNo,
			"remark":     "充值到账",
			"created_at": gtime.Now(),
		}).Insert()
		return e
	})
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "支付入账失败")
	}

	return &apiV1.PayNotifyRes{Code: "SUCCESS", Message: "ok"}, nil
}
