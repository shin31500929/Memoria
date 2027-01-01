package album

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// uploadCollagePhotos は新しい写真を保存し、itemsと同じ並びのキーを返す（既存の写真の位置は空）。
// 途中で失敗した場合は、保存済みの写真を削除する。
func (s *Service) uploadCollagePhotos(ctx context.Context, albumID string, items []CollageItem) ([]string, error) {
	keys := make([]string, len(items))
	for i, item := range items {
		if item.Photo == nil {
			continue
		}
		key, err := s.uploadPhoto(ctx, albumID, "collages", *item.Photo)
		if err != nil {
			s.discardPhotos(keys)
			return nil, err
		}
		keys[i] = key
	}
	return keys, nil
}

func (s *Service) discardPhotos(keys []string) {
	for _, key := range keys {
		if key != "" {
			s.discardPhoto(key)
		}
	}
}

// CreateCollage はコラージュのページを追加する（ホストのみ）。並び順は思い出のページと共通。
func (s *Service) CreateCollage(ctx context.Context, albumID, viewerID string, in CollageInput) (Memory, error) {
	in, err := in.clean()
	if err != nil {
		return Memory{}, err
	}
	for _, item := range in.Photos {
		if item.Photo == nil {
			return Memory{}, errCollagePhotoMissing()
		}
	}
	if err := requireHost(ctx, s.pool, albumID, viewerID, false); err != nil {
		return Memory{}, err
	}
	keys, err := s.uploadCollagePhotos(ctx, albumID, in.Photos)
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
		var id string
		if err := tx.QueryRow(ctx, `
			INSERT INTO memories (album_id, sort_order, title, date, description, photo_caption, kind, layout)
			VALUES ($1, $2, $3, $4, $5, '', 'collage', $6)
			RETURNING id::text`,
			albumID, next, in.Title, in.Date, in.Description, in.Layout,
		).Scan(&id); err != nil {
			return fmt.Errorf("failed to create collage: %w", err)
		}
		for i, key := range keys {
			if err := insertCollagePhoto(ctx, tx, id, i, key); err != nil {
				return err
			}
		}
		created, err = s.getCollage(ctx, tx, albumID, id)
		return err
	})
	if err != nil {
		s.discardPhotos(keys)
		return Memory{}, err
	}
	return created, nil
}

// UpdateCollage はコラージュのページを更新する（ホストのみ）。
// in.Photosは更新後の写真の並び。含まれない既存の写真は削除する。
func (s *Service) UpdateCollage(ctx context.Context, albumID, viewerID, memoryID string, in CollageInput) (Memory, error) {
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
	keys, err := s.uploadCollagePhotos(ctx, albumID, in.Photos)
	if err != nil {
		return Memory{}, err
	}

	var updated Memory
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE memories
			SET title = $3, date = $4, description = $5, layout = $6, updated_at = now()
			WHERE id = $1 AND album_id = $2 AND kind = 'collage'`,
			memoryID, albumID, in.Title, in.Date, in.Description, in.Layout)
		if err != nil {
			return fmt.Errorf("failed to update collage: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}

		keep := []string{}
		for _, item := range in.Photos {
			if item.Photo == nil {
				keep = append(keep, item.ID)
			}
		}
		removed, err := collectKeys(tx.Query(ctx, `
			DELETE FROM memory_photos WHERE memory_id = $1 AND NOT (id = ANY($2::uuid[]))
			RETURNING photo_key`, memoryID, keep))
		if err != nil {
			return err
		}
		if err := enqueueDeletion(ctx, tx, removed...); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `SET CONSTRAINTS memory_photos_memory_sort_order_key DEFERRED`); err != nil {
			return fmt.Errorf("failed to defer constraints: %w", err)
		}
		for i, item := range in.Photos {
			if item.Photo != nil {
				if err := insertCollagePhoto(ctx, tx, memoryID, i, keys[i]); err != nil {
					return err
				}
				continue
			}
			tag, err := tx.Exec(ctx, `
				UPDATE memory_photos SET sort_order = $3 WHERE id = $1 AND memory_id = $2`, item.ID, memoryID, i)
			if err != nil {
				return fmt.Errorf("failed to reorder collage photos: %w", err)
			}
			if tag.RowsAffected() == 0 {
				return errCollagePhotoMissing()
			}
		}
		updated, err = s.getCollage(ctx, tx, albumID, memoryID)
		return err
	})
	if err != nil {
		s.discardPhotos(keys)
		return Memory{}, err
	}
	return updated, nil
}

func errCollagePhotoMissing() error {
	return &ValidationError{Field: "photos", Message: "写真が見つかりません。画面を開き直してください"}
}

func insertCollagePhoto(ctx context.Context, tx pgx.Tx, memoryID string, order int, key string) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO memory_photos (memory_id, sort_order, photo_key) VALUES ($1, $2, $3)`, memoryID, order, key); err != nil {
		return fmt.Errorf("failed to add collage photo: %w", err)
	}
	return nil
}

func (s *Service) getCollage(ctx context.Context, tx pgx.Tx, albumID, memoryID string) (Memory, error) {
	m, err := s.scanMemory(tx.QueryRow(ctx, `
		SELECT `+memoryColumns+` FROM memories WHERE id = $1 AND album_id = $2`, memoryID, albumID))
	if err != nil {
		return Memory{}, err
	}
	rows, err := tx.Query(ctx, `
		SELECT memory_id::text, id::text, photo_key FROM memory_photos WHERE memory_id = $1 ORDER BY sort_order`, memoryID)
	photos, err := s.collectCollagePhotos(rows, err)
	if err != nil {
		return Memory{}, err
	}
	m.Photos = photos[memoryID]
	return m, nil
}

// attachCollagePhotos は一覧のコラージュに写真を設定する。
func (s *Service) attachCollagePhotos(ctx context.Context, albumID string, list []Memory) error {
	rows, err := s.pool.Query(ctx, `
		SELECT p.memory_id::text, p.id::text, p.photo_key
		FROM memory_photos p JOIN memories m ON m.id = p.memory_id
		WHERE m.album_id = $1 ORDER BY p.memory_id, p.sort_order`, albumID)
	photos, err := s.collectCollagePhotos(rows, err)
	if err != nil {
		return err
	}
	for i := range list {
		if p := photos[list[i].ID]; p != nil {
			list[i].Photos = p
		}
	}
	return nil
}

func (s *Service) collectCollagePhotos(rows pgx.Rows, err error) (map[string][]CollagePhoto, error) {
	if err != nil {
		return nil, fmt.Errorf("failed to list collage photos: %w", err)
	}
	defer rows.Close()
	photos := map[string][]CollagePhoto{}
	for rows.Next() {
		var (
			p             CollagePhoto
			memoryID, key string
		)
		if err := rows.Scan(&memoryID, &p.ID, &key); err != nil {
			return nil, fmt.Errorf("failed to scan collage photo: %w", err)
		}
		p.PhotoURL = s.signer.URL(key)
		photos[memoryID] = append(photos[memoryID], p)
	}
	return photos, rows.Err()
}

func collectKeys(rows pgx.Rows, err error) ([]string, error) {
	if err != nil {
		return nil, fmt.Errorf("failed to list photos: %w", err)
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("failed to list photos: %w", err)
	}
	return keys, nil
}
