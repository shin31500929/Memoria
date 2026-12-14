package auth

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStoreのテストは実際のDBを使用する。
// MEMORIA_TEST_DATABASE_URL にマイグレーション済みのテスト用DBを指定した場合のみ実行する。
// テストはトランザクション外でデータを作成するため、専用のDBを使用すること。
func newTestPostgresStore(t *testing.T) (*PostgresStore, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("MEMORIA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MEMORIA_TEST_DATABASE_URL is not set")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	t.Cleanup(pool.Close)

	return NewPostgresStore(pool), pool
}

func TestPostgresStoreOAuthTransactionIsConsumedOnce(t *testing.T) {
	store, _ := newTestPostgresStore(t)
	ctx := context.Background()
	now := time.Now()

	state, _ := newRandomToken()
	tx := OAuthTransaction{
		Provider:              ProviderGoogle,
		StateHash:             hashToken(state),
		NonceHash:             hashToken("nonce"),
		CodeVerifierEncrypted: "encrypted",
		ExpiresAt:             now.Add(OAuthTransactionTTL),
	}
	if err := store.CreateOAuthTransaction(ctx, tx); err != nil {
		t.Fatal(err)
	}

	got, err := store.ConsumeOAuthTransaction(ctx, ProviderGoogle, tx.StateHash, now)
	if err != nil {
		t.Fatalf("first consume error = %v", err)
	}
	if got.NonceHash != tx.NonceHash || got.CodeVerifierEncrypted != tx.CodeVerifierEncrypted {
		t.Errorf("consumed transaction = %+v", got)
	}

	if _, err := store.ConsumeOAuthTransaction(ctx, ProviderGoogle, tx.StateHash, now); !errors.Is(err, ErrNotFound) {
		t.Errorf("second consume error = %v, want ErrNotFound", err)
	}
}

func TestPostgresStoreExpiredOAuthTransaction(t *testing.T) {
	store, _ := newTestPostgresStore(t)
	ctx := context.Background()
	now := time.Now()

	state, _ := newRandomToken()
	tx := OAuthTransaction{
		Provider:              ProviderGoogle,
		StateHash:             hashToken(state),
		NonceHash:             hashToken("nonce"),
		CodeVerifierEncrypted: "encrypted",
		ExpiresAt:             now.Add(-time.Second),
	}
	if err := store.CreateOAuthTransaction(ctx, tx); err != nil {
		t.Fatal(err)
	}

	if _, err := store.ConsumeOAuthTransaction(ctx, ProviderGoogle, tx.StateHash, now); !errors.Is(err, ErrNotFound) {
		t.Errorf("consume error = %v, want ErrNotFound", err)
	}
}

func TestPostgresStoreIdentityAndSessions(t *testing.T) {
	store, pool := newTestPostgresStore(t)
	ctx := context.Background()

	suffix, _ := newRandomToken()
	sub := "sub-" + suffix
	var viewerID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO viewers (username) VALUES ($1) RETURNING id::text`, "viewer-"+suffix[:20],
	).Scan(&viewerID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM viewers WHERE id = $1`, viewerID)
	})

	if _, err := store.FindViewerIDByIdentity(ctx, ProviderGoogle, sub); !errors.Is(err, ErrNotFound) {
		t.Fatalf("FindViewerIDByIdentity() before insert error = %v, want ErrNotFound", err)
	}

	if _, err := pool.Exec(ctx,
		`INSERT INTO auth_identities (viewer_id, provider, provider_user_id) VALUES ($1, $2, $3)`,
		viewerID, ProviderGoogle, sub,
	); err != nil {
		t.Fatal(err)
	}

	got, err := store.FindViewerIDByIdentity(ctx, ProviderGoogle, sub)
	if err != nil || got != viewerID {
		t.Fatalf("FindViewerIDByIdentity() = %q, %v; want %q", got, err, viewerID)
	}

	refreshHash := hashToken("refresh-" + suffix)
	if err := store.CreateRefreshToken(ctx, RefreshToken{
		ViewerID: viewerID, TokenHash: refreshHash, ExpiresAt: time.Now().Add(RefreshTokenTTL),
	}); err != nil {
		t.Fatalf("CreateRefreshToken() error = %v", err)
	}
	var familyID string
	if err := pool.QueryRow(ctx,
		`SELECT family_id::text FROM refresh_tokens WHERE token_hash = $1`, refreshHash,
	).Scan(&familyID); err != nil || familyID == "" {
		t.Fatalf("refresh token family_id = %q, %v", familyID, err)
	}

	registrationHash := hashToken("registration-" + suffix)
	if err := store.CreateRegistrationSession(ctx, RegistrationSession{
		TokenHash: registrationHash, Provider: ProviderGoogle, ProviderUserID: "new-" + sub,
		ExpiresAt: time.Now().Add(RegistrationSessionTTL),
	}); err != nil {
		t.Fatalf("CreateRegistrationSession() error = %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM registration_sessions WHERE token_hash = $1`, registrationHash)
	})
}
