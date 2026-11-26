package v1

import (
	"context"

	apiV1 "go_source/api/v1"
)

// IAdmin 后台管理业务接口
type IAdmin interface {
	Login(ctx context.Context, req *apiV1.AdminLoginReq) (res *apiV1.AdminLoginRes, err error)
	UserList(ctx context.Context, req *apiV1.AdminUserListReq) (res *apiV1.AdminUserListRes, err error)
	UserStatus(ctx context.Context, req *apiV1.AdminUserStatusReq) (err error)
	OrderList(ctx context.Context, req *apiV1.AdminOrderListReq) (res *apiV1.AdminOrderListRes, err error)
	WithdrawList(ctx context.Context, req *apiV1.AdminWithdrawListReq) (res *apiV1.AdminWithdrawListRes, err error)
	WithdrawReview(ctx context.Context, req *apiV1.AdminWithdrawReviewReq) (err error)
	ConfigList(ctx context.Context, req *apiV1.SysConfigListReq) (res *apiV1.SysConfigListRes, err error)
	ConfigSet(ctx context.Context, req *apiV1.SysConfigSetReq) (res *apiV1.SysConfigSetRes, err error)
	GiftList(ctx context.Context, req *apiV1.AdminGiftListReq) (res *apiV1.AdminGiftListRes, err error)
	GiftCreate(ctx context.Context, req *apiV1.AdminGiftCreateReq) (res *apiV1.AdminGiftCreateRes, err error)
	GiftStatus(ctx context.Context, req *apiV1.AdminGiftStatusReq) (err error)
	RoomList(ctx context.Context, req *apiV1.RoomListReq) (res *apiV1.RoomListRes, err error)
	RoomClose(ctx context.Context, req *apiV1.RoomCloseReq) (err error)
	AuditList(ctx context.Context, req *apiV1.AdminAuditListReq) (res *apiV1.AdminAuditListRes, err error)
}
