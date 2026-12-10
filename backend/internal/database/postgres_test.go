package database

import "testing"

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
