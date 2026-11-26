package v1

import (
	"context"
	"time"

	commonV1 "go_source/api/common"
	apiV1 "go_source/api/v1"
	daoV1 "go_source/dao"
	"go_source/library/sms"
	tokenLib "go_source/library/token"
	modelV1 "go_source/model/entity"
	voV1 "go_source/model/vo"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
)

const smsCodeTTL = 5 * time.Minute
const smsSendInterval = 60 * time.Second

// SendCode 发送短信验证码。生产替换 sms.Sender 与 sms.CodeStore 为真实实现。
func (s *sUser) SendCode(ctx context.Context, req *apiV1.SendCodeReq) (res *apiV1.SendCodeRes, err error) {
	allowed, err := sms.Store().CanSend(ctx, req.Mobile, smsSendInterval)
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrServerError, err, "验证码频控失败")
	}
	if !allowed {
		return nil, gerror.NewCode(commonV1.ErrTooManyRequests, "验证码发送过于频繁")
	}

	code := sms.GenerateCode()
	if err = sms.Store().Set(ctx, req.Mobile, code, smsCodeTTL); err != nil {
		return nil, gerror.WrapCode(commonV1.ErrServerError, err, "验证码保存失败")
	}
	if err = sms.DefaultSender().Send(ctx, req.Mobile, "您的验证码是："+code+"，5分钟内有效。"); err != nil {
		_ = sms.Store().Remove(ctx, req.Mobile)
		return nil, gerror.WrapCode(commonV1.ErrServerError, err, "短信发送失败")
	}
	// MockSender 不记录验证码；正式发送由供应商完成。
	g.Log().Infof(ctx, "[SMS] code sent mobile=%s", maskMobile(req.Mobile))
	return &apiV1.SendCodeRes{}, nil
}

func maskMobile(mobile string) string {
	if len(mobile) < 7 {
		return "***"
	}
	return mobile[:3] + "****" + mobile[len(mobile)-4:]
}

// CodeLogin 验证码登录：校验成功则登录，用户不存在则自动注册
func (s *sUser) CodeLogin(ctx context.Context, req *apiV1.CodeLoginReq) (res *apiV1.CodeLoginRes, err error) {
	ok, err := sms.Store().Consume(ctx, req.Mobile, req.Code)
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrServerError, err, "验证码读取失败")
	}
	if !ok {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "验证码错误或已过期")
	}

	record, err := daoV1.User.Ctx(ctx).Where("mobile", req.Mobile).One()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询用户失败")
	}

	var entity modelV1.UserEntity
	if record.IsEmpty() {
		hash, e := HashPassword(grand.Str("abcdefghijklmnopqrstuvwxyz", 16))
		if e != nil {
			return nil, gerror.WrapCode(commonV1.ErrServerError, e, "密码加密失败")
		}
		now := gtime.Now()
		id, e := daoV1.User.Insert(ctx, map[string]interface{}{
			"username":   req.Mobile,
			"password":   hash,
			"nickname":   "用户" + req.Mobile[len(req.Mobile)-4:],
			"mobile":     req.Mobile,
			"status":     1,
			"created_at": now,
			"updated_at": now,
		})
		if e != nil {
			return nil, gerror.WrapCode(commonV1.ErrDbError, e, "自动注册失败")
		}
		entity.Id = id
		entity.Username = req.Mobile
		entity.Nickname = "用户" + req.Mobile[len(req.Mobile)-4:]
		entity.Mobile = req.Mobile
	} else {
		if err = record.Struct(&entity); err != nil {
			return nil, err
		}
		if entity.Status == 2 {
			return nil, gerror.NewCode(commonV1.ErrForbidden, "账号已被禁用")
		}
	}

	tokenStr, err := tokenLib.Generate(entity.Id, "user")
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrServerError, err, "生成 Token 失败")
	}

	return &apiV1.CodeLoginRes{
		Token:  tokenStr,
		UserId: entity.Id,
		User: &voV1.UserVO{
			UserId:   entity.Id,
			Username: entity.Username,
			Nickname: entity.Nickname,
			Avatar:   entity.Avatar,
			Coin:     entity.Coin,
		},
	}, nil
}
