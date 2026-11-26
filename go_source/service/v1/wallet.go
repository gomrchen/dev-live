package v1

import (
	"context"

	apiV1 "go_source/api/v1"
)

// IWallet 钱包业务接口
type IWallet interface {
	Info(ctx context.Context, req *apiV1.WalletInfoReq) (*apiV1.WalletInfoRes, error)
	Records(ctx context.Context, req *apiV1.WalletRecordsReq) (*apiV1.WalletRecordsRes, error)
	Withdraw(ctx context.Context, req *apiV1.WithdrawApplyReq) (*apiV1.WithdrawApplyRes, error)
}
