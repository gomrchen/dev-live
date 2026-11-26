package v1

import (
	"context"

	commonV1 "go_source/api/common"
	apiV1 "go_source/api/v1"
	daoV1 "go_source/dao"
	tokenLib "go_source/library/token"
	modelV1 "go_source/model/entity"
	voV1 "go_source/model/vo"
	serviceV1 "go_source/service/v1"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"golang.org/x/crypto/bcrypt"
)

var userSvc = &sUser{}

type sUser struct{}

// User 返回用户业务逻辑单例
func User() *sUser {
	return userSvc
}

var _ serviceV1.IUser = (*sUser)(nil)

// ctxUserId 从上下文中提取当前登录用户 ID
func ctxUserId(ctx context.Context) uint64 {
	if v := ctx.Value("user_id"); v != nil {
		if id, ok := v.(uint64); ok {
			return id
		}
	}
	return 0
}

// Login 用户登录：验证账号密码，签发 JWT Token
func (s *sUser) Login(ctx context.Context, req *apiV1.UserLoginReq) (res *apiV1.UserLoginRes, err error) {
	record, err := daoV1.User.Ctx(ctx).Where("username = ? OR mobile = ?", req.Account, req.Account).One()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询用户失败")
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(commonV1.ErrUserNotExist, "账号不存在")
	}

	var entity modelV1.UserEntity
	if err := record.Struct(&entity); err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(entity.Password), []byte(req.Password)); err != nil {
		return nil, gerror.NewCode(commonV1.ErrUserPasswordErr, "密码错误")
	}

	tokenStr, err := tokenLib.Generate(entity.Id, "user")
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrServerError, err, "生成 Token 失败")
	}

	return &apiV1.UserLoginRes{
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

// Register 用户注册：检查重复、密码加密、插入
func (s *sUser) Register(ctx context.Context, req *apiV1.UserRegisterReq) (res *apiV1.UserRegisterRes, err error) {
	exists, err := daoV1.User.Ctx(ctx).Where("username", req.Username).Count()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询用户失败")
	}
	if exists > 0 {
		return nil, gerror.NewCode(commonV1.ErrInvalidParam, "用户名已存在")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrServerError, err, "密码加密失败")
	}

	now := gtime.Now()
	id, err := daoV1.User.Insert(ctx, map[string]interface{}{
		"username":   req.Username,
		"password":   string(hash),
		"nickname":   req.Nickname,
		"mobile":     req.Mobile,
		"status":     1,
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "注册失败")
	}

	return &apiV1.UserRegisterRes{UserId: id}, nil
}

// Info 获取当前登录用户信息
func (s *sUser) Info(ctx context.Context, req *apiV1.UserInfoReq) (res *apiV1.UserInfoRes, err error) {
	userId := ctxUserId(ctx)
	if userId == 0 {
		return nil, gerror.NewCode(commonV1.ErrUnauthorized, "未登录")
	}

	record, err := daoV1.User.Ctx(ctx).Where("id", userId).One()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询用户失败")
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(commonV1.ErrUserNotExist, "用户不存在")
	}

	var entity modelV1.UserEntity
	if err := record.Struct(&entity); err != nil {
		return nil, err
	}

	res = &apiV1.UserInfoRes{
		UserId:   entity.Id,
		Username: entity.Username,
		Nickname: entity.Nickname,
		Avatar:   entity.Avatar,
		Coin:     entity.Coin,
		Mobile:   entity.Mobile,
	}
	return res, nil
}

// HashPassword 对外暴露密码加密（供其他模块复用，如重置密码）
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
