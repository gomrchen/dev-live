package token

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	defaultSecret = "please_change_me_in_env"
	defaultExpire = 720 * time.Hour
)

var ErrSecretNotConfigured = errors.New("JWT_SECRET is not configured")

// Claims 自定义 JWT 载荷
type Claims struct {
	UserID uint64 `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func secret() ([]byte, error) {
	s := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if s == "" || s == defaultSecret {
		if strings.EqualFold(os.Getenv("APP_ENV"), "production") || strings.EqualFold(os.Getenv("APP_ENV"), "prod") {
			return nil, ErrSecretNotConfigured
		}
		if s == "" {
			s = defaultSecret
		}
	}
	return []byte(s), nil
}

// Generate 为用户签发 Token
func Generate(userID uint64, role string) (string, error) {
	key, err := secret()
	if err != nil {
		return "", err
	}
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "live-api",
			Subject:   role,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(defaultExpire)),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(key)
}

// Parse 解析并校验 Token
func Parse(tokenStr string) (*Claims, error) {
	key, err := secret()
	if err != nil {
		return nil, err
	}
	claims := &Claims{}
	t, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, jwt.ErrSignatureInvalid
		}
		return key, nil
	}, jwt.WithIssuer("live-api"))
	if err != nil {
		return nil, err
	}
	if !t.Valid || (claims.Role != "user" && claims.Role != "admin") {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}
