// invitation はプロジェクトの招待コードを運営側で発行するコマンド（通常はホストが画面から発行する）。
//
// 使い方:
//
//	go run ./cmd/invitation -album <albums.id> [-ttl 720h]
//
// 発行した招待コードは平文で一度だけ表示される。DBにはハッシュのみを保存する。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	"github.com/shin31500929/Memoria/backend/internal/database"
	"github.com/shin31500929/Memoria/backend/internal/registration"
)

func main() {
	albumID := flag.String("album", "", "招待先プロジェクトのID（albums.id）")
	ttl := flag.Duration("ttl", 30*24*time.Hour, "招待コードの有効期間（例: 72h）")
	flag.Parse()

	if err := run(*albumID, *ttl); err != nil {
		log.Fatal(err)
	}
}

func run(albumID string, ttl time.Duration) error {
	if albumID == "" {
		return errors.New("-album is required")
	}
	if ttl <= 0 {
		return errors.New("-ttl must be positive")
	}

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to load .env: %w", err)
	}

	secret, err := registration.LoadInvitationSecretFromEnv()
	if err != nil {
		return err
	}

	cfg, err := database.LoadConfigFromEnv()
	if err != nil {
		return fmt.Errorf("failed to load database config: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer pool.Close()

	var albumTitle string
	err = pool.QueryRow(ctx, `SELECT title FROM albums WHERE id::text = $1`, albumID).
		Scan(&albumTitle)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("album %q not found", albumID)
	}
	if err != nil {
		return fmt.Errorf("failed to find album: %w", err)
	}

	code, err := registration.GenerateInvitationCode()
	if err != nil {
		return fmt.Errorf("failed to generate invitation code: %w", err)
	}
	normalized, err := registration.NormalizeInvitationCode(code)
	if err != nil {
		return fmt.Errorf("generated invalid invitation code: %w", err)
	}

	expiresAt := time.Now().Add(ttl)
	if _, err := pool.Exec(ctx, `
		INSERT INTO album_invitations (album_id, code_hash, expires_at)
		VALUES ($1, $2, $3)`,
		albumID, registration.HashInvitationCode(secret, normalized), expiresAt,
	); err != nil {
		return fmt.Errorf("failed to create invitation: %w", err)
	}

	fmt.Printf("アルバム: %s\n招待コード: %s\n有効期限: %s\n", albumTitle, code, expiresAt.Format(time.RFC3339))
	fmt.Println("※招待コードはこの画面でのみ表示されます。")
	return nil
}
