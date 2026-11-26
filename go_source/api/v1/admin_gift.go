package v1

import "github.com/gogf/gf/v2/frame/g"

// AdminGiftListReq 后台礼物列表
type AdminGiftListReq struct {
	g.Meta `path:"/gifts" method:"get" tags:"管理"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"50"`
	Status int `json:"status"`
}

// AdminGiftItem 后台礼物项
type AdminGiftItem struct {
	ID     uint64 `json:"id"`
	GiftID uint64 `json:"gift_id" v:"required#礼物业务ID不能为空"`
	Name   string `json:"name"    v:"required#礼物名称不能为空"`
	Icon   string `json:"icon"`
	Price  uint64 `json:"price"   v:"required#价格不能为空"`
	Type   uint8  `json:"type"`
	Status uint8  `json:"status"`
}

// AdminGiftListRes 后台礼物列表响应
type AdminGiftListRes struct {
	List  []AdminGiftItem `json:"list"`
	Total int             `json:"total"`
}

// AdminGiftCreateReq 新增礼物
type AdminGiftCreateReq struct {
	g.Meta `path:"/gifts" method:"post" tags:"管理"`
	GiftID uint64 `json:"gift_id"`
	Name   string `json:"name"`
	Icon   string `json:"icon"`
	Price  uint64 `json:"price"`
	Type   uint8  `json:"type"    v:"required|in:1,2#类型不能为空|类型不合法"`
	Status uint8  `json:"status"`
}

// AdminGiftCreateRes 新增礼物响应
type AdminGiftCreateRes struct {
	GiftID uint64 `json:"gift_id"`
}

// AdminGiftStatusReq 修改礼物状态
type AdminGiftStatusReq struct {
	g.Meta `path:"/gifts/{gift_id}/status" method:"put" tags:"管理"`
	GiftID uint64 `json:"gift_id" in:"path" v:"required#礼物业务ID不能为空"`
	Status uint8  `json:"status"  v:"required|in:1,2#状态不能为空|状态不合法"`
}
