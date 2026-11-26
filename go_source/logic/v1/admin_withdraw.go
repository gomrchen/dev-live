package v1

import (
	"context"

	commonV1 "go_source/api/common"
	apiV1 "go_source/api/v1"
	daoV1 "go_source/dao"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// WithdrawList 查询提现申请
func (s *sAdmin) WithdrawList(ctx context.Context, req *apiV1.AdminWithdrawListReq) (*apiV1.AdminWithdrawListRes, error) {
	page, size := normalizePage(req.Page, req.Size)
	model := daoV1.Withdraw.Ctx(ctx)
	if req.Status > 0 {
		model = model.Where("status", req.Status)
	}
	total, err := model.Count()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询提现总数失败")
	}
	records, err := model.OrderDesc("id").Limit((page-1)*size, size).All()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询提现列表失败")
	}
	list := make([]apiV1.AdminWithdrawItem, 0, len(records))
	for _, record := range records {
		list = append(list, apiV1.AdminWithdrawItem{
			WithdrawNo: record["withdraw_no"].String(),
			UserID:     record["user_id"].Uint64(),
			Amount:     record["amount"].Uint64(),
			Channel:    record["channel"].String(),
			Status:     record["status"].Uint8(),
			CreatedAt:  record["created_at"].String(),
		})
	}
	return &apiV1.AdminWithdrawListRes{List: list, Total: total}, nil
}

// WithdrawReview 审核提现。拒绝时将冻结金额退回用户余额。
func (s *sAdmin) WithdrawReview(ctx context.Context, req *apiV1.AdminWithdrawReviewReq) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		record, err := tx.Model(daoV1.Withdraw.Table()).Where("withdraw_no", req.WithdrawNo).Where("status", 0).One()
		if err != nil {
			return err
		}
		if record.IsEmpty() {
			return gerror.NewCode(commonV1.ErrNotFound, "提现申请不存在或已审核")
		}

		status := uint8(2)
		if req.Approved {
			status = 1
		}
		result, err := tx.Model(daoV1.Withdraw.Table()).Where("withdraw_no", req.WithdrawNo).Where("status", 0).
			Data(g.Map{"status": status, "remark": req.Remark, "updated_at": gtime.Now()}).Update()
		if err != nil {
			return err
		}
		affected, _ := result.RowsAffected()
		if affected != 1 {
			return gerror.NewCode(commonV1.ErrInvalidParam, "提现状态已被其他操作修改")
		}
		if req.Approved {
			return nil
		}

		userID := record["user_id"].Uint64()
		amount := record["amount"].Uint64()
		if _, err = tx.Model(daoV1.User.Table()).Where("id", userID).Increment("coin", amount); err != nil {
			return err
		}
		_, err = tx.Model(daoV1.WalletRecord.Table()).Data(g.Map{
			"user_id":    userID,
			"type":       "withdraw_refund",
			"amount":     int64(amount),
			"reference":  req.WithdrawNo,
			"remark":     "提现拒绝退回",
			"created_at": gtime.Now(),
		}).Insert()
		return err
	})
}
