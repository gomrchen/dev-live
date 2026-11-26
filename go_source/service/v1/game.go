package v1

import (
	"context"

	apiV1 "go_source/api/v1"
)

// IGame 第三方游戏业务接口
type IGame interface {
	Login(ctx context.Context, req *apiV1.GameLoginReq) (res *apiV1.GameLoginRes, err error)
	Transfer(ctx context.Context, req *apiV1.GameTransferReq) (res *apiV1.GameTransferRes, err error)
	Bets(ctx context.Context, req *apiV1.GameBetListReq) (res *apiV1.GameBetListRes, err error)
	PlaceBet(ctx context.Context, req *apiV1.GamePlaceBetReq) (res *apiV1.GamePlaceBetRes, err error)
	RoundOpen(ctx context.Context, req *apiV1.GameRoundOpenReq) (res *apiV1.GameRoundOpenRes, err error)
}
