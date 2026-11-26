package v1

import "github.com/gogf/gf/v2/frame/g"

// GamePlaceBetReq 下注请求
type GamePlaceBetReq struct {
	g.Meta  `path:"/game/bet" method:"post" tags:"游戏"`
	Channel string `json:"channel"  v:"required|in:ag,sa,og,pt#渠道不能为空|渠道不合法"`
	RoundNo string `json:"round_no" v:"required#期号不能为空"`
	BetType string `json:"bet_type" v:"required#投注类型不能为空"`
	Amount  uint64 `json:"amount"   v:"required#投注金额不能为空|投注金额必须大于0"`
}

// GamePlaceBetRes 下注响应
type GamePlaceBetRes struct {
	BetNo   string `json:"bet_no"`
	RoundNo string `json:"round_no"`
	Amount  uint64 `json:"amount"`
	Balance uint64 `json:"balance"`
	Status  uint8  `json:"status"`
}

// GameRoundOpenReq 开奖请求（后台）
type GameRoundOpenReq struct {
	g.Meta  `path:"/game/round/open" method:"post" tags:"管理"`
	Channel string `json:"channel"  v:"required|in:ag,sa,og,pt#渠道不能为空|渠道不合法"`
	RoundNo string `json:"round_no" v:"required#期号不能为空"`
	Result  string `json:"result"   v:"required#开奖结果不能为空"`
	// Odds 按投注类型映射赔率：result==bet_type 视为中奖，赔付 = bet_amount*Odds/100
	Odds uint64 `json:"odds" d:"200"`
}

// GameRoundOpenRes 开奖响应
type GameRoundOpenRes struct {
	RoundNo string `json:"round_no"`
	Channel string `json:"channel"`
	Result  string `json:"result"`
	Settled int    `json:"settled"`
}
