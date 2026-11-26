package v1

import (
	"context"

	apiV1 "go_source/api/v1"
	logicV1 "go_source/logic/v1"
)

type adminController struct{}

// Admin 后台管理控制器
var Admin = adminController{}

// UserList 用户列表
func (c *adminController) UserList(ctx context.Context, req *apiV1.AdminUserListReq) (res *apiV1.AdminUserListRes, err error) {
	return logicV1.Admin().UserList(ctx, req)
}

// UserStatus 修改用户状态
func (c *adminController) UserStatus(ctx context.Context, req *apiV1.AdminUserStatusReq) (res *struct{}, err error) {
	if err = logicV1.Admin().UserStatus(ctx, req); err != nil {
		return nil, err
	}
	return &struct{}{}, nil
}

// OrderList 订单列表
func (c *adminController) OrderList(ctx context.Context, req *apiV1.AdminOrderListReq) (res *apiV1.AdminOrderListRes, err error) {
	return logicV1.Admin().OrderList(ctx, req)
}

// WithdrawList 提现列表
func (c *adminController) WithdrawList(ctx context.Context, req *apiV1.AdminWithdrawListReq) (res *apiV1.AdminWithdrawListRes, err error) {
	return logicV1.Admin().WithdrawList(ctx, req)
}

// WithdrawReview 审核提现
func (c *adminController) WithdrawReview(ctx context.Context, req *apiV1.AdminWithdrawReviewReq) (res *struct{}, err error) {
	if err = logicV1.Admin().WithdrawReview(ctx, req); err != nil {
		return nil, err
	}
	return &struct{}{}, nil
}

// ConfigList 系统参数列表
func (c *adminController) ConfigList(ctx context.Context, req *apiV1.SysConfigListReq) (res *apiV1.SysConfigListRes, err error) {
	return logicV1.Admin().ConfigList(ctx, req)
}

// ConfigSet 设置系统参数
func (c *adminController) ConfigSet(ctx context.Context, req *apiV1.SysConfigSetReq) (res *apiV1.SysConfigSetRes, err error) {
	return logicV1.Admin().ConfigSet(ctx, req)
}

// GiftList 礼物列表
func (c *adminController) GiftList(ctx context.Context, req *apiV1.AdminGiftListReq) (res *apiV1.AdminGiftListRes, err error) {
	return logicV1.Admin().GiftList(ctx, req)
}

// GiftCreate 新增礼物
func (c *adminController) GiftCreate(ctx context.Context, req *apiV1.AdminGiftCreateReq) (res *apiV1.AdminGiftCreateRes, err error) {
	return logicV1.Admin().GiftCreate(ctx, req)
}

// GiftStatus 上下架礼物
func (c *adminController) GiftStatus(ctx context.Context, req *apiV1.AdminGiftStatusReq) (res *struct{}, err error) {
	if err = logicV1.Admin().GiftStatus(ctx, req); err != nil {
		return nil, err
	}
	return &struct{}{}, nil
}

// RoomList 直播间列表
func (c *adminController) RoomList(ctx context.Context, req *apiV1.RoomListReq) (res *apiV1.RoomListRes, err error) {
	return logicV1.Admin().RoomList(ctx, req)
}

// RoomClose 强制关播
func (c *adminController) RoomClose(ctx context.Context, req *apiV1.RoomCloseReq) (res *apiV1.RoomCloseRes, err error) {
	if err = logicV1.Admin().RoomClose(ctx, req); err != nil {
		return nil, err
	}
	return &apiV1.RoomCloseRes{RoomID: req.RoomID, Status: 2}, nil
}

// AdminLogin 管理员登录（免鉴权，凭据由服务端环境变量控制）
type adminLoginController struct{}

var AdminLogin = adminLoginController{}

func (c *adminLoginController) Login(ctx context.Context, req *apiV1.AdminLoginReq) (res *apiV1.AdminLoginRes, err error) {
	return logicV1.Admin().Login(ctx, req)
}
