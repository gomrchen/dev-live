package task

import (
	"context"
	"time"

	"go_source/dao"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/gtime"
)

// Register 注册定时任务
func Register(ctx context.Context) {
	// 每 5 分钟关闭超时未支付订单（下单 30 分钟未支付）
	if _, err := gcron.AddSingleton(ctx, "0 */5 * * * *", closeExpiredOrders); err != nil {
		g.Log().Errorf(ctx, "[task] register closeExpiredOrders failed: %v", err)
	}
	g.Log().Info(ctx, "[task] scheduled tasks registered")
	RegisterReconcile(ctx)
}

func closeExpiredOrders(ctx context.Context) {
	deadline := gtime.Now().Add(-30 * time.Minute)
	result, err := dao.Order.Ctx(ctx).
		Where("status", 0).
		Where("created_at < ?", deadline).
		Data(map[string]interface{}{"status": 2}).
		Update()
	if err != nil {
		g.Log().Errorf(ctx, "[task] close expired orders failed: %v", err)
		return
	}
	if n, _ := result.RowsAffected(); n > 0 {
		g.Log().Infof(ctx, "[task] closed %d expired orders", n)
	}
}
