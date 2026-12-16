package database

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // pgx5:// ドライバー
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// Migrate は埋め込みのマイグレーションを最新まで適用する。
// golang-migrateのschema_migrationsテーブルで適用状況を管理するため、CLIでの適用とも互換がある。
func Migrate(cfg Config, migrations fs.FS) error {
	src, err := iofs.New(migrations, ".")
	if err != nil {
		return fmt.Errorf("failed to load migrations: %w", err)
	}
	dsn := cfg.URL
	if dsn == "" {
		dsn = connectionURL(cfg).String()
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return errors.New("invalid database url")
	}
	if strings.HasPrefix(u.Scheme, "postgres") {
		u.Scheme = "pgx5"
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, u.String())
	if err != nil {
		return fmt.Errorf("failed to initialize migrations: %w", err)
	}
	defer func() { _, _ = m.Close() }()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}
	return nil
}
