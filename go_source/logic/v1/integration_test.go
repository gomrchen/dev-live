package v1_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	apiV1 "go_source/api/v1"
	logicV1 "go_source/logic/v1"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

var (
	testCtx     = context.Background()
	tablesOrder = []string{"audit_log", "sys_config", "gift", "game_bet", "game_round", "game_third_account", "wallet_record", "withdraw", "user"}
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gftest")
	if err != nil {
		panic(err)
	}
	link := "sqlite::@file(" + filepath.Join(dir, "t.db") + ")"
	if err := gdb.SetConfig(gdb.Config{
		"default": gdb.ConfigGroup{
			gdb.ConfigNode{Type: "sqlite", Link: link},
		},
	}); err != nil {
		panic(err)
	}
	if err := createSchema(); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func createSchema() error {
	ddls := []string{
		`CREATE TABLE IF NOT EXISTS user (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT, mobile TEXT, password TEXT, coin INTEGER DEFAULT 0, status INTEGER DEFAULT 1, created_at DATETIME, updated_at DATETIME)`,
		`CREATE TABLE IF NOT EXISTS withdraw (id INTEGER PRIMARY KEY AUTOINCREMENT, withdraw_no TEXT, user_id INTEGER, amount INTEGER, channel TEXT, account TEXT, account_name TEXT, status INTEGER DEFAULT 0, remark TEXT, created_at DATETIME, updated_at DATETIME)`,
		`CREATE TABLE IF NOT EXISTS wallet_record (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER, type TEXT, amount INTEGER, balance INTEGER, reference TEXT, remark TEXT, created_at DATETIME)`,
		`CREATE TABLE IF NOT EXISTS gift (id INTEGER PRIMARY KEY AUTOINCREMENT, gift_id INTEGER, name TEXT, icon TEXT, price INTEGER, type INTEGER, status INTEGER)`,
		`CREATE TABLE IF NOT EXISTS game_third_account (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER, channel TEXT, third_uid TEXT, game_coin INTEGER DEFAULT 0, status INTEGER DEFAULT 1, created_at DATETIME, updated_at DATETIME)`,
		`CREATE TABLE IF NOT EXISTS game_bet (id INTEGER PRIMARY KEY AUTOINCREMENT, bet_no TEXT, user_id INTEGER, channel TEXT, round_no TEXT, bet_type TEXT, bet_amount INTEGER, win_amount INTEGER, status INTEGER DEFAULT 0, created_at DATETIME)`,
		`CREATE TABLE IF NOT EXISTS game_round (id INTEGER PRIMARY KEY AUTOINCREMENT, channel TEXT, round_no TEXT, result TEXT, status INTEGER DEFAULT 0, opened_at DATETIME, created_at DATETIME, updated_at DATETIME)`,
		`CREATE TABLE IF NOT EXISTS sys_config (id INTEGER PRIMARY KEY AUTOINCREMENT, config_key TEXT, config_value TEXT, remark TEXT, created_at DATETIME, updated_at DATETIME)`,
		`CREATE TABLE IF NOT EXISTS audit_log (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT, role TEXT, ip TEXT, method TEXT, path TEXT, status_code INTEGER, created_at DATETIME)`,
	}
	for _, ddl := range ddls {
		if _, err := g.DB().Exec(testCtx, ddl); err != nil {
			return err
		}
	}
	return nil
}

func resetDB() {
	for _, t := range tablesOrder {
		_, _ = g.DB().Exec(testCtx, "DELETE FROM "+t)
	}
}

func seedUser(id uint64, coin uint64) {
	if _, err := g.Model("user").Ctx(testCtx).Data(g.Map{
		"id": id, "username": "u" + itoa(id), "mobile": "m" + itoa(id), "password": "x", "coin": coin, "status": 1,
	}).Insert(); err != nil {
		panic(err)
	}
}

func itoa(v uint64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}

func userCoin(t *testing.T, id uint64) uint64 {
	t.Helper()
	row, err := g.Model("user").Ctx(testCtx).Fields("coin").Where("id", id).One()
	if err != nil || row.IsEmpty() {
		t.Fatalf("read user %d: %v", id, err)
	}
	return row["coin"].Uint64()
}

func ctxWithUser(id uint64) context.Context {
	return context.WithValue(testCtx, "user_id", id)
}

func TestIntegrationGiftCRUD(t *testing.T) {
	resetDB()
	ctx := testCtx
	if _, err := logicV1.Admin().GiftCreate(ctx, &apiV1.AdminGiftCreateReq{GiftID: 1, Name: "火箭", Price: 100, Type: 2}); err != nil {
		t.Fatalf("create gift: %v", err)
	}
	list, err := logicV1.Admin().GiftList(ctx, &apiV1.AdminGiftListReq{Page: 1, Size: 10})
	if err != nil || list.Total != 1 {
		t.Fatalf("list gift total=%d err=%v", list.Total, err)
	}
	if _, err := logicV1.Admin().GiftCreate(ctx, &apiV1.AdminGiftCreateReq{GiftID: 1, Name: "重复", Price: 1, Type: 1}); err == nil {
		t.Fatal("duplicate gift_id should fail")
	}
	if err := logicV1.Admin().GiftStatus(ctx, &apiV1.AdminGiftStatusReq{GiftID: 1, Status: 2}); err != nil {
		t.Fatalf("set status: %v", err)
	}
	row, _ := g.Model("gift").Ctx(ctx).Where("gift_id", 1).One()
	if row["status"].Uint8() != 2 {
		t.Fatalf("gift status not updated: %v", row["status"])
	}
}

func TestIntegrationConfigUpsert(t *testing.T) {
	resetDB()
	ctx := testCtx
	if _, err := logicV1.Admin().ConfigSet(ctx, &apiV1.SysConfigSetReq{ConfigKey: "k", ConfigValue: "v1"}); err != nil {
		t.Fatalf("config set: %v", err)
	}
	if _, err := logicV1.Admin().ConfigSet(ctx, &apiV1.SysConfigSetReq{ConfigKey: "k", ConfigValue: "v2"}); err != nil {
		t.Fatalf("config set update: %v", err)
	}
	list, err := logicV1.Admin().ConfigList(ctx, &apiV1.SysConfigListReq{Page: 1, Size: 10})
	if err != nil || list.Total != 1 {
		t.Fatalf("config list total=%d err=%v", list.Total, err)
	}
	if list.List[0].ConfigValue != "v2" {
		t.Fatalf("config value not updated: %s", list.List[0].ConfigValue)
	}
}

func TestIntegrationGameSettlement(t *testing.T) {
	resetDB()
	seedUser(1, 1000)
	ctx := ctxWithUser(1)

	if r, err := logicV1.Game().PlaceBet(ctx, &apiV1.GamePlaceBetReq{Channel: "ag", RoundNo: "R1", BetType: "big", Amount: 100}); err != nil || r.Balance != 900 {
		t.Fatalf("place bet win: balance=%v err=%v", r, err)
	}
	if r, err := logicV1.Game().PlaceBet(ctx, &apiV1.GamePlaceBetReq{Channel: "ag", RoundNo: "R1", BetType: "small", Amount: 50}); err != nil || r.Balance != 850 {
		t.Fatalf("place bet lose: balance=%v err=%v", r, err)
	}
	open, err := logicV1.Game().RoundOpen(ctx, &apiV1.GameRoundOpenReq{Channel: "ag", RoundNo: "R1", Result: "big", Odds: 200})
	if err != nil || open.Settled != 2 {
		t.Fatalf("round open settled=%d err=%v", open.Settled, err)
	}
	if got := userCoin(t, 1); got != 1050 {
		t.Fatalf("user coin after settlement want 1050 got %d", got)
	}
	win, _ := g.Model("game_bet").Ctx(ctx).Where("bet_type", "big").One()
	if win["status"].Uint8() != 1 || win["win_amount"].Uint64() != 200 {
		t.Fatalf("winning bet wrong: status=%v win=%v", win["status"], win["win_amount"])
	}
	lose, _ := g.Model("game_bet").Ctx(ctx).Where("bet_type", "small").One()
	if lose["status"].Uint8() != 2 || lose["win_amount"].Uint64() != 0 {
		t.Fatalf("losing bet wrong: status=%v win=%v", lose["status"], lose["win_amount"])
	}
	// 重复开奖应被拒绝
	if _, err := logicV1.Game().RoundOpen(ctx, &apiV1.GameRoundOpenReq{Channel: "ag", RoundNo: "R1", Result: "big", Odds: 200}); err == nil {
		t.Fatal("duplicate round open should fail")
	}
}

func TestIntegrationWithdrawRefund(t *testing.T) {
	resetDB()
	seedUser(2, 500)
	ctx := ctxWithUser(2)

	res, err := logicV1.Wallet().Withdraw(ctx, &apiV1.WithdrawApplyReq{Amount: 200, Channel: "bank", Account: "a", AccountName: "b"})
	if err != nil {
		t.Fatalf("withdraw apply: %v", err)
	}
	if got := userCoin(t, 2); got != 300 {
		t.Fatalf("coin after apply want 300 got %d", got)
	}
	if err := logicV1.Admin().WithdrawReview(ctx, &apiV1.AdminWithdrawReviewReq{WithdrawNo: res.WithdrawNo, Approved: false}); err != nil {
		t.Fatalf("review reject: %v", err)
	}
	if got := userCoin(t, 2); got != 500 {
		t.Fatalf("coin after refund want 500 got %d", got)
	}
	w, _ := g.Model("withdraw").Ctx(ctx).Where("withdraw_no", res.WithdrawNo).One()
	if w["status"].Uint8() != 2 {
		t.Fatalf("withdraw status want 2 got %v", w["status"])
	}
}

func TestIntegrationAuditList(t *testing.T) {
	resetDB()
	ctx := testCtx
	if _, err := g.Model("audit_log").Ctx(ctx).Data(g.Map{
		"username": "admin", "role": "admin", "ip": "1.2.3.4", "method": "POST", "path": "/api/v1/admin/gifts", "status_code": 0,
	}).Insert(); err != nil {
		t.Fatalf("seed audit: %v", err)
	}
	list, err := logicV1.Admin().AuditList(ctx, &apiV1.AdminAuditListReq{Page: 1, Size: 10})
	if err != nil || list.Total != 1 {
		t.Fatalf("audit list total=%d err=%v", list.Total, err)
	}
	if list.List[0].Method != "POST" {
		t.Fatalf("audit method wrong: %s", list.List[0].Method)
	}
}

func TestIntegrationAmountValidations(t *testing.T) {
	resetDB()
	ctx := ctxWithUser(9)

	if _, err := logicV1.Game().PlaceBet(ctx, &apiV1.GamePlaceBetReq{Channel: "ag", RoundNo: "x", BetType: "big", Amount: 0}); err == nil {
		t.Fatal("place bet amount=0 should be rejected")
	}
	if _, err := logicV1.Game().Transfer(ctx, &apiV1.GameTransferReq{Channel: "ag", Type: 1, Amount: 0}); err == nil {
		t.Fatal("transfer amount=0 should be rejected")
	}
	if _, err := logicV1.Wallet().Withdraw(ctx, &apiV1.WithdrawApplyReq{Amount: 0, Channel: "bank", Account: "a", AccountName: "b"}); err == nil {
		t.Fatal("withdraw amount=0 should be rejected")
	}
	if _, err := logicV1.Live().SendGift(ctx, &apiV1.LiveSendGiftReq{GiftID: 1, RoomID: 1, Num: 0}); err == nil {
		t.Fatal("send gift num=0 should be rejected")
	}
}
