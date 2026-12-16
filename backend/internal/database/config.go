package database

import (
	"fmt"
	"os"
	"strconv"
)

// LoadConfigFromEnv は環境変数からDB接続設定を読み込む。
func LoadConfigFromEnv() (Config, error) {
	maxConns, err := strconv.ParseInt(getEnv("POSTGRES_MAX_CONNS", "10"), 10, 32)
	if err != nil {
		return Config{}, fmt.Errorf("invalid POSTGRES_MAX_CONNS: %w", err)
	}

	minConns, err := strconv.ParseInt(getEnv("POSTGRES_MIN_CONNS", "2"), 10, 32)
	if err != nil {
		return Config{}, fmt.Errorf("invalid POSTGRES_MIN_CONNS: %w", err)
	}

	cfg := Config{
		URL:      os.Getenv("DATABASE_URL"),
		SSLMode:  os.Getenv("POSTGRES_SSLMODE"),
		Host:     getEnv("POSTGRES_HOST", "localhost"),
		Port:     getEnv("POSTGRES_PORT", "5433"),
		User:     os.Getenv("POSTGRES_USER"),
		Password: os.Getenv("POSTGRES_PASSWORD"),
		Database: os.Getenv("POSTGRES_DB"),
		MaxConns: int32(maxConns),
		MinConns: int32(minConns),
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid database configuration: %w", err)
	}

	return cfg, nil
}

// getEnv は環境変数が存在しない場合にデフォルト値を返す。
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	return value
}
