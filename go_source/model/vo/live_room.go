package vo

// LiveRoomVO 直播间返回视图对象
type LiveRoomVO struct {
	ID        uint64 `json:"id"`
	RoomID    uint64 `json:"room_id"`
	Title     string `json:"title"`
	Cover     string `json:"cover"`
	AnchorID  uint64 `json:"anchor_id"`
	Status    uint8  `json:"status"`
	LiveType  uint8  `json:"live_type"`
	ViewerCnt uint64 `json:"viewer_cnt"`
}
