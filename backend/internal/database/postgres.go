package database

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Config はPostgreSQLへの接続設定を保持する。
type Config struct {
	// URL は接続文字列（DATABASE_URL）。指定した場合は他の接続項目より優先する。
	// マネージドDB（Neon・Supabaseなど）ではsslmode=requireなどを含めて指定する。
	URL string

	// SSLMode はURLを指定しない場合のsslmode（既定: disable）。
	SSLMode string

	Host     string
	Port     string
	User     string
	Password string
	Database string

	MaxConns int32
	MinConns int32
}

// Validate は接続設定を検証する。
func (c Config) Validate() error {
	if c.URL != "" {
		if c.MaxConns <= 0 {
			return fmt.Errorf("max connections must be greater than 0")
		}
		if c.MinConns < 0 || c.MinConns > c.MaxConns {
			return fmt.Errorf("min connections must be between 0 and max connections")
		}
		return nil
	}
	if c.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if c.Port == "" {
		return fmt.Errorf("database port is required")
	}
	port, err := strconv.Atoi(c.Port)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("database port must be a numeric value between 1 and 65535")
	}
	if c.User == "" {
		return fmt.Errorf("database user is required")
	}
	if c.Database == "" {
		return fmt.Errorf("database name is required")
	}
	if c.MaxConns <= 0 {
		return fmt.Errorf("max connections must be greater than 0")
	}
	if c.MinConns < 0 || c.MinConns > c.MaxConns {
		return fmt.Errorf("min connections must be between 0 and max connections")
	}

	return nil
}

func connectionURL(cfg Config) *url.URL {
	return &url.URL{
		Scheme:   "postgres",
		Host:     net.JoinHostPort(cfg.Host, cfg.Port),
		User:     url.UserPassword(cfg.User, cfg.Password),
		Path:     "/" + cfg.Database,
		RawQuery: "sslmode=" + sslMode(cfg.SSLMode),
	}
}

// NewPool はPostgreSQLのコネクションプールを生成する。
func NewPool(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid database config: %w", err)
	}

	// 接続文字列を安全に構築する。
	dsn := cfg.URL
	if dsn == "" {
		dsn = connectionURL(cfg).String()
	}
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.ConnConfig.ConnectTimeout = 5 * time.Second

	// コネクションプールを生成する。
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}

	// DBへの接続を確認する。
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}

func sslMode(mode string) string {
	if mode == "" {
		return "disable"
	}
	return mode
}
