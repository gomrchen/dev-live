package game

import (
	"context"
	"errors"
	"fmt"
)

// TransferType 额度转换方向
const (
	TransferIn  uint8 = 1 // 转入游戏
	TransferOut uint8 = 2 // 转出到钱包
)

var ErrInvalidChannel = errors.New("invalid game channel")
var ErrInvalidTransfer = errors.New("invalid transfer type")

// SupportedChannel 判断渠道是否受支持
func SupportedChannel(channel string) bool {
	switch channel {
	case "ag", "sa", "og", "pt":
		return true
	}
	return false
}

// TransferResult 第三方转账结果
type TransferResult struct {
	ThirdOrderNo string
	GameCoin     uint64
}

// Provider 第三方游戏渠道适配接口，生产替换为真实渠道 API 实现
type Provider interface {
	// LoginToken 换取第三方游戏登录令牌与入口地址
	LoginToken(ctx context.Context, userID uint64, channel string) (token string, url string, err error)
	// Transfer 向第三方发起额度转入/转出
	Transfer(ctx context.Context, userID uint64, channel string, transferType uint8, amount uint64) (*TransferResult, error)
}

// MockProvider 开发用渠道实现，本地记录，不发起真实请求
type MockProvider struct{}

// LoginToken 生成可预测的 mock 令牌
func (m *MockProvider) LoginToken(ctx context.Context, userID uint64, channel string) (string, string, error) {
	if !SupportedChannel(channel) {
		return "", "", ErrInvalidChannel
	}
	token := fmt.Sprintf("mock-token-%s-%d", channel, userID)
	url := fmt.Sprintf("https://mock-game.example.com/%s?token=%s", channel, token)
	return token, url, nil
}

// Transfer 生成可预测的第三方订单号
func (m *MockProvider) Transfer(ctx context.Context, userID uint64, channel string, transferType uint8, amount uint64) (*TransferResult, error) {
	if !SupportedChannel(channel) {
		return nil, ErrInvalidChannel
	}
	if transferType != TransferIn && transferType != TransferOut {
		return nil, ErrInvalidTransfer
	}
	return &TransferResult{
		ThirdOrderNo: fmt.Sprintf("mock-%s-%d-%d-%d", channel, userID, transferType, amount),
	}, nil
}

var defaultProvider Provider = &MockProvider{}

// ProviderDefault 返回默认渠道适配器
func ProviderDefault() Provider { return defaultProvider }

// SetProvider 注入真实渠道适配器
func SetProvider(p Provider) { defaultProvider = p }
