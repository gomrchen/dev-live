package v1

import "github.com/gogf/gf/v2/frame/g"

// GameLoginReq 第三方游戏登录请求
type GameLoginReq struct {
	g.Meta  `path:"/game/login" method:"post" tags:"游戏"`
	Channel string `json:"channel"  v:"required|in:ag,sa,og,pt#渠道不能为空|渠道不合法"`
	Token   string `json:"token"    v:"required#第三方令牌不能为空"`
}

// GameLoginRes 第三方游戏登录响应
type GameLoginRes struct {
	GameToken string `json:"game_token"`
	Url       string `json:"url"`
}

// GameTransferReq 游戏额度转换请求（转入/转出）
type GameTransferReq struct {
	g.Meta  `path:"/game/transfer" method:"post" tags:"游戏"`
	Channel string `json:"channel"  v:"required|in:ag,sa,og,pt#渠道不能为空|渠道不合法"`
	Type    uint8  `json:"type"     v:"required|in:1,2#类型不能为空|类型不合法"` // 1:转入 2:转出
	Amount  uint64 `json:"amount"   v:"required#金额不能为空|金额必须大于0"`
}

// GameTransferRes 游戏额度转换响应
type GameTransferRes struct {
	TransferNo string `json:"transfer_no"`
	GameCoin   uint64 `json:"game_coin"`
	Balance    uint64 `json:"balance"`
}

// GameBetListReq 游戏投注记录列表请求
type GameBetListReq struct {
	g.Meta  `path:"/game/bets" method:"get" tags:"游戏"`
	Channel string `json:"channel"`
	RoundNo string `json:"round_no"`
	Page    int    `json:"page" d:"1"`
	Size    int    `json:"size" d:"20"`
}

// GameBetItem 游戏投注记录项
type GameBetItem struct {
	OrderNo   string `json:"order_no"`
	Channel   string `json:"channel"`
	RoundNo   string `json:"round_no"`
	BetType   string `json:"bet_type"`
	BetAmount uint64 `json:"bet_amount"`
	WinAmount uint64 `json:"win_amount"`
	Status    uint8  `json:"status"`
	CreatedAt string `json:"created_at"`
}

// GameBetListRes 游戏投注记录列表响应
type GameBetListRes struct {
	List  []GameBetItem `json:"list"`
	Total int           `json:"total"`
}
