package album

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// ---- Memories ----

const memoryColumns = `id::text, sort_order, title, date, description, COALESCE(photo_key, ''), photo_caption, kind, COALESCE(layout, '')`

func (s *Service) listMemories(ctx context.Context, albumID string) ([]Memory, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+memoryColumns+`
		FROM memories WHERE album_id = $1 ORDER BY sort_order`, albumID)
	if err != nil {
		return nil, fmt.Errorf("failed to list memories: %w", err)
	}
	defer rows.Close()
	list := []Memory{}
	for rows.Next() {
		m, err := s.scanMemory(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list memories: %w", err)
	}
	return list, s.attachCollagePhotos(ctx, albumID, list)
}

// nextMemoryOrder は追加するページの並び順を返す。上限に達している場合はErrLimitExceeded。
func nextMemoryOrder(ctx context.Context, tx pgx.Tx, albumID string) (int, error) {
	var count, next int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(MAX(sort_order) + 1, 0) FROM memories WHERE album_id = $1`, albumID,
	).Scan(&count, &next); err != nil {
		return 0, fmt.Errorf("failed to count memories: %w", err)
	}
	if count >= MaxMemoriesPerAlbum {
		return 0, ErrLimitExceeded
	}
	return next, nil
}

func (s *Service) scanMemory(row pgx.Row) (Memory, error) {
	var (
		m    Memory
		date time.Time
	)
	if err := row.Scan(&m.ID, &m.SortOrder, &m.Title, &date, &m.Description, &m.photoKey, &m.PhotoCaption, &m.Kind, &m.Layout); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Memory{}, ErrNotFound
		}
		return Memory{}, fmt.Errorf("failed to scan memory: %w", err)
	}
	m.Date = date.Format(time.DateOnly)
	m.Photos = []CollagePhoto{}
	if m.photoKey != "" {
		m.PhotoURL = s.signer.URL(m.photoKey)
	}
	return m, nil
}

// CreateMemory は思い出のページを追加する（ホストのみ）。
func (s *Service) CreateMemory(ctx context.Context, albumID, viewerID string, in MemoryInput, photo Photo) (Memory, error) {
	in, err := in.clean()
	if err != nil {
		return Memory{}, err
	}
	// アップロード前に権限を確認し、権限のないユーザーの写真を保存しない。
	if err := requireHost(ctx, s.pool, albumID, viewerID, false); err != nil {
		return Memory{}, err
	}
	key, err := s.uploadPhoto(ctx, albumID, "memories", photo)
	if err != nil {
		return Memory{}, err
	}

	var created Memory
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		next, err := nextMemoryOrder(ctx, tx, albumID)
		if err != nil {
			return err
		}
		created, err = s.scanMemory(tx.QueryRow(ctx, `
			INSERT INTO memories (album_id, sort_order, title, date, description, photo_key, photo_caption)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING `+memoryColumns,
			albumID, next, in.Title, in.Date, in.Description, key, in.PhotoCaption))
		return err
	})
	if err != nil {
		s.discardPhoto(key)
		return Memory{}, err
	}
	return created, nil
}

// UpdateMemory は思い出のページを更新する（ホストのみ）。photoがnilの場合は写真を変更しない。
func (s *Service) UpdateMemory(ctx context.Context, albumID, viewerID, memoryID string, in MemoryInput, photo *Photo) (Memory, error) {
	if !validID(memoryID) {
		return Memory{}, ErrNotFound
	}
	in, err := in.clean()
	if err != nil {
		return Memory{}, err
	}
	if err := requireHost(ctx, s.pool, albumID, viewerID, false); err != nil {
		return Memory{}, err
	}
	var newKey string
	if photo != nil {
		if newKey, err = s.uploadPhoto(ctx, albumID, "memories", *photo); err != nil {
			return Memory{}, err
		}
	}

	var updated Memory
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		var oldKey string
		err := tx.QueryRow(ctx, `
			SELECT photo_key FROM memories WHERE id = $1 AND album_id = $2 AND kind = 'photo' FOR UPDATE`, memoryID, albumID,
		).Scan(&oldKey)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("failed to find memory: %w", err)
		}
		key := oldKey
		if newKey != "" {
			key = newKey
			if err := enqueueDeletion(ctx, tx, oldKey); err != nil {
				return err
			}
		}
		updated, err = s.scanMemory(tx.QueryRow(ctx, `
			UPDATE memories
			SET title = $3, date = $4, description = $5, photo_caption = $6, photo_key = $7, updated_at = now()
			WHERE id = $1 AND album_id = $2
			RETURNING `+memoryColumns,
			memoryID, albumID, in.Title, in.Date, in.Description, in.PhotoCaption, key))
		return err
	})
	if err != nil {
		if newKey != "" {
			s.discardPhoto(newKey)
		}
		return Memory{}, err
	}
	return updated, nil
}

// DeleteMemory は思い出のページ（コラージュを含む）を削除する（ホストのみ）。
func (s *Service) DeleteMemory(ctx context.Context, albumID, viewerID, memoryID string) error {
	if !validID(memoryID) {
		return ErrNotFound
	}
	return s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		keys, err := collectKeys(tx.Query(ctx, `
			SELECT photo_key FROM memories WHERE id = $1 AND album_id = $2 AND photo_key IS NOT NULL
			UNION
			SELECT p.photo_key FROM memory_photos p JOIN memories m ON m.id = p.memory_id
			WHERE m.id = $1 AND m.album_id = $2`, memoryID, albumID))
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM memories WHERE id = $1 AND album_id = $2`, memoryID, albumID)
		if err != nil {
			return fmt.Errorf("failed to delete memory: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return enqueueDeletion(ctx, tx, keys...)
	})
}

// reorder はtableの並び順をidsの順に更新する。idsは対象プロジェクトの全件と一致する必要がある。
func reorder(ctx context.Context, tx pgx.Tx, table, albumID string, ids []string) error {
	var total int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM `+table+` WHERE album_id = $1`, albumID).Scan(&total); err != nil {
		return fmt.Errorf("failed to count: %w", err)
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if !validID(id) || seen[id] {
			return ErrInvalidOrder
		}
		seen[id] = true
	}
	if len(ids) != total {
		return ErrInvalidOrder
	}
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS ALL DEFERRED`); err != nil {
		return fmt.Errorf("failed to defer constraints: %w", err)
	}
	for i, id := range ids {
		tag, err := tx.Exec(ctx, `UPDATE `+table+` SET sort_order = $3 WHERE id = $1 AND album_id = $2`, id, albumID, i)
		if err != nil {
			return fmt.Errorf("failed to reorder: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrInvalidOrder
		}
	}
	return nil
}

// ReorderMemories は思い出のページの並び順を更新する（ホストのみ）。
func (s *Service) ReorderMemories(ctx context.Context, albumID, viewerID string, ids []string) error {
	return s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		return reorder(ctx, tx, "memories", albumID, ids)
	})
}

// ---- Messages ----

const messageSelect = `
	SELECT m.id::text, m.sort_order, m.sender_name, COALESCE(g.name, m.recipient_name), m.guest_id::text,
	       m.content, m.signature
	FROM messages m LEFT JOIN album_guests g ON g.id = m.guest_id`

func scanMessage(row pgx.Row) (Message, error) {
	var m Message
	err := row.Scan(&m.ID, &m.SortOrder, &m.SenderName, &m.RecipientName, &m.GuestID, &m.Content, &m.Signature)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, ErrNotFound
	}
	if err != nil {
		return Message{}, fmt.Errorf("failed to scan message: %w", err)
	}
	return m, nil
}

// listMessages はメッセージの一覧を返す。ゲストには自分宛てと宛先なしのメッセージだけを返す。
func (s *Service) listMessages(ctx context.Context, albumID, viewerID string, r Role) ([]Message, error) {
	sql := messageSelect + ` WHERE m.album_id = $1`
	args := []any{albumID}
	if r == RoleGuest {
		sql += ` AND (m.guest_id IS NULL OR g.viewer_id = $2)`
		args = append(args, viewerID)
	}
	rows, err := s.pool.Query(ctx, sql+` ORDER BY m.sort_order`, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list messages: %w", err)
	}
	defer rows.Close()
	list := []Message{}
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

// resolveRecipient は宛先のゲストがこのプロジェクトのゲストであることを確認し、宛名を決める。
func resolveRecipient(ctx context.Context, tx pgx.Tx, albumID string, in MessageInput) (string, error) {
	if in.GuestID == nil {
		return in.RecipientName, nil
	}
	var name string
	err := tx.QueryRow(ctx, `
		SELECT name FROM album_guests WHERE id = $1 AND album_id = $2`, *in.GuestID, albumID,
	).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", &ValidationError{Field: "guestId", Message: "宛先のゲストが見つかりません"}
	}
	if err != nil {
		return "", fmt.Errorf("failed to find guest: %w", err)
	}
	return name, nil
}

func getMessage(ctx context.Context, tx pgx.Tx, albumID, messageID string) (Message, error) {
	return scanMessage(tx.QueryRow(ctx, messageSelect+` WHERE m.id = $1 AND m.album_id = $2`, messageID, albumID))
}

// CreateMessage はメッセージのページを追加する（ホストのみ）。
func (s *Service) CreateMessage(ctx context.Context, albumID, viewerID string, in MessageInput) (Message, error) {
	in, err := in.clean()
	if err != nil {
		return Message{}, err
	}
	var created Message
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		recipient, err := resolveRecipient(ctx, tx, albumID, in)
		if err != nil {
			return err
		}
		var count, next int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*), COALESCE(MAX(sort_order) + 1, 0) FROM messages WHERE album_id = $1`, albumID,
		).Scan(&count, &next); err != nil {
			return fmt.Errorf("failed to count messages: %w", err)
		}
		if count >= MaxMessagesPerAlbum {
			return ErrLimitExceeded
		}
		var id string
		if err := tx.QueryRow(ctx, `
			INSERT INTO messages (album_id, sort_order, sender_name, recipient_name, guest_id, content, signature)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id::text`,
			albumID, next, in.SenderName, recipient, in.GuestID, in.Content, in.Signature,
		).Scan(&id); err != nil {
			return fmt.Errorf("failed to create message: %w", err)
		}
		created, err = getMessage(ctx, tx, albumID, id)
		return err
	})
	return created, err
}

// UpdateMessage はメッセージのページを更新する（ホストのみ）。
func (s *Service) UpdateMessage(ctx context.Context, albumID, viewerID, messageID string, in MessageInput) (Message, error) {
	if !validID(messageID) {
		return Message{}, ErrNotFound
	}
	in, err := in.clean()
	if err != nil {
		return Message{}, err
	}
	var updated Message
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		recipient, err := resolveRecipient(ctx, tx, albumID, in)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE messages
			SET sender_name = $3, recipient_name = $4, guest_id = $5, content = $6, signature = $7, updated_at = now()
			WHERE id = $1 AND album_id = $2`,
			messageID, albumID, in.SenderName, recipient, in.GuestID, in.Content, in.Signature)
		if err != nil {
			return fmt.Errorf("failed to update message: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		updated, err = getMessage(ctx, tx, albumID, messageID)
		return err
	})
	return updated, err
}

// DeleteMessage はメッセージのページを削除する（ホストのみ）。
func (s *Service) DeleteMessage(ctx context.Context, albumID, viewerID, messageID string) error {
	if !validID(messageID) {
		return ErrNotFound
	}
	return s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM messages WHERE id = $1 AND album_id = $2`, messageID, albumID)
		if err != nil {
			return fmt.Errorf("failed to delete message: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// ReorderMessages はメッセージのページの並び順を更新する（ホストのみ）。
func (s *Service) ReorderMessages(ctx context.Context, albumID, viewerID string, ids []string) error {
	return s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		return reorder(ctx, tx, "messages", albumID, ids)
	})
}

// ---- Bouquet ----

func (s *Service) listBouquet(ctx context.Context, albumID, viewerID string, r Role) ([]BouquetPhoto, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT b.id::text, b.photo_key, v.id::text, COALESCE(av.display_name, v.username), b.created_at
		FROM bouquet_photos b JOIN viewers v ON v.id = b.viewer_id
		LEFT JOIN album_viewers av ON av.album_id = b.album_id AND av.viewer_id = b.viewer_id
		WHERE b.album_id = $1
		ORDER BY b.created_at, b.id`, albumID)
	if err != nil {
		return nil, fmt.Errorf("failed to list bouquet photos: %w", err)
	}
	defer rows.Close()
	list := []BouquetPhoto{}
	for rows.Next() {
		var (
			p   BouquetPhoto
			key string
		)
		if err := rows.Scan(&p.ID, &key, &p.UploadedBy.ID, &p.UploadedBy.Username, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan bouquet photo: %w", err)
		}
		p.PhotoURL = s.signer.URL(key)
		p.CanDelete = r == RoleHost || p.UploadedBy.ID == viewerID
		list = append(list, p)
	}
	return list, rows.Err()
}

// AddBouquetPhoto は花束ページに写真を追加する（ホスト・ビュワー・ゲストとも可）。
func (s *Service) AddBouquetPhoto(ctx context.Context, albumID, viewerID string, photo Photo) (BouquetPhoto, error) {
	if _, err := role(ctx, s.pool, albumID, viewerID, false); err != nil {
		return BouquetPhoto{}, err
	}
	key, err := s.uploadPhoto(ctx, albumID, "bouquet", photo)
	if err != nil {
		return BouquetPhoto{}, err
	}

	var created BouquetPhoto
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := role(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		var total, mine int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*), COUNT(*) FILTER (WHERE viewer_id = $2)
			FROM bouquet_photos WHERE album_id = $1`, albumID, viewerID,
		).Scan(&total, &mine); err != nil {
			return fmt.Errorf("failed to count bouquet photos: %w", err)
		}
		if total >= MaxBouquetPerAlbum || mine >= MaxBouquetPerViewer {
			return ErrLimitExceeded
		}
		return tx.QueryRow(ctx, `
			WITH inserted AS (
				INSERT INTO bouquet_photos (album_id, viewer_id, photo_key) VALUES ($1, $2, $3)
				RETURNING id, viewer_id, created_at
			)
			SELECT i.id::text, v.id::text, COALESCE(av.display_name, v.username), i.created_at
			FROM inserted i JOIN viewers v ON v.id = i.viewer_id
			LEFT JOIN album_viewers av ON av.album_id = $1 AND av.viewer_id = i.viewer_id`,
			albumID, viewerID, key,
		).Scan(&created.ID, &created.UploadedBy.ID, &created.UploadedBy.Username, &created.CreatedAt)
	})
	if err != nil {
		s.discardPhoto(key)
		return BouquetPhoto{}, err
	}
	created.PhotoURL = s.signer.URL(key)
	created.CanDelete = true
	return created, nil
}

// ReplaceBouquetPhoto は花束の写真を別の写真に差し替える。投稿者本人のみ（ホストも他人の写真は差し替えられない）。
// ID と追加日時は変えないため、花束の中の位置は変わらない。
func (s *Service) ReplaceBouquetPhoto(ctx context.Context, albumID, viewerID, photoID string, photo Photo) (BouquetPhoto, error) {
	if !validID(photoID) {
		return BouquetPhoto{}, ErrNotFound
	}
	if _, err := role(ctx, s.pool, albumID, viewerID, false); err != nil {
		return BouquetPhoto{}, err
	}
	key, err := s.uploadPhoto(ctx, albumID, "bouquet", photo)
	if err != nil {
		return BouquetPhoto{}, err
	}

	var updated BouquetPhoto
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := role(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		var oldKey, owner string
		err := tx.QueryRow(ctx, `
			SELECT photo_key, viewer_id::text FROM bouquet_photos
			WHERE id = $1 AND album_id = $2 FOR UPDATE`, photoID, albumID,
		).Scan(&oldKey, &owner)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("failed to find bouquet photo: %w", err)
		}
		if owner != viewerID {
			return ErrForbidden
		}
		if err := tx.QueryRow(ctx, `
			WITH updated AS (
				UPDATE bouquet_photos SET photo_key = $3 WHERE id = $1
				RETURNING id, viewer_id, created_at
			)
			SELECT u.id::text, v.id::text, COALESCE(av.display_name, v.username), u.created_at
			FROM updated u JOIN viewers v ON v.id = u.viewer_id
			LEFT JOIN album_viewers av ON av.album_id = $2 AND av.viewer_id = u.viewer_id`,
			photoID, albumID, key,
		).Scan(&updated.ID, &updated.UploadedBy.ID, &updated.UploadedBy.Username, &updated.CreatedAt); err != nil {
			return fmt.Errorf("failed to replace bouquet photo: %w", err)
		}
		return enqueueDeletion(ctx, tx, oldKey)
	})
	if err != nil {
		s.discardPhoto(key)
		return BouquetPhoto{}, err
	}
	updated.PhotoURL = s.signer.URL(key)
	updated.CanDelete = true
	return updated, nil
}

// DeleteBouquetPhoto は花束の写真を削除する。投稿者本人とホストのみ削除できる。
func (s *Service) DeleteBouquetPhoto(ctx context.Context, albumID, viewerID, photoID string) error {
	if !validID(photoID) {
		return ErrNotFound
	}
	return s.withTx(ctx, func(tx pgx.Tx) error {
		r, err := role(ctx, tx, albumID, viewerID, true)
		if err != nil {
			return err
		}
		var (
			key, owner string
		)
		err = tx.QueryRow(ctx, `
			SELECT photo_key, viewer_id::text FROM bouquet_photos
			WHERE id = $1 AND album_id = $2 FOR UPDATE`, photoID, albumID,
		).Scan(&key, &owner)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("failed to find bouquet photo: %w", err)
		}
		if r != RoleHost && owner != viewerID {
			return ErrForbidden
		}
		if _, err := tx.Exec(ctx, `DELETE FROM bouquet_photos WHERE id = $1`, photoID); err != nil {
			return fmt.Errorf("failed to delete bouquet photo: %w", err)
		}
		return enqueueDeletion(ctx, tx, key)
	})
}
