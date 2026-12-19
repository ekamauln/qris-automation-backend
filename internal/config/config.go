package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	Database DBConfig
	Worker   WorkerConfig
	Business BusinessConfig
}

type AppConfig struct {
	Env         string
	Name        string
	Version     string
	Port        string
	BaseURL     string
	Timezone    string
	JWTSecret   string
	StorageDir  string
	AdminEmail  string
	AdminPass   string
	AdminName   string
}

type DBConfig struct {
	Host               string
	Port               string
	Name               string
	User               string
	Password           string
	SSLMode            string
	MaxOpenConns       int
	MaxIdleConns       int
	ConnMaxLifetimeMin int
}

type WorkerConfig struct {
	Enabled                 bool
	PollIntervalMs          int
	ExpiryIntervalSeconds   int
	MatchingIntervalSeconds int
	WebhookIntervalSeconds  int
}

type BusinessConfig struct {
	UniqueCodeMin               int
	UniqueCodeMax               int
	DefaultInvoiceExpirySeconds int
	WebhookMaxRetries           int
	WebhookTimeoutSeconds       int
}

func LoadConfig() *Config {
	// Try loading .env from current directory or parent directory
	if err := godotenv.Load(".env"); err != nil {
		if err2 := godotenv.Load("../.env"); err2 != nil {
			log.Println("[Config] No .env file found, using system environment variables")
		}
	}

	cfg := &Config{
		App: AppConfig{
			Env:        getEnv("APP_ENV", "development"),
			Name:       getEnv("APP_NAME", "qris-automation-api"),
			Version:    getEnv("APP_VERSION", "1.0.0"),
			Port:       getEnv("APP_PORT", "8080"),
			BaseURL:    getEnv("APP_BASE_URL", "http://localhost:8080"),
			Timezone:   getEnv("DEFAULT_TIMEZONE", "Asia/Jakarta"),
			JWTSecret:  getEnv("JWT_SECRET", "default-insecure-secret-key-change-it"),
			StorageDir: getEnv("STORAGE_DIR", "./storage/qris"),
			AdminEmail: getEnv("ADMIN_EMAIL", "admin@anuku.local"),
			AdminPass:  getEnv("ADMIN_PASSWORD", "AdminSecret123!"),
			AdminName:  getEnv("ADMIN_NAME", "Anuku Owner"),
		},
		Database: DBConfig{
			Host:               getEnv("DB_HOST", "localhost"),
			Port:               getEnv("DB_PORT", "5432"),
			Name:               getEnv("DB_NAME", "qris-automation"),
			User:               getEnv("DB_USER", "postgres"),
			Password:           getEnv("DB_PASSWORD", "postgres"),
			SSLMode:            getEnv("DB_SSL_MODE", "disable"),
			MaxOpenConns:       getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:       getEnvAsInt("DB_MAX_IDLE_CONNS", 10),
			ConnMaxLifetimeMin: getEnvAsInt("DB_CONN_MAX_LIFETIME_MINUTES", 30),
		},
		Worker: WorkerConfig{
			Enabled:                 getEnvAsBool("WORKER_ENABLED", true),
			PollIntervalMs:          getEnvAsInt("WORKER_POLL_INTERVAL_MS", 3000),
			ExpiryIntervalSeconds:   getEnvAsInt("EXPIRY_INTERVAL_SECONDS", 10),
			MatchingIntervalSeconds: getEnvAsInt("MATCHING_INTERVAL_SECONDS", 5),
			WebhookIntervalSeconds:  getEnvAsInt("WEBHOOK_INTERVAL_SECONDS", 5),
		},
		Business: BusinessConfig{
			UniqueCodeMin:               getEnvAsInt("UNIQUE_CODE_MIN", 1),
			UniqueCodeMax:               getEnvAsInt("UNIQUE_CODE_MAX", 999),
			DefaultInvoiceExpirySeconds: getEnvAsInt("DEFAULT_INVOICE_EXPIRY_SECONDS", 900),
			WebhookMaxRetries:           getEnvAsInt("WEBHOOK_MAX_RETRIES", 5),
			WebhookTimeoutSeconds:       getEnvAsInt("WEBHOOK_TIMEOUT_SECONDS", 10),
		},
	}

	return cfg
}

func (c *Config) DBConnMaxLifetime() time.Duration {
	return time.Duration(c.Database.ConnMaxLifetimeMin) * time.Minute
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	strVal := getEnv(key, "")
	if strVal == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(strVal)
	if err != nil {
		return defaultVal
	}
	return val
}

func getEnvAsBool(key string, defaultVal bool) bool {
	strVal := getEnv(key, "")
	if strVal == "" {
		return defaultVal
	}
	val, err := strconv.ParseBool(strVal)
	if err != nil {
		return defaultVal
	}
	return val
}
