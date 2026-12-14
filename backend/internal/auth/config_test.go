package auth

import (
	"encoding/base64"
	"strings"
	"testing"
)

func setValidAuthEnv(t *testing.T) {
	t.Helper()
	t.Setenv("GOOGLE_CLIENT_ID", "client-id")
	t.Setenv("GOOGLE_CLIENT_SECRET", "client-secret")
	t.Setenv("GOOGLE_REDIRECT_URL", "http://localhost:8080/api/v1/auth/google/callback")
	t.Setenv("FRONTEND_URL", "http://localhost:5173/")
	t.Setenv("OAUTH_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	t.Setenv("COOKIE_SECURE", "")
}

func TestLoadConfigFromEnv(t *testing.T) {
	setValidAuthEnv(t)

	cfg, err := LoadConfigFromEnv()
	if err != nil {
		t.Fatalf("LoadConfigFromEnv() error = %v", err)
	}
	if cfg.FrontendURL != "http://localhost:5173" {
		t.Errorf("FrontendURL = %q, trailing slash must be trimmed", cfg.FrontendURL)
	}
	if !cfg.CookieSecure {
		t.Error("CookieSecure must default to true")
	}
}

func TestLoadConfigFromEnvErrors(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{"missing client id", "GOOGLE_CLIENT_ID", ""},
		{"missing client secret", "GOOGLE_CLIENT_SECRET", ""},
		{"relative redirect url", "GOOGLE_REDIRECT_URL", "/callback"},
		{"missing frontend url", "FRONTEND_URL", ""},
		{"short encryption key", "OAUTH_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString(make([]byte, 16))},
		{"non base64 encryption key", "OAUTH_ENCRYPTION_KEY", "not base64!"},
		{"invalid cookie secure", "COOKIE_SECURE", "maybe"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidAuthEnv(t)
			t.Setenv(tt.key, tt.value)

			_, err := LoadConfigFromEnv()
			if err == nil {
				t.Fatal("LoadConfigFromEnv() error = nil")
			}
			if strings.Contains(err.Error(), "client-secret") {
				t.Error("error must not contain secret values")
			}
		})
	}
}
