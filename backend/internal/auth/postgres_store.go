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
