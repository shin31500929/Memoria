package database

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestConnectionURLDisablesTLSForLocalDevelopment(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     "5433",
		User:     "memoria",
		Password: "password",
		Database: "memoria",
	}

	connURL := connectionURL(cfg)
	if mode := connURL.Query().Get("sslmode"); mode != "disable" {
		t.Fatalf("sslmode = %q, want disable", mode)
	}

	poolConfig, err := pgxpool.ParseConfig(connURL.String())
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}
	if poolConfig.ConnConfig.TLSConfig != nil {
		t.Fatal("TLSConfig is not nil")
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: Config{
				Host:     "localhost",
				Port:     "5433",
				User:     "memoria",
				Password: "password",
				Database: "memoria",
				MaxConns: 10,
				MinConns: 2,
			},
			wantErr: false,
		},
		{
			name: "missing host",
			config: Config{
				Port:     "5433",
				User:     "memoria",
				Database: "memoria",
				MaxConns: 10,
				MinConns: 2,
			},
			wantErr: true,
		},
		{
			name: "invalid max connections",
			config: Config{
				Host:     "localhost",
				Port:     "5433",
				User:     "memoria",
				Database: "memoria",
				MaxConns: 0,
				MinConns: 0,
			},
			wantErr: true,
		},
		{
			name: "min connections greater than max",
			config: Config{
				Host:     "localhost",
				Port:     "5433",
				User:     "memoria",
				Database: "memoria",
				MaxConns: 2,
				MinConns: 3,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfigValidatePort(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		User:     "memoria",
		Database: "memoria",
		MaxConns: 10,
		MinConns: 2,
	}

	for _, port := range []string{"1", "65535"} {
		t.Run("valid_"+port, func(t *testing.T) {
			cfg.Port = port
			if err := cfg.Validate(); err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
		})
	}

	for _, port := range []string{"abc", "-1", "0", "65536"} {
		t.Run("invalid_"+port, func(t *testing.T) {
			cfg.Port = port
			if err := cfg.Validate(); err == nil {
				t.Fatalf("Validate() error = nil, want invalid port error")
			}
		})
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "5433")
	t.Setenv("POSTGRES_USER", "memoria")
	t.Setenv("POSTGRES_PASSWORD", "password")
	t.Setenv("POSTGRES_DB", "memoria")
	t.Setenv("POSTGRES_MAX_CONNS", "10")
	t.Setenv("POSTGRES_MIN_CONNS", "2")

	cfg, err := LoadConfigFromEnv()
	if err != nil {
		t.Fatalf("LoadConfigFromEnv() error = %v", err)
	}

	if cfg.Host != "localhost" {
		t.Errorf("Host = %v, want localhost", cfg.Host)
	}

	if cfg.MaxConns != 10 {
		t.Errorf("MaxConns = %v, want 10", cfg.MaxConns)
	}

	if cfg.MinConns != 2 {
		t.Errorf("MinConns = %v, want 2", cfg.MinConns)
	}
}

func TestLoadConfigFromEnvRejectsInvalidPort(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "65536")
	t.Setenv("POSTGRES_USER", "memoria")
	t.Setenv("POSTGRES_PASSWORD", "password")
	t.Setenv("POSTGRES_DB", "memoria")

	if _, err := LoadConfigFromEnv(); err == nil {
		t.Fatal("LoadConfigFromEnv() error = nil, want invalid port error")
	}
}
