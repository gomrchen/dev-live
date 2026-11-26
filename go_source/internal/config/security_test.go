package config

import "testing"

func TestValidateSecurityAllowsDevelopment(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("JWT_SECRET", "")
	if err := ValidateSecurity(); err != nil {
		t.Fatalf("development should allow local defaults: %v", err)
	}
}

func TestValidateSecurityRejectsProductionDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "please_change_me_in_env")
	t.Setenv("PAY_SIGN_KEY", "real-pay-key")
	t.Setenv("DB_PASS", "real-db-pass")
	t.Setenv("ADMIN_PASSWORD", "real-admin-pass")
	t.Setenv("SMS_PROVIDER", "aliyun")
	t.Setenv("TX_PUSH_DOMAIN", "push.example.com")
	t.Setenv("TX_PLAY_DOMAIN", "play.example.com")
	t.Setenv("TX_PUSH_KEY", "real-push-key")
	t.Setenv("CORS_ALLOW_ORIGINS", "https://admin.example.com")
	if err := ValidateSecurity(); err == nil {
		t.Fatal("production default JWT secret should be rejected")
	}
}

func TestValidateSecurityRequiresProductionValues(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
	t.Setenv("PAY_SIGN_KEY", "real-pay-key")
	t.Setenv("DB_PASS", "real-db-pass")
	t.Setenv("ADMIN_PASSWORD", "real-admin-pass")
	t.Setenv("SMS_PROVIDER", "aliyun")
	t.Setenv("TX_PUSH_DOMAIN", "push.example.com")
	t.Setenv("TX_PLAY_DOMAIN", "play.example.com")
	t.Setenv("TX_PUSH_KEY", "real-push-key")
	t.Setenv("CORS_ALLOW_ORIGINS", "https://admin.example.com")
	if err := ValidateSecurity(); err != nil {
		t.Fatalf("complete production values should pass: %v", err)
	}
}

func TestValidateSecurityRejectsWildcardCORS(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
	t.Setenv("PAY_SIGN_KEY", "real-pay-key")
	t.Setenv("DB_PASS", "real-db-pass")
	t.Setenv("ADMIN_PASSWORD", "real-admin-pass")
	t.Setenv("SMS_PROVIDER", "aliyun")
	t.Setenv("TX_PUSH_DOMAIN", "push.example.com")
	t.Setenv("TX_PLAY_DOMAIN", "play.example.com")
	t.Setenv("TX_PUSH_KEY", "real-push-key")
	t.Setenv("CORS_ALLOW_ORIGINS", "*")
	if err := ValidateSecurity(); err == nil {
		t.Fatal("production wildcard CORS should be rejected")
	}
}
