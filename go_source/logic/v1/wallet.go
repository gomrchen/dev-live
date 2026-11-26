package v1

import (
	"context"
	"fmt"
	"math"
	"time"

	commonV1 "go_source/api/common"
	apiV1 "go_source/api/v1"
	daoV1 "go_source/dao"
	serviceV1 "go_source/service/v1"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

var wallet = &sWallet{}

type sWallet struct{}

// Wallet 返回钱包逻辑单例
func Wallet() *sWallet { return wallet }

var _ serviceV1.IWallet = (*sWallet)(nil)

func (s *sWallet) Info(ctx context.Context, req *apiV1.WalletInfoReq) (*apiV1.WalletInfoRes, error) {
	userID := ctxUserId(ctx)
	record, err := daoV1.User.Ctx(ctx).Fields("coin").Where("id", userID).One()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "读取余额失败")
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(commonV1.ErrUserNotExist, "用户不存在")
	}
	return &apiV1.WalletInfoRes{Coin: record["coin"].Uint64()}, nil
}

func (s *sWallet) Records(ctx context.Context, req *apiV1.WalletRecordsReq) (*apiV1.WalletRecordsRes, error) {
	userID := ctxUserId(ctx)
	page, size := normalizePage(req.Page, req.Size)
	model := daoV1.WalletRecord.Ctx(ctx).Where("user_id", userID)
	total, err := model.Count()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询收支记录失败")
	}
	records, err := model.OrderDesc("id").Limit((page-1)*size, size).All()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询收支记录失败")
	}
	list := make([]apiV1.WalletRecordItem, 0, len(records))
	for _, record := range records {
		list = append(list, apiV1.WalletRecordItem{
			ID:        record["id"].Uint64(),
			Type:      record["type"].String(),
			Amount:    record["amount"].Int64(),
			Balance:   record["balance"].Uint64(),
			Reference: record["reference"].String(),
			Remark:    record["remark"].String(),
			CreatedAt: record["created_at"].String(),
		})
	}
	return &apiV1.WalletRecordsRes{List: list, Total: total}, nil
}

func (s *sWallet) Withdraw(ctx context.Context, req *apiV1.WithdrawApplyReq) (*apiV1.WithdrawApplyRes, error) {
	userID := ctxUserId(ctx)
	if userID == 0 {
		return nil, gerror.NewCode(commonV1.ErrUnauthorized, "未登录")
	}
	if req.Amount == 0 || req.Amount > math.MaxInt64 {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "提现金额不合法")
	}
	withdrawNo := fmt.Sprintf("W%d%d", time.Now().UnixNano(), userID)
	var balance uint64
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Model(daoV1.User.Table()).Where("id", userID).
			Where("coin >= ?", req.Amount).Decrement("coin", req.Amount)
		if err != nil {
			return err
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			return gerror.NewCode(commonV1.ErrInvalidParam, "余额不足")
		}
		_, err = tx.Model(daoV1.Withdraw.Table()).Data(map[string]interface{}{
			"withdraw_no":  withdrawNo,
			"user_id":      userID,
			"amount":       req.Amount,
			"channel":      req.Channel,
			"account":      req.Account,
			"account_name": req.AccountName,
			"status":       0,
			"created_at":   gtime.Now(),
			"updated_at":   gtime.Now(),
		}).Insert()
		if err != nil {
			return err
		}
		row, err := tx.Model(daoV1.User.Table()).Fields("coin").Where("id", userID).One()
		if err != nil {
			return err
		}
		if row.IsEmpty() {
			return gerror.NewCode(commonV1.ErrUserNotExist, "用户不存在")
		}
		balance = row["coin"].Uint64()
		_, err = tx.Model(daoV1.WalletRecord.Table()).Data(map[string]interface{}{
			"user_id":    userID,
			"type":       "withdraw_freeze",
			"amount":     -int64(req.Amount),
			"balance":    balance,
			"reference":  withdrawNo,
			"remark":     "提现申请冻结",
			"created_at": gtime.Now(),
		}).Insert()
		return err
	})
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "提现申请失败")
	}
	return &apiV1.WithdrawApplyRes{WithdrawNo: withdrawNo, Status: 0}, nil
}
