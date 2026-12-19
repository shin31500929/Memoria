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
