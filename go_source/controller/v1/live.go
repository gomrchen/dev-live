package v1

import (
	"context"

	apiV1 "go_source/api/v1"
	logicV1 "go_source/logic/v1"
)

type liveController struct{}

// Live 直播控制器单例（需鉴权）
var Live = liveController{}

// LiveEnter 进入直播间
func (c *liveController) LiveEnter(ctx context.Context, req *apiV1.LiveEnterReq) (res *apiV1.LiveEnterRes, err error) {
	return logicV1.Live().Enter(ctx, req)
}

// LiveInfo 直播间详情
func (c *liveController) LiveInfo(ctx context.Context, req *apiV1.LiveInfoReq) (res *apiV1.LiveInfoRes, err error) {
	return logicV1.Live().Info(ctx, req)
}

// LiveList 直播间列表
func (c *liveController) LiveList(ctx context.Context, req *apiV1.LiveListReq) (res *apiV1.LiveListRes, err error) {
	return logicV1.Live().List(ctx, req)
}

// LiveOpen 开播
func (c *liveController) LiveOpen(ctx context.Context, req *apiV1.LiveOpenReq) (res *apiV1.LiveOpenRes, err error) {
	return logicV1.Live().Open(ctx, req)
}

// LiveClose 关播
func (c *liveController) LiveClose(ctx context.Context, req *apiV1.LiveCloseReq) (res *apiV1.LiveCloseRes, err error) {
	return logicV1.Live().Close(ctx, req)
}

// LiveGiftList 礼物列表
func (c *liveController) LiveGiftList(ctx context.Context, req *apiV1.GiftListReq) (res *apiV1.GiftListRes, err error) {
	return logicV1.Live().GiftList(ctx, req)
}

// LiveSendGift 送礼
func (c *liveController) LiveSendGift(ctx context.Context, req *apiV1.LiveSendGiftReq) (res *apiV1.LiveSendGiftRes, err error) {
	return logicV1.Live().SendGift(ctx, req)
}

// LiveDanmu 发送弹幕
func (c *liveController) LiveDanmu(ctx context.Context, req *apiV1.LiveDanmuReq) (res *apiV1.LiveDanmuRes, err error) {
	return logicV1.Live().Danmu(ctx, req)
}

// LiveRank 直播间榜单
func (c *liveController) LiveRank(ctx context.Context, req *apiV1.RankReq) (res *apiV1.RankRes, err error) {
	return logicV1.Live().Rank(ctx, req)
}
