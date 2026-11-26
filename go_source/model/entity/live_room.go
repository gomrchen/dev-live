package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// LiveRoomEntity live_room 表实体结构
type LiveRoomEntity struct {
	ID        uint64      `json:"id"         dc:"自增ID"`
	RoomID    uint64      `json:"room_id"    dc:"房间ID"`
	Title     string      `json:"title"      dc:"直播间标题"`
	Cover     string      `json:"cover"      dc:"直播封面"`
	AnchorID  uint64      `json:"anchor_id"  dc:"主播ID"`
	Status    uint8       `json:"status"     dc:"状态 1:直播中 2:已结束"`
	LiveType  uint8       `json:"live_type"  dc:"直播类型 1:普通 2:付费"`
	ViewerCnt uint64      `json:"viewer_cnt" dc:"观看人数"`
	CreatedAt *gtime.Time `json:"created_at" dc:"创建时间"`
	UpdatedAt *gtime.Time `json:"updated_at" dc:"更新时间"`
}
