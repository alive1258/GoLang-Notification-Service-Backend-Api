package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	App      AppConfig
	DB       DBConfig
	Redis    RedisConfig
	RabbitMQ RabbitMQConfig
	Auth     AuthConfig
	Provider ProviderConfig
}

type AppConfig struct {
	Env         string
	Port        string
	LogLevel    string
	BaseURL     string
	WorkerCount int
}

type DBConfig struct {
	Host, Port, User, Password, Name, SSLMode string
	MaxOpenConns, MaxIdleConns                 int
	ConnMaxLifetime                            time.Duration
}

type RedisConfig struct{ Addr, Password string; DB int }
type RabbitMQConfig struct{ URL, Exchange string }
type AuthConfig struct {
	JWTSecret       string
	JWTTTL          time.Duration
	APIKeyPepper    string
	EncryptionKey   string // 32 bytes for AES-256
}
type ProviderConfig struct {
	EmailProvider string // resend|ses|mock
	SMSProvider   string // twilio|vonage|mock
	PushProvider  string // fcm|apns|mock
	ResendAPIKey  string
	TwilioSID     string
	TwilioToken   string
	TwilioFrom    string
	FCMCredentials string
}

func Load() *Config {
	return &Config{
		App: AppConfig{
			Env: getEnv("APP_ENV", "development"), Port: getEnv("PORT", "8080"),
			LogLevel: getEnv("LOG_LEVEL", "info"), BaseURL: getEnv("BASE_URL", "http://localhost:8080"),
			WorkerCount: getIntEnv("WORKER_COUNT", 10),
		},
		DB: DBConfig{
			Host: getEnv("DB_HOST", "localhost"), Port: getEnv("DB_PORT", "5432"),
			User: getEnv("DB_USER", "postgres"), Password: getEnv("DB_PASSWORD", "postgres"),
			Name: getEnv("DB_NAME", "notification_service"), SSLMode: getEnv("DB_SSLMODE", "disable"),
			MaxOpenConns: getIntEnv("DB_MAX_OPEN", 25), MaxIdleConns: getIntEnv("DB_MAX_IDLE", 10),
			ConnMaxLifetime: time.Duration(getIntEnv("DB_CONN_LIFETIME_MIN", 30)) * time.Minute,
		},
		Redis: RedisConfig{Addr: getEnv("REDIS_ADDR", "localhost:6379"), Password: getEnv("REDIS_PASSWORD", ""), DB: getIntEnv("REDIS_DB", 0)},
		RabbitMQ: RabbitMQConfig{URL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"), Exchange: getEnv("RABBITMQ_EXCHANGE", "notifications")},
		Auth: AuthConfig{
			JWTSecret: getEnv("JWT_SECRET", "change-me-in-prod"), JWTTTL: time.Duration(getIntEnv("JWT_TTL_HOURS", 24)) * time.Hour,
			APIKeyPepper: getEnv("API_KEY_PEPPER", "pepper"), EncryptionKey: getEnv("ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef"),
		},
		Provider: ProviderConfig{
			EmailProvider: getEnv("EMAIL_PROVIDER", "mock"), SMSProvider: getEnv("SMS_PROVIDER", "mock"), PushProvider: getEnv("PUSH_PROVIDER", "mock"),
			ResendAPIKey: getEnv("RESEND_API_KEY", ""), TwilioSID: getEnv("TWILIO_SID", ""),
			TwilioToken: getEnv("TWILIO_TOKEN", ""), TwilioFrom: getEnv("TWILIO_FROM", ""), FCMCredentials: getEnv("FCM_CREDENTIALS", ""),
		},
	}
}

func getEnv(k, d string) string { if v := os.Getenv(k); v != "" { return v }; return d }
func getIntEnv(k string, d int) int { if v, err := strconv.Atoi(os.Getenv(k)); err == nil { return v }; return d }