package registration

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shin31500929/Memoria/backend/internal/auth"
)

// PostgresStoreのテストは実際のDBを使用する。
// MEMORIA_TEST_DATABASE_URL にマイグレーション済みのテスト用DBを指定した場合のみ実行する。
func newTestPool(t *testing.T) *pgxpool.Pool {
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
	return pool
}

type fixture struct {
	pool        *pgxpool.Pool
	store       *PostgresStore
	albumID     string
	sessionHash string
	codeHash    string
	sub         string
	suffix      string
}

// newFixture はアルバム・招待コード・登録用セッションを作成する。
func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := newTestPool(t)
	ctx := context.Background()

	suffix, err := auth.NewRandomToken()
	if err != nil {
		t.Fatal(err)
	}
	suffix = suffix[:12]

	f := &fixture{
		pool:        pool,
		store:       NewPostgresStore(pool),
		sessionHash: auth.HashToken("session-" + suffix),
		codeHash:    HashInvitationCode(testSecret, "CODE"+suffix),
		sub:         "sub-" + suffix,
		suffix:      suffix,
	}

	if err := pool.QueryRow(ctx, `
		INSERT INTO albums (title, description) VALUES ('Our Memories', 'test' || $1)
		RETURNING id::text`, "album-"+suffix,
	).Scan(&f.albumID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = pool.Exec(ctx, `DELETE FROM viewers WHERE id IN (SELECT viewer_id FROM auth_identities WHERE provider_user_id = $1)`, f.sub)
		_, _ = pool.Exec(ctx, `DELETE FROM albums WHERE id = $1`, f.albumID)
		_, _ = pool.Exec(ctx, `DELETE FROM registration_sessions WHERE token_hash = $1`, f.sessionHash)
	})

	if _, err := pool.Exec(ctx, `
		INSERT INTO album_invitations (album_id, code_hash, expires_at) VALUES ($1, $2, $3)`,
		f.albumID, f.codeHash, time.Now().Add(time.Hour),
	); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO registration_sessions (token_hash, provider, provider_user_id, expires_at)
		VALUES ($1, 'google', $2, $3)`,
		f.sessionHash, f.sub, time.Now().Add(10*time.Minute),
	); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) params(username string) CompleteParams {
	token, _ := auth.NewRandomToken()
	return CompleteParams{
		SessionTokenHash:    f.sessionHash,
		InvitationCodeHash:  f.codeHash,
		Username:            username,
		RefreshTokenHash:    auth.HashToken(token),
		RefreshTokenExpires: time.Now().Add(auth.RefreshTokenTTL),
		Now:                 time.Now(),
	}
}

func (f *fixture) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// ホスト用・ゲスト用のコードを登録時に使うとビュワーになってしまうため、登録では受け付けない。
func TestPostgresStoreRejectsHostAndGuestCodes(t *testing.T) {
	for name, update := range map[string]string{
		"host": `UPDATE album_invitations SET role = 'host', name = 'host' WHERE code_hash = $1 AND album_id = $2`,
		"guest": `WITH g AS (INSERT INTO album_guests (album_id, name) VALUES ($2, 'guest') RETURNING id)
			UPDATE album_invitations SET guest_id = (SELECT id FROM g) WHERE code_hash = $1`,
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			ctx := context.Background()
			if _, err := f.pool.Exec(ctx, update, f.codeHash, f.albumID); err != nil {
				t.Fatal(err)
			}
			if _, err := f.store.FindInvitation(ctx, f.codeHash); !errors.Is(err, ErrInvitationNotFound) {
				t.Errorf("FindInvitation() error = %v", err)
			}
			if _, err := f.store.Complete(ctx, f.params("reject-"+name)); !errors.Is(err, ErrInvitationNotFound) {
				t.Errorf("Complete() error = %v", err)
			}
			if n := f.count(t, `SELECT COUNT(*) FROM album_viewers WHERE album_id = $1`, f.albumID); n != 0 {
				t.Errorf("album_viewers = %d, want 0", n)
			}
		})
	}
}

func TestPostgresStoreFindSessionAndInvitation(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	s, err := f.store.FindSession(ctx, f.sessionHash)
	if err != nil || s.ProviderUserID != f.sub || s.UsedAt != nil {
		t.Fatalf("FindSession() = %+v, %v", s, err)
	}
	if _, err := f.store.FindSession(ctx, "unknown"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("FindSession(unknown) error = %v", err)
	}

	inv, err := f.store.FindInvitation(ctx, f.codeHash)
	if err != nil || inv.Album.ID != f.albumID || inv.Album.Title != "Our Memories" {
		t.Fatalf("FindInvitation() = %+v, %v", inv, err)
	}
	if _, err := f.store.FindInvitation(ctx, "unknown"); !errors.Is(err, ErrInvitationNotFound) {
		t.Errorf("FindInvitation(unknown) error = %v", err)
	}
}

func TestPostgresStoreCompleteCreatesAllRecords(t *testing.T) {
	f := newFixture(t)
	p := f.params("user-" + f.suffix)

	result, err := f.store.Complete(context.Background(), p)
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if result.Viewer.Username != p.Username || result.Album.ID != f.albumID {
		t.Errorf("result = %+v", result)
	}

	if n := f.count(t, `SELECT count(*) FROM auth_identities WHERE viewer_id = $1 AND provider = 'google' AND provider_user_id = $2`, result.Viewer.ID, f.sub); n != 1 {
		t.Errorf("auth_identities = %d, want 1", n)
	}
	if n := f.count(t, `SELECT count(*) FROM album_viewers WHERE viewer_id = $1 AND album_id = $2`, result.Viewer.ID, f.albumID); n != 1 {
		t.Errorf("album_viewers = %d, want 1", n)
	}
	if n := f.count(t, `SELECT count(*) FROM refresh_tokens WHERE viewer_id = $1 AND token_hash = $2`, result.Viewer.ID, p.RefreshTokenHash); n != 1 {
		t.Errorf("refresh_tokens = %d, want 1", n)
	}
	if n := f.count(t, `SELECT count(*) FROM registration_sessions WHERE token_hash = $1 AND used_at IS NOT NULL`, f.sessionHash); n != 1 {
		t.Error("registration session must be marked used")
	}

	// 使用済みセッションは再利用できない。
	if _, err := f.store.Complete(context.Background(), f.params("other-"+f.suffix)); !errors.Is(err, ErrSessionUsed) {
		t.Errorf("second Complete() error = %v, want ErrSessionUsed", err)
	}
}

func TestPostgresStoreCompleteRejectsInvalidState(t *testing.T) {
	tests := []struct {
		name  string
		setup string
		want  error
	}{
		{"expired session", `UPDATE registration_sessions SET expires_at = now() - interval '1 second' WHERE token_hash = $1`, ErrSessionExpired},
		{"expired invitation", `UPDATE album_invitations SET expires_at = now() - interval '1 second' WHERE code_hash = $2`, ErrInvitationExpired},
		{"revoked invitation", `UPDATE album_invitations SET revoked_at = now() WHERE code_hash = $2`, ErrInvitationRevoked},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			if _, err := f.pool.Exec(context.Background(), tt.setup+` AND $1::text IS NOT NULL AND $2::text IS NOT NULL`, f.sessionHash, f.codeHash); err != nil {
				t.Fatal(err)
			}

			_, err := f.store.Complete(context.Background(), f.params("user-"+f.suffix))
			if !errors.Is(err, tt.want) {
				t.Fatalf("Complete() error = %v, want %v", err, tt.want)
			}
			if n := f.count(t, `SELECT count(*) FROM viewers WHERE username = $1`, "user-"+f.suffix); n != 0 {
				t.Error("viewer must not be created")
			}
		})
	}
}

func TestPostgresStoreCompleteUsernameTakenRollsBack(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	var existingID string
	if err := f.pool.QueryRow(ctx, `INSERT INTO viewers (username) VALUES ($1) RETURNING id::text`, "Taken-"+f.suffix).Scan(&existingID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = f.pool.Exec(context.Background(), `DELETE FROM viewers WHERE id = $1`, existingID) })

	// 大文字・小文字を区別せず重複を検出する。
	_, err := f.store.Complete(ctx, f.params("taken-"+f.suffix))
	if !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("Complete() error = %v, want ErrUsernameTaken", err)
	}

	// ロールバックされ、別のユーザー名で再試行できる。
	if n := f.count(t, `SELECT count(*) FROM registration_sessions WHERE token_hash = $1 AND used_at IS NULL`, f.sessionHash); n != 1 {
		t.Fatal("registration session must remain unused after rollback")
	}
	if _, err := f.store.Complete(ctx, f.params("fresh-"+f.suffix)); err != nil {
		t.Fatalf("retry Complete() error = %v", err)
	}
}

func TestPostgresStoreCompleteAlreadyRegistered(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	var viewerID string
	if err := f.pool.QueryRow(ctx, `INSERT INTO viewers (username) VALUES ($1) RETURNING id::text`, "existing-"+f.suffix).Scan(&viewerID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO auth_identities (viewer_id, provider, provider_user_id) VALUES ($1, 'google', $2)`, viewerID, f.sub); err != nil {
		t.Fatal(err)
	}

	_, err := f.store.Complete(ctx, f.params("user-"+f.suffix))
	if !errors.Is(err, ErrAlreadyRegistered) {
		t.Fatalf("Complete() error = %v, want ErrAlreadyRegistered", err)
	}
	if n := f.count(t, `SELECT count(*) FROM viewers WHERE username = $1`, "user-"+f.suffix); n != 0 {
		t.Error("viewer must be rolled back")
	}
}

func TestPostgresStoreCompleteConcurrentRequestsSucceedOnce(t *testing.T) {
	f := newFixture(t)

	const workers = 5
	var wg sync.WaitGroup
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = f.store.Complete(context.Background(), f.params("user-"+f.suffix+string(rune('a'+i))))
		}(i)
	}
	wg.Wait()

	success := 0
	for _, err := range errs {
		switch {
		case err == nil:
			success++
		case errors.Is(err, ErrSessionUsed):
		default:
			t.Errorf("unexpected error: %v", err)
		}
	}
	if success != 1 {
		t.Fatalf("successful completions = %d, want 1", success)
	}
	if n := f.count(t, `SELECT count(*) FROM auth_identities WHERE provider_user_id = $1`, f.sub); n != 1 {
		t.Errorf("auth_identities = %d, want 1", n)
	}
}

func TestPostgresStoreCompleteWithoutInvitation(t *testing.T) {
	f := newFixture(t)
	p := f.params("solo-" + f.suffix)
	p.InvitationCodeHash = ""

	result, err := f.store.Complete(context.Background(), p)
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if result.Album != nil {
		t.Errorf("album = %+v, want nil", result.Album)
	}
	if n := f.count(t, `SELECT count(*) FROM album_viewers WHERE viewer_id = $1`, result.Viewer.ID); n != 0 {
		t.Errorf("album_viewers = %d, want 0", n)
	}
}
