package v1

import (
	"context"

	apiV1 "go_source/api/v1"
)

// ILive 直播业务接口
type ILive interface {
	Enter(ctx context.Context, req *apiV1.LiveEnterReq) (res *apiV1.LiveEnterRes, err error)
	Info(ctx context.Context, req *apiV1.LiveInfoReq) (res *apiV1.LiveInfoRes, err error)
	List(ctx context.Context, req *apiV1.LiveListReq) (res *apiV1.LiveListRes, err error)
	Open(ctx context.Context, req *apiV1.LiveOpenReq) (res *apiV1.LiveOpenRes, err error)
	Close(ctx context.Context, req *apiV1.LiveCloseReq) (res *apiV1.LiveCloseRes, err error)
	GiftList(ctx context.Context, req *apiV1.GiftListReq) (res *apiV1.GiftListRes, err error)
	SendGift(ctx context.Context, req *apiV1.LiveSendGiftReq) (res *apiV1.LiveSendGiftRes, err error)
	Danmu(ctx context.Context, req *apiV1.LiveDanmuReq) (res *apiV1.LiveDanmuRes, err error)
	Rank(ctx context.Context, req *apiV1.RankReq) (res *apiV1.RankRes, err error)
}
