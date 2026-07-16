package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server          ServerConfig
	Database        DatabaseConfig
	Redis           RedisConfig
	JWTSecret       string
	JWTRefreshSecret string
	AccessExpiry    int64
	RefreshExpiry   int64
	RefreshExpiryLong int64
	AESKey          string
	FrontendURL     string
	SMS             SMSConfig
	Log             LogConfig
}

type ServerConfig struct {
	Port string
	Mode string
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

type SMSConfig struct {
	Provider string
	MockMode bool
}

type LogConfig struct {
	Level string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Mode: getEnv("SERVER_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "sahiuser"),
			Password: getEnv("DB_PASSWORD", "sahipass"),
			Name:     getEnv("DB_NAME", "sahintoplusms"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		JWTSecret:        getEnv("JWT_SECRET", "sahintoplus-jwt-secret-key-2024"),
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET", "sahintoplus-jwt-refresh-secret-key-2024"),
		AccessExpiry:     getEnvInt64("JWT_ACCESS_EXPIRY", 15),
		RefreshExpiry:    getEnvInt64("JWT_REFRESH_EXPIRY", 7*24*60),
		RefreshExpiryLong: getEnvInt64("JWT_REFRESH_EXPIRY_LONG", 30*24*60),
		AESKey:           getEnv("AES_KEY", "sahintoplus-aes-32byte-key!!!!!!"),
		FrontendURL:      getEnv("FRONTEND_URL", "http://localhost:3000"),
		SMS: SMSConfig{
			Provider: getEnv("SMS_PROVIDER", "mock"),
			MockMode: getEnvBool("SMS_MOCK_MODE", true),
		},
		Log: LogConfig{
			Level: getEnv("LOG_LEVEL", "info"),
		},
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.ParseInt(value, 10, 64); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		if b, err := strconv.ParseBool(value); err == nil {
			return b
		}
	}
	return fallback
}

func (c *Config) GetAccessExpiryDuration() time.Duration {
	return time.Duration(c.AccessExpiry) * time.Minute
}

func (c *Config) GetRefreshExpiryDuration() time.Duration {
	return time.Duration(c.RefreshExpiry) * time.Minute
}
