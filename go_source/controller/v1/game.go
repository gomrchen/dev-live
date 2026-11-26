package v1

import (
	"context"

	apiV1 "go_source/api/v1"
	logicV1 "go_source/logic/v1"
)

type gameController struct{}

// Game 游戏控制器单例（用户端）
var Game = gameController{}

// Login 第三方游戏登录
func (c *gameController) Login(ctx context.Context, req *apiV1.GameLoginReq) (*apiV1.GameLoginRes, error) {
	return logicV1.Game().Login(ctx, req)
}

// Transfer 游戏额度转换
func (c *gameController) Transfer(ctx context.Context, req *apiV1.GameTransferReq) (*apiV1.GameTransferRes, error) {
	return logicV1.Game().Transfer(ctx, req)
}

// Bets 游戏投注记录
func (c *gameController) Bets(ctx context.Context, req *apiV1.GameBetListReq) (*apiV1.GameBetListRes, error) {
	return logicV1.Game().Bets(ctx, req)
}

// PlaceBet 下注
func (c *gameController) PlaceBet(ctx context.Context, req *apiV1.GamePlaceBetReq) (*apiV1.GamePlaceBetRes, error) {
	return logicV1.Game().PlaceBet(ctx, req)
}

type adminGameController struct{}

// AdminGame 游戏管理控制器单例（后台，需管理员）
var AdminGame = adminGameController{}

// RoundOpen 开奖结算
func (c *adminGameController) RoundOpen(ctx context.Context, req *apiV1.GameRoundOpenReq) (*apiV1.GameRoundOpenRes, error) {
	return logicV1.Game().RoundOpen(ctx, req)
}
