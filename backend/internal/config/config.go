package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	App      AppConfig
	Frontend FrontendConfig
	Auth     AuthConfig
	AI       AIConfig
	Payment  PaymentConfig
	Database DatabaseConfig
}

type AppConfig struct {
	Name    string
	Env     string
	Port    string
	BaseURL string
}

type FrontendConfig struct {
	Dir string
}

type AuthConfig struct {
	JWTSecret             string
	JWTIssuer             string
	AccessTokenTTLSeconds int64
}

type AIConfig struct {
	Enabled                 bool
	Provider                string
	PreviewModel            string
	HDModel                 string
	ModelMapPath            string
	RuntimeConfigPath       string
	TrialKeys               []string
	PaidKeys                []string
	SoftConcurrencyPerKey   int
	CooldownSeconds         int64
	ProbeLimit              int
	DispatchMode            string
	WorkerPollIntervalMS    int
	WorkerHeartbeatSec      int64
	WorkerRecoverTimeoutSec int64
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
	Driver   string
}

type PaymentConfig struct {
	StripeSecretKey   string
	StripeWebhookKey  string
	PayPalClientID    string
	PayPalSecret      string
	PayPalWebhookID   string
	WeChatMchID       string
	WeChatAPIv3Key    string
	AlipayAppID       string
	AlipayPublicKey   string
	AllowedCurrencies []string
}

func Load() Config {
	return Config{
		App: AppConfig{
			Name:    getEnv("APP_NAME", "nuoying-ai"),
			Env:     getEnv("APP_ENV", "local"),
			Port:    getEnv("APP_PORT", "8080"),
			BaseURL: getEnv("APP_BASE_URL", "http://localhost:8080"),
		},
		Frontend: FrontendConfig{
			Dir: getEnv("FRONTEND_DIR", "../frontend/site"),
		},
		Auth: AuthConfig{
			JWTSecret:             getEnv("AUTH_JWT_SECRET", "nuoying-demo-secret"),
			JWTIssuer:             getEnv("AUTH_JWT_ISSUER", "nuoying-ai"),
			AccessTokenTTLSeconds: getEnvInt64("AUTH_ACCESS_TOKEN_TTL_SECONDS", 7200),
		},
		AI: AIConfig{
			Enabled:                 getEnvBool("AI_GATEWAY_ENABLED", "true"),
			Provider:                getEnv("AI_PROVIDER", "gemini"),
			PreviewModel:            getEnv("AI_PREVIEW_MODEL", "gemini-2.5-flash-image"),
			HDModel:                 getEnv("AI_HD_MODEL", "gemini-3-pro-image-preview"),
			ModelMapPath:            getEnv("AI_MODEL_MAP_PATH", "backend/config/ai-models.example.json"),
			RuntimeConfigPath:       getEnv("AI_RUNTIME_CONFIG_PATH", "config/ai-runtime.json"),
			TrialKeys:               getEnvList("AI_TRIAL_KEYS", []string{"gemini-trial-a", "gemini-trial-b"}),
			PaidKeys:                getEnvList("AI_PAID_KEYS", []string{"gemini-paid-a", "gemini-paid-b"}),
			SoftConcurrencyPerKey:   getEnvInt("AI_KEY_SOFT_CONCURRENCY", 2),
			CooldownSeconds:         getEnvInt64("AI_KEY_COOLDOWN_SECONDS", 30),
			ProbeLimit:              getEnvInt("AI_KEY_PROBE_LIMIT", 1),
			DispatchMode:            getEnv("JOB_EXECUTION_MODE", "inline"),
			WorkerPollIntervalMS:    getEnvInt("WORKER_POLL_INTERVAL_MS", 1500),
			WorkerHeartbeatSec:      getEnvInt64("WORKER_HEARTBEAT_INTERVAL_SECONDS", 20),
			WorkerRecoverTimeoutSec: getEnvInt64("WORKER_RECOVER_TIMEOUT_SECONDS", 900),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "127.0.0.1"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			Name:     getEnv("DB_NAME", "nuoying"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
			Driver:   getEnv("DB_DRIVER", "postgres"),
		},
		Payment: PaymentConfig{
			StripeSecretKey:   getEnv("STRIPE_SECRET_KEY", ""),
			StripeWebhookKey:  getEnv("STRIPE_WEBHOOK_SECRET", ""),
			PayPalClientID:    getEnv("PAYPAL_CLIENT_ID", ""),
			PayPalSecret:      getEnv("PAYPAL_SECRET", ""),
			PayPalWebhookID:   getEnv("PAYPAL_WEBHOOK_ID", ""),
			WeChatMchID:       getEnv("WECHAT_MCH_ID", ""),
			WeChatAPIv3Key:    getEnv("WECHAT_API_V3_KEY", ""),
			AlipayAppID:       getEnv("ALIPAY_APP_ID", ""),
			AlipayPublicKey:   getEnv("ALIPAY_PUBLIC_KEY", ""),
			AllowedCurrencies: []string{"CNY", "USD", "EUR", "GBP", "SGD", "JPY"},
		},
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func getEnvBool(key, fallback string) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		raw = fallback
	}
	switch strings.ToLower(raw) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func getEnvList(key string, fallback []string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value != "" {
			result = append(result, value)
		}
	}
	if len(result) == 0 {
		return fallback
	}
	return result
}
