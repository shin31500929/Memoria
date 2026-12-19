package album

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shin31500929/Memoria/backend/internal/registration"
)

// ErrUsernameTaken は同じユーザー名（大文字・小文字を区別しない）がすでに使われていること。
var ErrUsernameTaken = errors.New("album: username already taken")

// UpdateUsername はアカウントのユーザー名を変更する。
func (s *Service) UpdateUsername(ctx context.Context, viewerID, username string) (Person, error) {
	if !validID(viewerID) {
		return Person{}, ErrNotFound
	}
	username = strings.TrimSpace(username)
	if err := registration.ValidateUsername(username); err != nil {
		return Person{}, &ValidationError{Field: "username", Message: "ユーザー名は1〜30文字で入力してください"}
	}
	p := Person{ID: viewerID}
	err := s.pool.QueryRow(ctx, `
		UPDATE viewers SET username = $2, updated_at = now() WHERE id = $1 RETURNING username`,
		viewerID, username,
	).Scan(&p.Username)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Person{}, ErrUsernameTaken
	}
	if err != nil {
		return Person{}, fmt.Errorf("failed to update username: %w", err)
	}
	return p, nil
}

// UpdateDisplayName はこのプロジェクトでの自分の表示名を変更する。空にするとアカウントのユーザー名を表示する。
func (s *Service) UpdateDisplayName(ctx context.Context, albumID, viewerID, displayName string) (Album, error) {
	name, err := cleanText("displayName", displayName, false, MaxNameLength, false)
	if err != nil {
		return Album{}, err
	}
	if _, err := role(ctx, s.pool, albumID, viewerID, false); err != nil {
		return Album{}, err
	}
	var value *string
	if name != "" {
		value = &name
	}
	if _, err := s.pool.Exec(ctx, `
		UPDATE album_viewers SET display_name = $3 WHERE album_id = $1 AND viewer_id = $2`,
		albumID, viewerID, value); err != nil {
		return Album{}, fmt.Errorf("failed to update display name: %w", err)
	}
	return s.getAlbum(ctx, s.pool, albumID, viewerID)
}
