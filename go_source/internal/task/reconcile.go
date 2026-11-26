package task

import (
	"context"

	"go_source/dao"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/gtime"
)

// RegisterReconcile 注册对账/统计任务
func RegisterReconcile(ctx context.Context) {
	// 每天凌晨 2 点汇总当日流水与订单，输出诊断日志（生产应对接财务系统与告警）
	if _, err := gcron.AddSingleton(ctx, "0 0 2 * * *", dailyReconcile); err != nil {
		g.Log().Errorf(ctx, "[task] register dailyReconcile failed: %v", err)
	}
}

func dailyReconcile(ctx context.Context) {
	start := gtime.Now().StartOfDay()
	end := gtime.Now().EndOfDay()

	// 当日充值订单数
	orderCount, err := dao.Order.Ctx(ctx).
		Where("status", 1).
		Where("paid_at >= ?", start).
		Where("paid_at <= ?", end).
		Count()
	if err != nil {
		g.Log().Errorf(ctx, "[reconcile] count paid orders failed: %v", err)
	}

	// 当日礼物流水总额
	giftSumRow, err := dao.GiftRecord.Ctx(ctx).
		Fields("SUM(total) AS total").
		Where("created_at >= ?", start).
		Where("created_at <= ?", end).
		One()
	var giftSum uint64
	if err == nil && !giftSumRow.IsEmpty() {
		giftSum = giftSumRow["total"].Uint64()
	} else if err != nil {
		g.Log().Errorf(ctx, "[reconcile] sum gift records failed: %v", err)
	}

	// 当日提现申请数
	withdrawCount, err := dao.Withdraw.Ctx(ctx).
		Where("created_at >= ?", start).
		Where("created_at <= ?", end).
		Count()
	if err != nil {
		g.Log().Errorf(ctx, "[reconcile] count withdraws failed: %v", err)
	}

	g.Log().Infof(ctx, "[reconcile] day=%s paidOrders=%d giftTotal=%d withdraws=%d",
		start.Format("Y-m-d"), orderCount, giftSum, withdrawCount)
}
