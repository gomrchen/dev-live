package v1

import (
	"context"

	apiV1 "go_source/api/v1"
	logicV1 "go_source/logic/v1"
)

type walletController struct{}

// Wallet 钱包控制器单例
var Wallet = walletController{}

// Info 查询余额
func (c *walletController) Info(ctx context.Context, req *apiV1.WalletInfoReq) (*apiV1.WalletInfoRes, error) {
	return logicV1.Wallet().Info(ctx, req)
}

// Records 查询收支明细
func (c *walletController) Records(ctx context.Context, req *apiV1.WalletRecordsReq) (*apiV1.WalletRecordsRes, error) {
	return logicV1.Wallet().Records(ctx, req)
}

// Withdraw 申请提现
func (c *walletController) Withdraw(ctx context.Context, req *apiV1.WithdrawApplyReq) (*apiV1.WithdrawApplyRes, error) {
	return logicV1.Wallet().Withdraw(ctx, req)
}
