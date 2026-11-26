package v1

import "github.com/gogf/gf/v2/frame/g"

// RoomListReq 后台直播间列表
type RoomListReq struct {
	g.Meta `path:"/rooms" method:"get" tags:"管理"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"50"`
	Status int `json:"status"`
}

// RoomItem 后台直播间项
type RoomItem struct {
	RoomID    uint64 `json:"room_id"`
	Title     string `json:"title"`
	Cover     string `json:"cover"`
	AnchorID  uint64 `json:"anchor_id"`
	Status    uint8  `json:"status"`
	ViewerCnt uint64 `json:"viewer_cnt"`
}

// RoomListRes 后台直播间列表响应
type RoomListRes struct {
	List  []RoomItem `json:"list"`
	Total int        `json:"total"`
}

// RoomCloseReq 强制关播
type RoomCloseReq struct {
	g.Meta `path:"/rooms/{room_id}/close" method:"put" tags:"管理"`
	RoomID uint64 `json:"room_id" in:"path" v:"required#房间ID不能为空|房间ID必须大于0"`
}

// RoomCloseRes 强制关播响应
type RoomCloseRes struct {
	RoomID uint64 `json:"room_id"`
	Status uint8  `json:"status"`
}
