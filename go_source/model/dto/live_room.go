package dto

// LiveRoomDTO live_room 数据传输对象，层间传输使用
type LiveRoomDTO struct {
	RoomID    uint64 `json:"room_id"`
	Title     string `json:"title"`
	AnchorID  uint64 `json:"anchor_id"`
	Status    uint8  `json:"status"`
	LiveType  uint8  `json:"live_type"`
	ViewerCnt uint64 `json:"viewer_cnt"`
}
