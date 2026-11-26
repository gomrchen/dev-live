package entity

// GiftEntity gift 表实体结构
type GiftEntity struct {
	ID     uint64 `json:"id"      dc:"自增ID"`
	GiftID uint64 `json:"gift_id" dc:"礼物业务ID"`
	Name   string `json:"name"    dc:"礼物名称"`
	Icon   string `json:"icon"    dc:"礼物图标"`
	Price  uint64 `json:"price"   dc:"价格（分）"`
	Type   uint8  `json:"type"    dc:"类型 1:普通 2:高级"`
	Status uint8  `json:"status"  dc:"状态 1:上架 2:下架"`
}
