package registration

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	pgUniqueViolation = "23505"
	pgCheckViolation  = "23514"

	constraintUsernameUnique         = "viewers_username_lower_uidx"
	constraintIdentityProviderUnique = "auth_identities_provider_user_id_key"
	constraintIdentityViewerUnique   = "auth_identities_viewer_provider_key"
)

// PostgresStore はPostgreSQLを使用したStoreの実装。
type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

type queryer interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (s *PostgresStore) FindSession(ctx context.Context, tokenHash string) (Session, error) {
	return findSession(ctx, s.pool, tokenHash, "")
}

func (s *PostgresStore) FindInvitation(ctx context.Context, codeHash string) (Invitation, error) {
	return findInvitation(ctx, s.pool, codeHash, "")
}

func findSession(ctx context.Context, q queryer, tokenHash, lock string) (Session, error) {
	var session Session
	err := q.QueryRow(ctx, `
		SELECT provider, provider_user_id, expires_at, used_at
		FROM registration_sessions
		WHERE token_hash = $1 `+lock,
		tokenHash,
	).Scan(&session.Provider, &session.ProviderUserID, &session.ExpiresAt, &session.UsedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrSessionNotFound
	}
	if err != nil {
		return Session{}, fmt.Errorf("failed to find registration session: %w", err)
	}
	return session, nil
}

// findInvitation はビュワー用の招待コードを探す。
// 登録と同時の参加はビュワーとしてしか行えないため、ホスト用・ゲスト用のコードは対象にしない
// （登録後に POST /albums/join で参加する）。
func findInvitation(ctx context.Context, q queryer, codeHash, lock string) (Invitation, error) {
	var inv Invitation
	err := q.QueryRow(ctx, `
		SELECT a.id::text, a.title, i.expires_at, i.revoked_at
		FROM album_invitations i
		JOIN albums a ON a.id = i.album_id
		WHERE i.code_hash = $1 AND i.role = 'viewer' AND i.guest_id IS NULL `+lock,
		codeHash,
	).Scan(&inv.Album.ID, &inv.Album.Title, &inv.ExpiresAt, &inv.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Invitation{}, ErrInvitationNotFound
	}
	if err != nil {
		return Invitation{}, fmt.Errorf("failed to find invitation: %w", err)
	}
	return inv, nil
}

func (s *PostgresStore) Complete(ctx context.Context, p CompleteParams) (CompleteResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return CompleteResult{}, fmt.Errorf("failed to begin transaction: %w", err)
	}
	// Commit済みの場合Rollbackは何もしない。
	defer func() { _ = tx.Rollback(ctx) }()

	// 1. 登録用セッションをロックして再検証する（同時に完了処理が走っても1回しか成功しない）。
	session, err := findSession(ctx, tx, p.SessionTokenHash, "FOR UPDATE")
	if err != nil {
		return CompleteResult{}, err
	}
	if err := CheckSession(session, p.Now); err != nil {
		return CompleteResult{}, err
	}

	// 2. 招待コードが指定された場合は再検証する。失効処理と競合しないよう共有ロックを取得する。
	var result CompleteResult
	if p.InvitationCodeHash != "" {
		invitation, err := findInvitation(ctx, tx, p.InvitationCodeHash, "FOR SHARE OF i")
		if err != nil {
			return CompleteResult{}, err
		}
		if err := CheckInvitation(invitation, p.Now); err != nil {
			return CompleteResult{}, err
		}
		album := invitation.Album
		result.Album = &album
	}

	// 3. Viewerを作成する。
	err = tx.QueryRow(ctx, `
		INSERT INTO viewers (username) VALUES ($1)
		RETURNING id::text, username`,
		p.Username,
	).Scan(&result.Viewer.ID, &result.Viewer.Username)
	if err != nil {
		return CompleteResult{}, mapConstraintError(err, "failed to create viewer")
	}

	// 4. AuthIdentityを作成する。
	if _, err := tx.Exec(ctx, `
		INSERT INTO auth_identities (viewer_id, provider, provider_user_id)
		VALUES ($1, $2, $3)`,
		result.Viewer.ID, session.Provider, session.ProviderUserID,
	); err != nil {
		return CompleteResult{}, mapConstraintError(err, "failed to create auth identity")
	}

	// 5. 招待コードが指定された場合はビュワーとしてAlbumViewerを作成する。
	if result.Album != nil {
		if _, err := tx.Exec(ctx, `
			INSERT INTO album_viewers (album_id, viewer_id, role) VALUES ($1, $2, 'viewer')`,
			result.Album.ID, result.Viewer.ID,
		); err != nil {
			return CompleteResult{}, fmt.Errorf("failed to create album viewer: %w", err)
		}
	}

	// 6. 登録用セッションを使用済みにする。
	if _, err := tx.Exec(ctx, `
		UPDATE registration_sessions SET used_at = $2 WHERE token_hash = $1`,
		p.SessionTokenHash, p.Now,
	); err != nil {
		return CompleteResult{}, fmt.Errorf("failed to mark registration session used: %w", err)
	}

	// 7. 通常ログインセッションのRefresh Tokenを保存する。
	if _, err := tx.Exec(ctx, `
		INSERT INTO refresh_tokens (viewer_id, token_hash, family_id, expires_at)
		VALUES ($1, $2, gen_random_uuid(), $3)`,
		result.Viewer.ID, p.RefreshTokenHash, p.RefreshTokenExpires,
	); err != nil {
		return CompleteResult{}, fmt.Errorf("failed to create refresh token: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return CompleteResult{}, fmt.Errorf("failed to commit registration: %w", err)
	}
	return result, nil
}

// mapConstraintError はDB制約違反を登録処理のエラーに変換する。
func mapConstraintError(err error, msg string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch {
		case pgErr.Code == pgUniqueViolation && pgErr.ConstraintName == constraintUsernameUnique:
			return ErrUsernameTaken
		case pgErr.Code == pgUniqueViolation &&
			(pgErr.ConstraintName == constraintIdentityProviderUnique || pgErr.ConstraintName == constraintIdentityViewerUnique):
			return ErrAlreadyRegistered
		case pgErr.Code == pgCheckViolation:
			return ErrInvalidUsername
		}
	}
	return fmt.Errorf("%s: %w", msg, err)
}
