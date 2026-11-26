package v1

import "github.com/gogf/gf/v2/frame/g"

// LiveEnterReq 进入直播间请求
type LiveEnterReq struct {
	g.Meta `path:"/live/enter" method:"get" tags:"直播"`
	RoomID uint64 `json:"room_id" v:"required#房间ID不能为空"`
}

// LiveEnterRes 进入直播间响应
type LiveEnterRes struct {
	RoomID   uint64 `json:"room_id"`
	UserID   uint64 `json:"user_id"`
	WsURL    string `json:"ws_url"`
	ClientID string `json:"client_id"`
}

// LiveInfoReq 直播间详情请求
type LiveInfoReq struct {
	g.Meta `path:"/live/info" method:"get" tags:"直播"`
	RoomID uint64 `json:"room_id" v:"required#房间ID不能为空"`
}

// LiveInfoRes 直播间详情响应
type LiveInfoRes struct {
	ID        uint64 `json:"id"`
	RoomID    uint64 `json:"room_id"`
	Title     string `json:"title"`
	Cover     string `json:"cover"`
	AnchorID  uint64 `json:"anchor_id"`
	Status    uint8  `json:"status"`
	LiveType  uint8  `json:"live_type"`
	ViewerCnt uint64 `json:"viewer_cnt"`
}

// LiveListReq 直播间列表请求
type LiveListReq struct {
	g.Meta `path:"/live/list" method:"get" tags:"直播"`
	Status int `json:"status" d:"1"`
	Page   int `json:"page"   d:"1"`
	Size   int `json:"size"   d:"20"`
}

// LiveListRes 直播间列表响应
type LiveListRes struct {
	List  []LiveItem `json:"list"`
	Total int        `json:"total"`
}

// LiveItem 直播间列表项
type LiveItem struct {
	RoomID    uint64 `json:"room_id"`
	Title     string `json:"title"`
	Cover     string `json:"cover"`
	AnchorID  uint64 `json:"anchor_id"`
	Status    uint8  `json:"status"`
	ViewerCnt uint64 `json:"viewer_cnt"`
}

// LiveOpenReq 开播请求
type LiveOpenReq struct {
	g.Meta   `path:"/live/open" method:"post" tags:"直播"`
	Title    string `json:"title"    v:"required#标题不能为空"`
	Cover    string `json:"cover"`
	LiveType uint8  `json:"live_type" d:"1"`
}

// LiveOpenRes 开播响应（返回推/拉流地址）
type LiveOpenRes struct {
	RoomID  uint64 `json:"room_id"`
	PushURL string `json:"push_url"`
	PlayURL string `json:"play_url"`
}

// LiveCloseReq 关播请求
type LiveCloseReq struct {
	g.Meta `path:"/live/close" method:"post" tags:"直播"`
	RoomID uint64 `json:"room_id" v:"required#房间ID不能为空"`
}

// LiveCloseRes 关播响应
type LiveCloseRes struct {
	RoomID uint64 `json:"room_id"`
	Status uint8  `json:"status"`
}

// GiftListReq 礼物列表请求
type GiftListReq struct {
	g.Meta `path:"/live/gift-list" method:"get" tags:"直播"`
}

// GiftListRes 礼物列表响应
type GiftListRes struct {
	List []GiftItem `json:"list"`
}

// GiftItem 礼物项
type GiftItem struct {
	GiftID uint64 `json:"gift_id"`
	Name   string `json:"name"`
	Icon   string `json:"icon"`
	Price  uint64 `json:"price"`
	Type   uint8  `json:"type"`
}

// LiveSendGiftReq 送礼请求
type LiveSendGiftReq struct {
	g.Meta `path:"/live/send-gift" method:"post" tags:"直播"`
	RoomID uint64 `json:"room_id" v:"required#房间ID不能为空"`
	GiftID uint64 `json:"gift_id" v:"required#礼物ID不能为空"`
	Num    uint64 `json:"num"     v:"required#数量不能为空|数量至少为1"`
}

// LiveSendGiftRes 送礼响应
type LiveSendGiftRes struct {
	CoinBalance uint64 `json:"coin_balance"`
}

// LiveDanmuReq 弹幕请求
type LiveDanmuReq struct {
	g.Meta  `path:"/live/danmu" method:"post" tags:"直播"`
	RoomID  uint64 `json:"room_id" v:"required#房间ID不能为空"`
	Content string `json:"content" v:"required#弹幕内容不能为空"`
}

// LiveDanmuRes 弹幕响应
type LiveDanmuRes struct{}
