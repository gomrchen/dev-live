package pay

import (
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"os"
	"sort"
	"strings"
)

var errKeyNotConfigured = errors.New("PAY_SIGN_KEY is not configured")

func signKey() string {
	if v := os.Getenv("PAY_SIGN_KEY"); v != "" {
		return v
	}
	return "change_me_pay_key"
}

func md5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// GenerateSign 对参数按 key 升序拼接后追加密钥，生成大写 MD5 签名
func GenerateSign(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		if params[k] == "" {
			continue
		}
		sb.WriteString(k)
		sb.WriteString("=")
		sb.WriteString(params[k])
		sb.WriteString("&")
	}
	sb.WriteString("key=")
	sb.WriteString(signKey())

	return strings.ToUpper(md5Hex(sb.String()))
}

// VerifySign 校验签名（恒等时间比较，避免时序侧信道）
func VerifySign(params map[string]string, sign string) bool {
	if sign == "" {
		return false
	}
	expected := GenerateSign(params)
	return subtle.ConstantTimeCompare([]byte(strings.ToUpper(sign)), []byte(expected)) == 1
}

// ValidateKey 校验生产环境签名密钥已配置且非默认
func ValidateKey() error {
	k := os.Getenv("PAY_SIGN_KEY")
	if k == "" || k == "change_me_pay_key" {
		return errKeyNotConfigured
	}
	return nil
}
