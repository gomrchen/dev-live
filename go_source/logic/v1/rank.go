package v1

import (
	"context"

	commonV1 "go_source/api/common"
	apiV1 "go_source/api/v1"
	daoV1 "go_source/dao"

	"github.com/gogf/gf/v2/errors/gerror"
)

// Rank 直播间贡献榜（按送礼总额聚合）
func (s *sLive) Rank(ctx context.Context, req *apiV1.RankReq) (res *apiV1.RankRes, err error) {
	limit := req.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	records, err := daoV1.GiftRecord.Ctx(ctx).
		Where("room_id", req.RoomID).
		Fields("user_id, SUM(total) AS total").
		Group("user_id").
		OrderDesc("total").
		Limit(limit).
		All()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询榜单失败")
	}

	list := make([]apiV1.RankItem, 0, len(records))
	for _, rec := range records {
		list = append(list, apiV1.RankItem{
			UserID: rec["user_id"].Uint64(),
			Total:  rec["total"].Uint64(),
		})
	}
	return &apiV1.RankRes{List: list}, nil
}
