package v1

import "github.com/gogf/gf/v2/frame/g"

// RankReq 直播间榜单请求
type RankReq struct {
	g.Meta `path:"/live/rank" method:"get" tags:"直播"`
	RoomID uint64 `json:"room_id" v:"required#房间ID不能为空"`
	Limit  int    `json:"limit" d:"20"`
}

// RankItem 榜单项
type RankItem struct {
	UserID uint64 `json:"user_id"`
	Total  uint64 `json:"total"`
}

// RankRes 榜单响应
type RankRes struct {
	List []RankItem `json:"list"`
}
