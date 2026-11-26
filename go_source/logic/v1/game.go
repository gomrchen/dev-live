package v1

import (
	"context"
	"fmt"
	"time"

	commonV1 "go_source/api/common"
	apiV1 "go_source/api/v1"
	daoV1 "go_source/dao"
	"go_source/library/game"
	serviceV1 "go_source/service/v1"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

var gameSvc = &sGame{}

type sGame struct{}

// Game 返回游戏业务逻辑单例
func Game() *sGame { return gameSvc }

var _ serviceV1.IGame = (*sGame)(nil)

// Login 第三方游戏登录：换取令牌，建立账号映射
func (s *sGame) Login(ctx context.Context, req *apiV1.GameLoginReq) (res *apiV1.GameLoginRes, err error) {
	userID := ctxUserId(ctx)
	if userID == 0 {
		return nil, gerror.NewCode(commonV1.ErrUnauthorized, "未登录")
	}
	if !game.SupportedChannel(req.Channel) {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "不支持的渠道")
	}

	token, url, err := game.ProviderDefault().LoginToken(ctx, userID, req.Channel)
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrServerError, err, "获取游戏令牌失败")
	}

	record, err := daoV1.GameThirdAccount.FindByUserChannel(ctx, userID, req.Channel).One()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询游戏账号失败")
	}
	if record.IsEmpty() {
		_, err = daoV1.GameThirdAccount.Ctx(ctx).Data(map[string]interface{}{
			"user_id":    userID,
			"channel":    req.Channel,
			"third_uid":  token,
			"game_coin":  0,
			"status":     1,
			"created_at": gtime.Now(),
			"updated_at": gtime.Now(),
		}).Insert()
		if err != nil {
			return nil, gerror.WrapCode(commonV1.ErrDbError, err, "创建游戏账号失败")
		}
	} else {
		_, err = daoV1.GameThirdAccount.Ctx(ctx).
			Where("user_id", userID).Where("channel", req.Channel).
			Data(g.Map{"third_uid": token, "updated_at": gtime.Now()}).Update()
		if err != nil {
			return nil, gerror.WrapCode(commonV1.ErrDbError, err, "更新游戏账号失败")
		}
	}

	return &apiV1.GameLoginRes{GameToken: token, Url: url}, nil
}

// Transfer 游戏额度转换：与钱包余额在同一事务内完成
func (s *sGame) Transfer(ctx context.Context, req *apiV1.GameTransferReq) (res *apiV1.GameTransferRes, err error) {
	userID := ctxUserId(ctx)
	if userID == 0 {
		return nil, gerror.NewCode(commonV1.ErrUnauthorized, "未登录")
	}
	if !game.SupportedChannel(req.Channel) {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "不支持的渠道")
	}
	if req.Type != game.TransferIn && req.Type != game.TransferOut {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "转换类型不合法")
	}
	if req.Amount == 0 {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "转换金额必须大于0")
	}

	transferNo := fmt.Sprintf("G%d%d", time.Now().UnixNano(), userID)

	var gameCoin, balance uint64
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		account, err := tx.Model(daoV1.GameThirdAccount.Table()).
			Where("user_id", userID).Where("channel", req.Channel).One()
		if err != nil {
			return err
		}
		if account.IsEmpty() {
			if req.Type == game.TransferOut {
				return gerror.NewCode(commonV1.ErrInvalidParam, "游戏账户不存在或余额不足")
			}
			if _, err = tx.Model(daoV1.GameThirdAccount.Table()).Data(map[string]interface{}{
				"user_id":    userID,
				"channel":    req.Channel,
				"third_uid":  "",
				"game_coin":  0,
				"status":     1,
				"created_at": gtime.Now(),
				"updated_at": gtime.Now(),
			}).Insert(); err != nil {
				return err
			}
		}

		if req.Type == game.TransferIn {
			// 钱包 -> 游戏
			result, err := tx.Model(daoV1.User.Table()).Where("id", userID).
				Where("coin >= ?", req.Amount).Decrement("coin", req.Amount)
			if err != nil {
				return err
			}
			if affected, _ := result.RowsAffected(); affected == 0 {
				return gerror.NewCode(commonV1.ErrInvalidParam, "余额不足")
			}
			if _, err = tx.Model(daoV1.GameThirdAccount.Table()).
				Where("user_id", userID).Where("channel", req.Channel).
				Increment("game_coin", req.Amount); err != nil {
				return err
			}
		} else {
			// 游戏 -> 钱包
			result, err := tx.Model(daoV1.GameThirdAccount.Table()).
				Where("user_id", userID).Where("channel", req.Channel).
				Where("game_coin >= ?", req.Amount).Decrement("game_coin", req.Amount)
			if err != nil {
				return err
			}
			if affected, _ := result.RowsAffected(); affected == 0 {
				return gerror.NewCode(commonV1.ErrInvalidParam, "游戏余额不足")
			}
			if _, err = tx.Model(daoV1.User.Table()).Where("id", userID).
				Increment("coin", req.Amount); err != nil {
				return err
			}
		}

		// 记录余额与流水
		userRow, err := tx.Model(daoV1.User.Table()).Fields("coin").Where("id", userID).One()
		if err != nil {
			return err
		}
		if !userRow.IsEmpty() {
			balance = userRow["coin"].Uint64()
		}
		accRow, err := tx.Model(daoV1.GameThirdAccount.Table()).Fields("game_coin").
			Where("user_id", userID).Where("channel", req.Channel).One()
		if err != nil {
			return err
		}
		if !accRow.IsEmpty() {
			gameCoin = accRow["game_coin"].Uint64()
		}

		recordType := "game_transfer_in"
		signedAmount := -int64(req.Amount)
		remark := "游戏额度转入"
		if req.Type == game.TransferOut {
			recordType = "game_transfer_out"
			signedAmount = int64(req.Amount)
			remark = "游戏额度转出"
		}
		_, err = tx.Model(daoV1.WalletRecord.Table()).Data(map[string]interface{}{
			"user_id":    userID,
			"type":       recordType,
			"amount":     signedAmount,
			"balance":    balance,
			"reference":  transferNo,
			"remark":     remark,
			"created_at": gtime.Now(),
		}).Insert()
		return err
	})
	if err != nil {
		if gerr := gerror.Cause(err); gerr != nil {
			return nil, gerr
		}
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "额度转换失败")
	}

	// 事务提交后调用第三方划转（生产需对第三方失败做补偿/对账）
	if _, err := game.ProviderDefault().Transfer(ctx, userID, req.Channel, req.Type, req.Amount); err != nil {
		g.Log().Errorf(ctx, "[game] provider transfer failed user=%d channel=%s transferNo=%s: %v", userID, req.Channel, transferNo, err)
	}

	return &apiV1.GameTransferRes{TransferNo: transferNo, GameCoin: gameCoin, Balance: balance}, nil
}

// Bets 游戏投注记录
func (s *sGame) Bets(ctx context.Context, req *apiV1.GameBetListReq) (res *apiV1.GameBetListRes, err error) {
	userID := ctxUserId(ctx)
	page, size := normalizePage(req.Page, req.Size)

	model := daoV1.GameBet.Ctx(ctx).Where("user_id", userID)
	if req.Channel != "" {
		model = model.Where("channel", req.Channel)
	}
	if req.RoundNo != "" {
		model = model.Where("round_no", req.RoundNo)
	}
	total, err := model.Count()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询投注记录失败")
	}
	records, err := model.OrderDesc("id").Limit((page-1)*size, size).All()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询投注记录失败")
	}

	list := make([]apiV1.GameBetItem, 0, len(records))
	for _, rec := range records {
		list = append(list, apiV1.GameBetItem{
			OrderNo:   rec["bet_no"].String(),
			Channel:   rec["channel"].String(),
			RoundNo:   rec["round_no"].String(),
			BetType:   rec["bet_type"].String(),
			BetAmount: rec["bet_amount"].Uint64(),
			WinAmount: rec["win_amount"].Uint64(),
			Status:    rec["status"].Uint8(),
			CreatedAt: rec["created_at"].String(),
		})
	}
	return &apiV1.GameBetListRes{List: list, Total: total}, nil
}

// PlaceBet 下注：检查余额、锁定金额、写入待开奖订单
func (s *sGame) PlaceBet(ctx context.Context, req *apiV1.GamePlaceBetReq) (res *apiV1.GamePlaceBetRes, err error) {
	userID := ctxUserId(ctx)
	if userID == 0 {
		return nil, gerror.NewCode(commonV1.ErrUnauthorized, "未登录")
	}
	if !game.SupportedChannel(req.Channel) {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "不支持的渠道")
	}
	if req.Amount == 0 {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "投注金额必须大于0")
	}

	betNo := fmt.Sprintf("B%d%d", time.Now().UnixNano(), userID)
	var balance uint64
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Model(daoV1.User.Table()).Where("id", userID).
			Where("coin >= ?", req.Amount).Decrement("coin", req.Amount)
		if err != nil {
			return err
		}
		if affected, _ := result.RowsAffected(); affected == 0 {
			return gerror.NewCode(commonV1.ErrInvalidParam, "余额不足")
		}
		_, err = tx.Model(daoV1.GameBet.Table()).Data(map[string]interface{}{
			"bet_no":     betNo,
			"user_id":    userID,
			"channel":    req.Channel,
			"round_no":   req.RoundNo,
			"bet_type":   req.BetType,
			"bet_amount": req.Amount,
			"win_amount": 0,
			"status":     0,
			"created_at": gtime.Now(),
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
			"type":       "game_bet",
			"amount":     -int64(req.Amount),
			"balance":    balance,
			"reference":  betNo,
			"remark":     "游戏下注冻结",
			"created_at": gtime.Now(),
		}).Insert()
		return err
	})
	if err != nil {
		if gerr := gerror.Cause(err); gerr != nil {
			return nil, gerr
		}
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "下注失败")
	}
	return &apiV1.GamePlaceBetRes{BetNo: betNo, RoundNo: req.RoundNo, Amount: req.Amount, Balance: balance, Status: 0}, nil
}

// RoundOpen 开奖与结算：按期号与渠道，将匹配 bet_type==result 的订单按赔率赔付，
// 其余标记为未中奖，更新用户余额并写入结算流水
func (s *sGame) RoundOpen(ctx context.Context, req *apiV1.GameRoundOpenReq) (res *apiV1.GameRoundOpenRes, err error) {
	if !game.SupportedChannel(req.Channel) {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "不支持的渠道")
	}

	var settled int
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		round, err := tx.Model(daoV1.GameRound.Table()).Where("channel", req.Channel).Where("round_no", req.RoundNo).One()
		if err != nil {
			return err
		}
		if !round.IsEmpty() && round["status"].Uint8() == 1 {
			return gerror.NewCode(commonV1.ErrInvalidParam, "期号已开奖")
		}

		if round.IsEmpty() {
			_, err = tx.Model(daoV1.GameRound.Table()).Data(map[string]interface{}{
				"channel":    req.Channel,
				"round_no":   req.RoundNo,
				"result":     req.Result,
				"status":     1,
				"opened_at":  gtime.Now(),
				"created_at": gtime.Now(),
				"updated_at": gtime.Now(),
			}).Insert()
		} else {
			_, err = tx.Model(daoV1.GameRound.Table()).Where("channel", req.Channel).Where("round_no", req.RoundNo).
				Data(map[string]interface{}{
					"result":     req.Result,
					"status":     1,
					"opened_at":  gtime.Now(),
					"updated_at": gtime.Now(),
				}).Update()
		}
		if err != nil {
			return err
		}

		// 取出待开奖的投注
		bets, err := tx.Model(daoV1.GameBet.Table()).Where("channel", req.Channel).
			Where("round_no", req.RoundNo).Where("status", 0).All()
		if err != nil {
			return err
		}
		if len(bets) == 0 {
			settled = 0
			return nil
		}

		for _, bet := range bets {
			betAmount := bet["bet_amount"].Uint64()
			betType := bet["bet_type"].String()
			isWin := betType == req.Result
			status := uint8(1)
			var winAmount uint64
			if isWin {
				// 赔付：bet_amount * odds / 100，保留整数分
				winAmount = calcPayout(betAmount, req.Odds)
				if winAmount == 0 {
					winAmount = 1
				}
				status = 1
				_, err = tx.Model(daoV1.User.Table()).Where("id", bet["user_id"]).Increment("coin", winAmount)
				if err != nil {
					return err
				}
			} else {
				status = 2
			}
			_, err = tx.Model(daoV1.GameBet.Table()).Where("bet_no", bet["bet_no"]).
				Data(map[string]interface{}{
					"win_amount": winAmount,
					"status":     status,
				}).Update()
			if err != nil {
				return err
			}
			if isWin {
				row, err := tx.Model(daoV1.User.Table()).Fields("coin").Where("id", bet["user_id"]).One()
				if err != nil {
					return err
				}
				var bal uint64
				if !row.IsEmpty() {
					bal = row["coin"].Uint64()
				}
				_, err = tx.Model(daoV1.WalletRecord.Table()).Data(map[string]interface{}{
					"user_id":    bet["user_id"],
					"type":       "game_win",
					"amount":     int64(winAmount),
					"balance":    bal,
					"reference":  bet["bet_no"],
					"remark":     "游戏中奖赔付",
					"created_at": gtime.Now(),
				}).Insert()
				if err != nil {
					return err
				}
			}
			settled++
		}
		return nil
	})
	if err != nil {
		if gerr := gerror.Cause(err); gerr != nil {
			return nil, gerr
		}
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "开奖结算失败")
	}
	return &apiV1.GameRoundOpenRes{RoundNo: req.RoundNo, Channel: req.Channel, Result: req.Result, Settled: settled}, nil
}

// calcPayout 按赔率计算赔付金额，保留整数分，保证最低赔付 1 分
func calcPayout(amount uint64, odds uint64) uint64 {
	if odds == 0 {
		return 0
	}
	p := amount * odds / 100
	if p == 0 {
		return 1
	}
	return p
}
