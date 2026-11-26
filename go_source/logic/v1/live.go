package v1

import (
	"context"

	commonV1 "go_source/api/common"
	apiV1 "go_source/api/v1"
	daoV1 "go_source/dao"
	txLib "go_source/library/tx"
	wsLib "go_source/library/ws"
	giftV1 "go_source/model/entity"
	serviceV1 "go_source/service/v1"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

var live = &sLive{}

// sLive 直播业务逻辑实现
type sLive struct{}

// Live 返回直播业务逻辑单例
func Live() *sLive {
	return live
}

var _ serviceV1.ILive = (*sLive)(nil)

// Enter 进入直播间
func (s *sLive) Enter(ctx context.Context, req *apiV1.LiveEnterReq) (res *apiV1.LiveEnterRes, err error) {
	userId := ctxUserId(ctx)
	wsLib.PushRoom(req.RoomID, wsLib.Message{Type: "enter", RoomID: req.RoomID, UserID: userId})
	return &apiV1.LiveEnterRes{
		RoomID:   req.RoomID,
		UserID:   userId,
		WsURL:    "/ws",
		ClientID: "",
	}, nil
}

// Info 直播间详情
func (s *sLive) Info(ctx context.Context, req *apiV1.LiveInfoReq) (res *apiV1.LiveInfoRes, err error) {
	record, err := daoV1.LiveRoom.Ctx(ctx).Where("room_id", req.RoomID).One()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询直播间失败")
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(commonV1.ErrLiveNotFound, "直播间不存在")
	}
	res = &apiV1.LiveInfoRes{}
	if err := record.Struct(res); err != nil {
		return nil, err
	}
	return res, nil
}

// List 直播间列表
func (s *sLive) List(ctx context.Context, req *apiV1.LiveListReq) (res *apiV1.LiveListRes, err error) {
	page, size := req.Page, req.Size
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	offset := (page - 1) * size

	model := daoV1.LiveRoom.Ctx(ctx)
	if req.Status > 0 {
		model = model.Where("status", req.Status)
	}

	total, err := model.Count()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询直播间总数失败")
	}

	records, err := model.OrderDesc("viewer_cnt").Limit(offset, size).All()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询直播间列表失败")
	}

	list := make([]apiV1.LiveItem, 0, len(records))
	for _, rec := range records {
		list = append(list, apiV1.LiveItem{
			RoomID:    rec["room_id"].Uint64(),
			Title:     rec["title"].String(),
			Cover:     rec["cover"].String(),
			AnchorID:  rec["anchor_id"].Uint64(),
			Status:    rec["status"].Uint8(),
			ViewerCnt: rec["viewer_cnt"].Uint64(),
		})
	}
	return &apiV1.LiveListRes{List: list, Total: total}, nil
}

// Open 开播：创建/更新直播间并签发推拉流地址
func (s *sLive) Open(ctx context.Context, req *apiV1.LiveOpenReq) (res *apiV1.LiveOpenRes, err error) {
	userId := ctxUserId(ctx)
	if userId == 0 {
		return nil, gerror.NewCode(commonV1.ErrUnauthorized, "未登录")
	}
	roomID := userId

	count, err := daoV1.LiveRoom.Ctx(ctx).Where("room_id", roomID).Count()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询直播间失败")
	}

	data := map[string]interface{}{
		"room_id":   roomID,
		"title":     req.Title,
		"cover":     req.Cover,
		"anchor_id": userId,
		"status":    1,
		"live_type": req.LiveType,
	}
	if count > 0 {
		if _, err = daoV1.LiveRoom.Ctx(ctx).Where("room_id", roomID).Data(data).Update(); err != nil {
			return nil, gerror.WrapCode(commonV1.ErrDbError, err, "更新直播间失败")
		}
	} else {
		if _, err = daoV1.LiveRoom.Ctx(ctx).Data(data).Insert(); err != nil {
			return nil, gerror.WrapCode(commonV1.ErrDbError, err, "创建直播间失败")
		}
	}

	pushURL, playURL := txLib.BuildURLs(roomID)
	return &apiV1.LiveOpenRes{RoomID: roomID, PushURL: pushURL, PlayURL: playURL}, nil
}

// Close 关播
func (s *sLive) Close(ctx context.Context, req *apiV1.LiveCloseReq) (res *apiV1.LiveCloseRes, err error) {
	if _, err = daoV1.LiveRoom.Ctx(ctx).Where("room_id", req.RoomID).Data(map[string]interface{}{"status": 2}).Update(); err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "关播失败")
	}
	wsLib.PushRoom(req.RoomID, wsLib.Message{Type: "close", RoomID: req.RoomID})
	return &apiV1.LiveCloseRes{RoomID: req.RoomID, Status: 2}, nil
}

// GiftList 礼物列表
func (s *sLive) GiftList(ctx context.Context, req *apiV1.GiftListReq) (res *apiV1.GiftListRes, err error) {
	records, err := daoV1.Gift.ListOnSale(ctx).All()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询礼物失败")
	}
	list := make([]apiV1.GiftItem, 0, len(records))
	for _, rec := range records {
		list = append(list, apiV1.GiftItem{
			GiftID: rec["gift_id"].Uint64(),
			Name:   rec["name"].String(),
			Icon:   rec["icon"].String(),
			Price:  rec["price"].Uint64(),
			Type:   rec["type"].Uint8(),
		})
	}
	return &apiV1.GiftListRes{List: list}, nil
}

// SendGift 送礼：事务内原子扣币 + 写礼物流水，成功后广播
func (s *sLive) SendGift(ctx context.Context, req *apiV1.LiveSendGiftReq) (res *apiV1.LiveSendGiftRes, err error) {
	userId := ctxUserId(ctx)
	if userId == 0 {
		return nil, gerror.NewCode(commonV1.ErrUnauthorized, "未登录")
	}
	if req.Num == 0 {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "礼物数量必须大于0")
	}

	giftRec, err := daoV1.Gift.FindByGiftId(ctx, req.GiftID).One()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询礼物失败")
	}
	if giftRec.IsEmpty() {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "礼物不存在")
	}

	var gift giftV1.GiftEntity
	if err = giftRec.Struct(&gift); err != nil {
		return nil, err
	}

	roomRec, err := daoV1.LiveRoom.Ctx(ctx).Where("room_id", req.RoomID).One()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询直播间失败")
	}
	anchorID := roomRec["anchor_id"].Uint64()

	total := gift.Price * req.Num

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, e := tx.Model(daoV1.User.Table()).
			Where("id", userId).
			Where("coin >= ?", total).
			Decrement("coin", total)
		if e != nil {
			return e
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			return gerror.NewCode(commonV1.ErrInvalidParam, "余额不足")
		}

		_, e = tx.Model(daoV1.GiftRecord.Table()).Data(map[string]interface{}{
			"room_id":    req.RoomID,
			"user_id":    userId,
			"anchor_id":  anchorID,
			"gift_id":    req.GiftID,
			"num":        req.Num,
			"unit_price": gift.Price,
			"total":      total,
			"created_at": gtime.Now(),
		}).Insert()
		if e != nil {
			return e
		}
		balRow, e := tx.Model(daoV1.User.Table()).Fields("coin").Where("id", userId).One()
		if e != nil {
			return e
		}
		var bal uint64
		if !balRow.IsEmpty() {
			bal = balRow["coin"].Uint64()
		}
		_, e = tx.Model(daoV1.WalletRecord.Table()).Data(map[string]interface{}{
			"user_id":    userId,
			"type":       "gift",
			"amount":     -int64(total),
			"balance":    bal,
			"reference":  "gift_" + gconv.String(req.RoomID) + "_" + gconv.String(req.GiftID),
			"remark":     "送礼消费",
			"created_at": gtime.Now(),
		}).Insert()
		return e
	})
	if err != nil {
		if gerr := gerror.Cause(err); gerr != nil {
			return nil, gerr
		}
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "送礼失败")
	}

	wsLib.PushRoom(req.RoomID, wsLib.Message{
		Type:   "gift",
		RoomID: req.RoomID,
		UserID: userId,
		Data: g.Map{
			"gift_id": req.GiftID,
			"name":    gift.Name,
			"num":     req.Num,
			"price":   gift.Price,
		},
	})

	balRec, err := daoV1.User.Ctx(ctx).Where("id", userId).One()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询余额失败")
	}

	return &apiV1.LiveSendGiftRes{CoinBalance: balRec["coin"].Uint64()}, nil
}

// Danmu 发送弹幕：广播到房间
func (s *sLive) Danmu(ctx context.Context, req *apiV1.LiveDanmuReq) (res *apiV1.LiveDanmuRes, err error) {
	userId := ctxUserId(ctx)
	wsLib.PushRoom(req.RoomID, wsLib.Message{
		Type:   "danmu",
		RoomID: req.RoomID,
		UserID: userId,
		Data:   g.Map{"content": req.Content},
	})
	return &apiV1.LiveDanmuRes{}, nil
}
