package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore はPostgreSQLを使用したStoreの実装。
type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) CreateOAuthTransaction(ctx context.Context, tx OAuthTransaction) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO oauth_transactions
			(provider, state_hash, nonce_hash, code_verifier_encrypted, expires_at)
		VALUES ($1, $2, $3, $4, $5)`,
		tx.Provider, tx.StateHash, tx.NonceHash, tx.CodeVerifierEncrypted, tx.ExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create oauth transaction: %w", err)
	}
	return nil
}

func (s *PostgresStore) ConsumeOAuthTransaction(ctx context.Context, provider, stateHash string, now time.Time) (OAuthTransaction, error) {
	// 1つのUPDATE文で検索と使用済み更新を行い、stateの再利用を防ぐ。
	tx := OAuthTransaction{Provider: provider, StateHash: stateHash}
	err := s.pool.QueryRow(ctx, `
		UPDATE oauth_transactions
		SET consumed_at = $3
		WHERE provider = $1
		  AND state_hash = $2
		  AND consumed_at IS NULL
		  AND expires_at > $3
		RETURNING nonce_hash, code_verifier_encrypted, expires_at`,
		provider, stateHash, now,
	).Scan(&tx.NonceHash, &tx.CodeVerifierEncrypted, &tx.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return OAuthTransaction{}, ErrNotFound
	}
	if err != nil {
		return OAuthTransaction{}, fmt.Errorf("failed to consume oauth transaction: %w", err)
	}
	return tx, nil
}

func (s *PostgresStore) FindViewerIDByIdentity(ctx context.Context, provider, providerUserID string) (string, error) {
	var viewerID string
	err := s.pool.QueryRow(ctx, `
		SELECT viewer_id::text
		FROM auth_identities
		WHERE provider = $1 AND provider_user_id = $2`,
		provider, providerUserID,
	).Scan(&viewerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("failed to find auth identity: %w", err)
	}
	return viewerID, nil
}

func (s *PostgresStore) CreateRegistrationSession(ctx context.Context, rs RegistrationSession) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO registration_sessions
			(token_hash, provider, provider_user_id, expires_at)
		VALUES ($1, $2, $3, $4)`,
		rs.TokenHash, rs.Provider, rs.ProviderUserID, rs.ExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create registration session: %w", err)
	}
	return nil
}

func (s *PostgresStore) CreateRefreshToken(ctx context.Context, t RefreshToken) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO refresh_tokens
			(viewer_id, token_hash, family_id, expires_at)
		VALUES ($1, $2, gen_random_uuid(), $3)`,
		t.ViewerID, t.TokenHash, t.ExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create refresh token: %w", err)
	}
	return nil
}

// RotateRefreshToken はRefresh Tokenをローテーションする。
func (s *PostgresStore) RotateRefreshToken(ctx context.Context, p RotateParams) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var (
		id, viewerID, familyID string
		expiresAt              time.Time
		revokedAt, rotatedAt   *time.Time
	)
	err = tx.QueryRow(ctx, `
		SELECT id::text, viewer_id::text, family_id::text, expires_at, revoked_at, rotated_at
		FROM refresh_tokens
		WHERE token_hash = $1
		FOR UPDATE`,
		p.OldTokenHash,
	).Scan(&id, &viewerID, &familyID, &expiresAt, &revokedAt, &rotatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrInvalidRefreshToken
	}
	if err != nil {
		return "", fmt.Errorf("failed to find refresh token: %w", err)
	}

	if revokedAt != nil {
		// 直前のローテーションと競合しただけの場合はファミリーを失効させない。
		if rotatedAt != nil && p.Now.Sub(*rotatedAt) < p.RaceWindow {
			return "", ErrRefreshRaced
		}
		if rotatedAt != nil {
			// ローテーション済みのトークンの再利用。ファミリー全体を失効させる。
			if _, err := tx.Exec(ctx, `
				UPDATE refresh_tokens SET revoked_at = $2
				WHERE family_id = $1 AND revoked_at IS NULL`,
				familyID, p.Now,
			); err != nil {
				return "", fmt.Errorf("failed to revoke refresh token family: %w", err)
			}
			if err := tx.Commit(ctx); err != nil {
				return "", fmt.Errorf("failed to commit: %w", err)
			}
			return "", ErrRefreshTokenReused
		}
		return "", ErrInvalidRefreshToken
	}
	if !expiresAt.After(p.Now) {
		return "", ErrInvalidRefreshToken
	}

	if _, err := tx.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = $2, rotated_at = $2 WHERE id = $1`,
		id, p.Now,
	); err != nil {
		return "", fmt.Errorf("failed to rotate refresh token: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO refresh_tokens (viewer_id, token_hash, family_id, expires_at)
		VALUES ($1, $2, $3, $4)`,
		viewerID, p.NewTokenHash, familyID, p.NewExpiresAt,
	); err != nil {
		return "", fmt.Errorf("failed to create refresh token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("failed to commit: %w", err)
	}
	return viewerID, nil
}

// RevokeRefreshToken はRefresh Tokenのファミリーを失効させる。
func (s *PostgresStore) RevokeRefreshToken(ctx context.Context, tokenHash string, now time.Time) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = $2
		WHERE family_id = (SELECT family_id FROM refresh_tokens WHERE token_hash = $1)
		  AND revoked_at IS NULL`,
		tokenHash, now,
	)
	if err != nil {
		return fmt.Errorf("failed to revoke refresh token: %w", err)
	}
	return nil
}

// FindViewer はViewerを取得する。
func (s *PostgresStore) FindViewer(ctx context.Context, viewerID string) (Viewer, error) {
	var v Viewer
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, username FROM viewers WHERE id = $1`,
		viewerID,
	).Scan(&v.ID, &v.Username)
	if errors.Is(err, pgx.ErrNoRows) {
		return Viewer{}, ErrNotFound
	}
	if err != nil {
		return Viewer{}, fmt.Errorf("failed to find viewer: %w", err)
	}
	return v, nil
}
