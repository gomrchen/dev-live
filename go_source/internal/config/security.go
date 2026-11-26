package config

import (
	"fmt"
	"os"
	"strings"
)

const (
	defaultJWTSecret = "please_change_me_in_env"
	defaultPayKey    = "change_me_pay_key"
)

// IsProduction 判断是否为生产环境。
func IsProduction() bool {
	env := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	return env == "prod" || env == "production"
}

// ValidateSecurity 校验生产环境不能使用默认或空安全配置。
func ValidateSecurity() error {
	if !IsProduction() {
		return nil
	}

	checks := map[string]string{
		"JWT_SECRET":     os.Getenv("JWT_SECRET"),
		"PAY_SIGN_KEY":   os.Getenv("PAY_SIGN_KEY"),
		"DB_PASS":        os.Getenv("DB_PASS"),
		"ADMIN_PASSWORD": os.Getenv("ADMIN_PASSWORD"),
	}
	for name, value := range checks {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("production security variable %s is required", name)
		}
	}
	if checks["JWT_SECRET"] == defaultJWTSecret {
		return fmt.Errorf("JWT_SECRET still uses the development default")
	}
	if checks["PAY_SIGN_KEY"] == defaultPayKey {
		return fmt.Errorf("PAY_SIGN_KEY still uses the development default")
	}
	if len(checks["JWT_SECRET"]) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("SMS_PROVIDER")), "") || strings.EqualFold(strings.TrimSpace(os.Getenv("SMS_PROVIDER")), "mock") {
		return fmt.Errorf("production SMS_PROVIDER must be a real provider, not mock")
	}
	if os.Getenv("TX_PUSH_DOMAIN") == "" || os.Getenv("TX_PLAY_DOMAIN") == "" || os.Getenv("TX_PUSH_KEY") == "" {
		return fmt.Errorf("production TX_PUSH_DOMAIN, TX_PLAY_DOMAIN and TX_PUSH_KEY are required")
	}
	origins := strings.TrimSpace(os.Getenv("CORS_ALLOW_ORIGINS"))
	if origins == "" {
		return fmt.Errorf("production CORS_ALLOW_ORIGINS is required")
	}
	if origins == "*" {
		return fmt.Errorf("production CORS_ALLOW_ORIGINS must not be wildcard")
	}
	return nil
}
