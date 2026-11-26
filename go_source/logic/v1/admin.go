package v1

import (
	"context"
	"crypto/subtle"
	"os"

	commonV1 "go_source/api/common"
	apiV1 "go_source/api/v1"
	daoV1 "go_source/dao"
	tokenLib "go_source/library/token"
	wsLib "go_source/library/ws"
	serviceV1 "go_source/service/v1"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

var admin = &sAdmin{}

// sAdmin 后台管理业务逻辑实现
type sAdmin struct{}

// Admin 返回后台管理业务逻辑单例
func Admin() *sAdmin {
	return admin
}

var _ serviceV1.IAdmin = (*sAdmin)(nil)

func normalizePage(page, size int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	return page, size
}

// UserList 用户列表
func (s *sAdmin) UserList(ctx context.Context, req *apiV1.AdminUserListReq) (res *apiV1.AdminUserListRes, err error) {
	page, size := normalizePage(req.Page, req.Size)
	offset := (page - 1) * size

	model := daoV1.User.Ctx(ctx)
	total, err := model.Count()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询用户总数失败")
	}

	records, err := model.OrderDesc("id").Limit(offset, size).All()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询用户列表失败")
	}

	list := make([]apiV1.AdminUserItem, 0, len(records))
	for _, rec := range records {
		list = append(list, apiV1.AdminUserItem{
			ID:       rec["id"].Uint64(),
			Username: rec["username"].String(),
			Mobile:   rec["mobile"].String(),
			Status:   rec["status"].Uint8(),
			Coin:     rec["coin"].Uint64(),
		})
	}
	return &apiV1.AdminUserListRes{List: list, Total: total}, nil
}

// UserStatus 修改用户状态（1 正常 / 2 禁用）
func (s *sAdmin) UserStatus(ctx context.Context, req *apiV1.AdminUserStatusReq) (err error) {
	_, err = daoV1.User.Ctx(ctx).Where("id", req.ID).Data(map[string]interface{}{"status": req.Status}).Update()
	if err != nil {
		return gerror.WrapCode(commonV1.ErrDbError, err, "更新用户状态失败")
	}
	return nil
}

// OrderList 订单列表
func (s *sAdmin) OrderList(ctx context.Context, req *apiV1.AdminOrderListReq) (res *apiV1.AdminOrderListRes, err error) {
	page, size := normalizePage(req.Page, req.Size)
	offset := (page - 1) * size

	model := daoV1.Order.Ctx(ctx)
	total, err := model.Count()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询订单总数失败")
	}

	records, err := model.OrderDesc("id").Limit(offset, size).All()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询订单列表失败")
	}

	list := make([]apiV1.AdminOrderItem, 0, len(records))
	for _, rec := range records {
		list = append(list, apiV1.AdminOrderItem{
			OrderNo: rec["order_no"].String(),
			UserID:  rec["user_id"].Uint64(),
			Amount:  rec["amount"].Uint64(),
			Coin:    rec["coin"].Uint64(),
			Status:  rec["status"].Uint8(),
		})
	}
	return &apiV1.AdminOrderListRes{List: list, Total: total}, nil
}

// VerifyAdminCredential 用恒等比较校验管理员账号密码（防时序攻击）
func VerifyAdminCredential(username, password, expectedUser, expectedPass string) bool {
	return subtle.ConstantTimeCompare([]byte(username), []byte(expectedUser)) == 1 &&
		subtle.ConstantTimeCompare([]byte(password), []byte(expectedPass)) == 1
}

// Login 管理员登录。凭据仅来自环境变量（ADMIN_USERNAME/ADMIN_PASSWORD），不受理客户端注册。
func (s *sAdmin) Login(ctx context.Context, req *apiV1.AdminLoginReq) (res *apiV1.AdminLoginRes, err error) {
	expUser := os.Getenv("ADMIN_USERNAME")
	if expUser == "" {
		expUser = "admin"
	}
	expPass := os.Getenv("ADMIN_PASSWORD")
	if expPass == "" {
		return nil, gerror.NewCode(commonV1.ErrForbidden, "管理员登录未配置")
	}
	if !VerifyAdminCredential(req.Username, req.Password, expUser, expPass) {
		return nil, gerror.NewCode(commonV1.ErrUnauthorized, "账号或密码错误")
	}

	tokenStr, err := tokenLib.Generate(0, "admin")
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrServerError, err, "生成 Token 失败")
	}

	return &apiV1.AdminLoginRes{Token: tokenStr, Role: "admin"}, nil
}

// ConfigList 系统参数列表
func (s *sAdmin) ConfigList(ctx context.Context, req *apiV1.SysConfigListReq) (res *apiV1.SysConfigListRes, err error) {
	page, size := normalizePage(req.Page, req.Size)
	model := daoV1.SysConfig.Ctx(ctx)
	total, err := model.Count()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询系统参数失败")
	}
	records, err := model.OrderDesc("id").Limit((page-1)*size, size).All()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询系统参数失败")
	}
	list := make([]apiV1.SysConfigItem, 0, len(records))
	for _, rec := range records {
		list = append(list, apiV1.SysConfigItem{
			ID:          rec["id"].Uint64(),
			ConfigKey:   rec["config_key"].String(),
			ConfigValue: rec["config_value"].String(),
			Remark:      rec["remark"].String(),
		})
	}
	return &apiV1.SysConfigListRes{List: list, Total: total}, nil
}

// ConfigSet 设置系统参数（不存在则插入，存在则更新）
func (s *sAdmin) ConfigSet(ctx context.Context, req *apiV1.SysConfigSetReq) (res *apiV1.SysConfigSetRes, err error) {
	key := req.ConfigKey
	if key == "" {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "参数键不能为空")
	}
	now := gtime.Now()
	exist, err := daoV1.SysConfig.FindByKey(ctx, key).One()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询参数失败")
	}
	data := g.Map{
		"config_key":   key,
		"config_value": req.ConfigValue,
		"remark":       req.Remark,
		"updated_at":   now,
	}
	if exist.IsEmpty() {
		data["created_at"] = now
		if _, err = daoV1.SysConfig.Ctx(ctx).Data(data).Insert(); err != nil {
			return nil, gerror.WrapCode(commonV1.ErrDbError, err, "创建参数失败")
		}
	} else {
		if _, err = daoV1.SysConfig.FindByKey(ctx, key).Data(data).Update(); err != nil {
			return nil, gerror.WrapCode(commonV1.ErrDbError, err, "更新参数失败")
		}
	}
	return &apiV1.SysConfigSetRes{ConfigKey: key, ConfigValue: req.ConfigValue}, nil
}

// GiftList 后台礼物列表
func (s *sAdmin) GiftList(ctx context.Context, req *apiV1.AdminGiftListReq) (res *apiV1.AdminGiftListRes, err error) {
	page, size := normalizePage(req.Page, req.Size)
	model := daoV1.Gift.Ctx(ctx)
	if req.Status > 0 {
		model = model.Where("status", req.Status)
	}
	total, err := model.Count()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询礼物失败")
	}
	records, err := model.OrderAsc("price").Limit((page-1)*size, size).All()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询礼物失败")
	}
	list := make([]apiV1.AdminGiftItem, 0, len(records))
	for _, rec := range records {
		list = append(list, apiV1.AdminGiftItem{
			ID:     rec["id"].Uint64(),
			GiftID: rec["gift_id"].Uint64(),
			Name:   rec["name"].String(),
			Icon:   rec["icon"].String(),
			Price:  rec["price"].Uint64(),
			Type:   rec["type"].Uint8(),
			Status: rec["status"].Uint8(),
		})
	}
	return &apiV1.AdminGiftListRes{List: list, Total: total}, nil
}

// GiftCreate 新增礼物（业务 gift_id 需唯一）
func (s *sAdmin) GiftCreate(ctx context.Context, req *apiV1.AdminGiftCreateReq) (res *apiV1.AdminGiftCreateRes, err error) {
	if req.GiftID == 0 || req.Price == 0 {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "礼物业务ID与价格必须大于0")
	}
	exist, err := daoV1.Gift.FindByGiftId(ctx, req.GiftID).One()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询礼物失败")
	}
	if !exist.IsEmpty() {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "礼物业务ID已存在")
	}
	status := req.Status
	if status == 0 {
		status = 1
	}
	_, err = daoV1.Gift.Ctx(ctx).Data(g.Map{
		"gift_id": req.GiftID,
		"name":    req.Name,
		"icon":    req.Icon,
		"price":   req.Price,
		"type":    req.Type,
		"status":  status,
	}).Insert()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "创建礼物失败")
	}
	return &apiV1.AdminGiftCreateRes{GiftID: req.GiftID}, nil
}

// GiftStatus 上下架礼物
func (s *sAdmin) GiftStatus(ctx context.Context, req *apiV1.AdminGiftStatusReq) (err error) {
	record, err := daoV1.Gift.FindByGiftId(ctx, req.GiftID).One()
	if err != nil {
		return gerror.WrapCode(commonV1.ErrDbError, err, "查询礼物失败")
	}
	if record.IsEmpty() {
		return gerror.NewCode(commonV1.ErrNotFound, "礼物不存在")
	}
	if _, err = daoV1.Gift.FindByGiftId(ctx, req.GiftID).Data(g.Map{"status": req.Status}).Update(); err != nil {
		return gerror.WrapCode(commonV1.ErrDbError, err, "更新礼物状态失败")
	}
	return nil
}

// RoomList 后台直播间列表
func (s *sAdmin) RoomList(ctx context.Context, req *apiV1.RoomListReq) (res *apiV1.RoomListRes, err error) {
	page, size := normalizePage(req.Page, req.Size)
	model := daoV1.LiveRoom.Ctx(ctx)
	if req.Status > 0 {
		model = model.Where("status", req.Status)
	}
	total, err := model.Count()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询直播间失败")
	}
	records, err := model.OrderDesc("id").Limit((page-1)*size, size).All()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询直播间失败")
	}
	list := make([]apiV1.RoomItem, 0, len(records))
	for _, rec := range records {
		list = append(list, apiV1.RoomItem{
			RoomID:    rec["room_id"].Uint64(),
			Title:     rec["title"].String(),
			Cover:     rec["cover"].String(),
			AnchorID:  rec["anchor_id"].Uint64(),
			Status:    rec["status"].Uint8(),
			ViewerCnt: rec["viewer_cnt"].Uint64(),
		})
	}
	return &apiV1.RoomListRes{List: list, Total: total}, nil
}

// RoomClose 强制关播
func (s *sAdmin) RoomClose(ctx context.Context, req *apiV1.RoomCloseReq) (err error) {
	record, err := daoV1.LiveRoom.Ctx(ctx).Where("room_id", req.RoomID).One()
	if err != nil {
		return gerror.WrapCode(commonV1.ErrDbError, err, "查询直播间失败")
	}
	if record.IsEmpty() {
		return gerror.NewCode(commonV1.ErrNotFound, "直播间不存在")
	}
	if _, err = daoV1.LiveRoom.Ctx(ctx).Where("room_id", req.RoomID).Data(g.Map{"status": 2}).Update(); err != nil {
		return gerror.WrapCode(commonV1.ErrDbError, err, "关播失败")
	}
	wsLib.PushRoom(req.RoomID, wsLib.Message{Type: "close", RoomID: req.RoomID})
	return nil
}
