package auth

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Config はGoogle OAuth認証に必要な設定。
type Config struct {
	GoogleClientID     string
	GoogleClientSecret string
	// GoogleRedirectURL はGoogleに登録したCallback URL。
	// 例: http://localhost:8080/api/v1/auth/google/callback
	GoogleRedirectURL string
	// FrontendURL は認証完了後にリダイレクトするフロントエンドのURL。
	FrontendURL string
	// EncryptionKey はcode_verifierの暗号化に使用するAES-256の鍵（32バイト）。
	EncryptionKey []byte
	// CookieSecure はCookieにSecure属性を付与するかどうか。
	CookieSecure bool
}

// LoadConfigFromEnv は環境変数から認証設定を読み込む。
func LoadConfigFromEnv() (Config, error) {
	cookieSecure := true
	if v := os.Getenv("COOKIE_SECURE"); v != "" {
		parsed, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("invalid COOKIE_SECURE: %w", err)
		}
		cookieSecure = parsed
	}

	var key []byte
	if v := os.Getenv("OAUTH_ENCRYPTION_KEY"); v != "" {
		decoded, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			return Config{}, errors.New("invalid OAUTH_ENCRYPTION_KEY: must be base64 encoded")
		}
		key = decoded
	}

	cfg := Config{
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
		FrontendURL:        strings.TrimRight(os.Getenv("FRONTEND_URL"), "/"),
		EncryptionKey:      key,
		CookieSecure:       cookieSecure,
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid auth configuration: %w", err)
	}

	return cfg, nil
}

// Validate は設定値を検証する。秘密情報の値はエラーメッセージに含めない。
func (c Config) Validate() error {
	if c.GoogleClientID == "" {
		return errors.New("GOOGLE_CLIENT_ID is required")
	}
	if c.GoogleClientSecret == "" {
		return errors.New("GOOGLE_CLIENT_SECRET is required")
	}
	if err := validateAbsoluteURL(c.GoogleRedirectURL); err != nil {
		return fmt.Errorf("GOOGLE_REDIRECT_URL %w", err)
	}
	if err := validateAbsoluteURL(c.FrontendURL); err != nil {
		return fmt.Errorf("FRONTEND_URL %w", err)
	}
	if len(c.EncryptionKey) != 32 {
		return errors.New("OAUTH_ENCRYPTION_KEY must be 32 bytes (base64 encoded)")
	}
	return nil
}

func validateAbsoluteURL(raw string) error {
	if raw == "" {
		return errors.New("is required")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("must be an absolute http(s) URL")
	}
	return nil
}
