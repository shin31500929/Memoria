package album

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shin31500929/Memoria/backend/internal/registration"
)

const guestSelect = `
	SELECT g.id::text, g.name, COALESCE(av.display_name, v.username, ''),
	       (SELECT MAX(i.expires_at) FROM album_invitations i
	        WHERE i.guest_id = g.id AND i.revoked_at IS NULL AND i.expires_at > $2),
	       g.created_at
	FROM album_guests g LEFT JOIN viewers v ON v.id = g.viewer_id
	LEFT JOIN album_viewers av ON av.album_id = g.album_id AND av.viewer_id = g.viewer_id`

func scanGuest(row pgx.Row) (Guest, error) {
	var g Guest
	err := row.Scan(&g.ID, &g.Name, &g.JoinedUsername, &g.CodeExpiresAt, &g.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Guest{}, ErrNotFound
	}
	if err != nil {
		return Guest{}, fmt.Errorf("failed to scan guest: %w", err)
	}
	return g, nil
}

func (s *Service) getGuest(ctx context.Context, q queryer, albumID, guestID string) (Guest, error) {
	return scanGuest(q.QueryRow(ctx, guestSelect+` WHERE g.id = $1 AND g.album_id = $3`, guestID, s.now(), albumID))
}

// Guests はゲストの一覧を返す（ホストのみ）。
func (s *Service) Guests(ctx context.Context, albumID, viewerID string) ([]Guest, error) {
	if err := requireHost(ctx, s.pool, albumID, viewerID, false); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, guestSelect+` WHERE g.album_id = $1 ORDER BY g.created_at, g.id`, albumID, s.now())
	if err != nil {
		return nil, fmt.Errorf("failed to list guests: %w", err)
	}
	defer rows.Close()
	list := []Guest{}
	for rows.Next() {
		g, err := scanGuest(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, g)
	}
	return list, rows.Err()
}

// CreateGuest はゲストを登録する（ホストのみ）。
func (s *Service) CreateGuest(ctx context.Context, albumID, viewerID string, in GuestInput) (Guest, error) {
	in, err := in.clean()
	if err != nil {
		return Guest{}, err
	}
	var created Guest
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM album_guests WHERE album_id = $1`, albumID).Scan(&count); err != nil {
			return fmt.Errorf("failed to count guests: %w", err)
		}
		if count >= MaxGuestsPerAlbum {
			return ErrLimitExceeded
		}
		var id string
		if err := tx.QueryRow(ctx, `
			INSERT INTO album_guests (album_id, name) VALUES ($1, $2) RETURNING id::text`, albumID, in.Name,
		).Scan(&id); err != nil {
			return fmt.Errorf("failed to create guest: %w", err)
		}
		created, err = s.getGuest(ctx, tx, albumID, id)
		return err
	})
	return created, err
}

// UpdateGuest はゲストの名前を変更する（ホストのみ）。宛先にしているメッセージの宛名も変わる。
func (s *Service) UpdateGuest(ctx context.Context, albumID, viewerID, guestID string, in GuestInput) (Guest, error) {
	if !validID(guestID) {
		return Guest{}, ErrNotFound
	}
	in, err := in.clean()
	if err != nil {
		return Guest{}, err
	}
	var updated Guest
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE album_guests SET name = $3 WHERE id = $1 AND album_id = $2`, guestID, albumID, in.Name)
		if err != nil {
			return fmt.Errorf("failed to update guest: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		// 宛名のスナップショットも合わせる（表示はゲストの名前を優先する）。
		if _, err := tx.Exec(ctx, `
			UPDATE messages SET recipient_name = $2, updated_at = now() WHERE guest_id = $1`, guestID, in.Name); err != nil {
			return fmt.Errorf("failed to update recipient names: %w", err)
		}
		updated, err = s.getGuest(ctx, tx, albumID, guestID)
		return err
	})
	return updated, err
}

// DeleteGuest はゲストを削除する（ホストのみ）。メッセージの宛先になっている場合はErrGuestInUse。
// ゲストとして参加していたユーザーはプロジェクトから外れる。
func (s *Service) DeleteGuest(ctx context.Context, albumID, viewerID, guestID string) error {
	if !validID(guestID) {
		return ErrNotFound
	}
	return s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		var linked *string
		err := tx.QueryRow(ctx, `
			SELECT viewer_id::text FROM album_guests WHERE id = $1 AND album_id = $2 FOR UPDATE`, guestID, albumID,
		).Scan(&linked)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("failed to find guest: %w", err)
		}
		var used bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM messages WHERE guest_id = $1)`, guestID).Scan(&used); err != nil {
			return fmt.Errorf("failed to check messages: %w", err)
		}
		if used {
			return ErrGuestInUse
		}
		if linked != nil {
			if _, err := tx.Exec(ctx, `
				DELETE FROM album_viewers WHERE album_id = $1 AND viewer_id = $2 AND role = 'guest'`, albumID, *linked); err != nil {
				return fmt.Errorf("failed to remove guest member: %w", err)
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM album_guests WHERE id = $1`, guestID); err != nil {
			return fmt.Errorf("failed to delete guest: %w", err)
		}
		return nil
	})
}

// GuestCode は発行したゲスト用の招待コード。
type GuestCode struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// IssueGuestInvitation はゲスト用の招待コードを発行する（ホストのみ）。
// 以前に発行したそのゲストのコードは無効になる。平文のコードはこの戻り値でのみ返す。
func (s *Service) IssueGuestInvitation(ctx context.Context, albumID, viewerID, guestID string, ttl time.Duration) (GuestCode, error) {
	if !validID(guestID) {
		return GuestCode{}, ErrNotFound
	}
	if ttl <= 0 {
		ttl = MaxInvitationTTL
	}
	if ttl > MaxInvitationTTL {
		return GuestCode{}, &ValidationError{Field: "expiresInDays", Message: "有効期限は30日以内で指定してください"}
	}
	var issued GuestCode
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM album_guests WHERE id = $1 AND album_id = $2)`, guestID, albumID,
		).Scan(&exists); err != nil {
			return fmt.Errorf("failed to find guest: %w", err)
		}
		if !exists {
			return ErrNotFound
		}
		now := s.now()
		if _, err := tx.Exec(ctx, `
			UPDATE album_invitations SET revoked_at = $2
			WHERE guest_id = $1 AND revoked_at IS NULL`, guestID, now); err != nil {
			return fmt.Errorf("failed to revoke guest invitations: %w", err)
		}
		code, err := registration.GenerateInvitationCode()
		if err != nil {
			return fmt.Errorf("failed to generate invitation code: %w", err)
		}
		issued.Code = code
		return tx.QueryRow(ctx, `
			INSERT INTO album_invitations (album_id, code_hash, expires_at, created_by, guest_id)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING expires_at`,
			albumID, registration.HashInvitationCode(s.invitationSecret, code), now.Add(ttl), viewerID, guestID,
		).Scan(&issued.ExpiresAt)
	})
	return issued, err
}
