package vo

// UserVO 用户视图对象
type UserVO struct {
	UserId   uint64 `json:"user_id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Coin     uint64 `json:"coin"`
}
