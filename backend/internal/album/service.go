package album

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shin31500929/Memoria/backend/internal/storage"
)

// Service はプロジェクトの業務ロジックと永続化を行う。
type Service struct {
	pool             *pgxpool.Pool
	storage          storage.Storage
	signer           *URLSigner
	invitationSecret []byte
	now              func() time.Time
}

func NewService(pool *pgxpool.Pool, st storage.Storage, signer *URLSigner, invitationSecret []byte) *Service {
	return &Service{pool: pool, storage: st, signer: signer, invitationSecret: invitationSecret, now: time.Now}
}

type queryer interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// role は参加者のロールを返す。参加していない場合・IDが不正な場合はErrNotFound（存在を開示しない）。
// lockがtrueの場合はプロジェクトの行をロックする（同じプロジェクトへの書き込みを直列化する）。
func role(ctx context.Context, q queryer, albumID, viewerID string, lock bool) (Role, error) {
	if !validID(albumID) || !validID(viewerID) {
		return "", ErrNotFound
	}
	sql := `
		SELECT av.role
		FROM album_viewers av
		JOIN albums a ON a.id = av.album_id
		WHERE av.album_id = $1 AND av.viewer_id = $2`
	if lock {
		sql += " FOR UPDATE OF a"
	}
	var r Role
	err := q.QueryRow(ctx, sql, albumID, viewerID).Scan(&r)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("failed to check membership: %w", err)
	}
	return r, nil
}

// requireHost はホストであることを確認する。ビュワーの場合はErrForbidden。
func requireHost(ctx context.Context, q queryer, albumID, viewerID string, lock bool) error {
	r, err := role(ctx, q, albumID, viewerID, lock)
	if err != nil {
		return err
	}
	if r != RoleHost {
		return ErrForbidden
	}
	return nil
}

// withTx はトランザクション内でfnを実行する。
func (s *Service) withTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}
	return nil
}

// enqueueDeletion はストレージ上の写真の削除ジョブを同じトランザクションで登録する（Outbox）。
func enqueueDeletion(ctx context.Context, tx pgx.Tx, keys ...string) error {
	for _, key := range keys {
		if _, err := tx.Exec(ctx, `
			INSERT INTO r2_deletion_jobs (object_key) VALUES ($1)
			ON CONFLICT (object_key) DO NOTHING`, key); err != nil {
			return fmt.Errorf("failed to enqueue deletion: %w", err)
		}
	}
	return nil
}

func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// uploadPhoto は写真をストレージに保存し、オブジェクトキーを返す。
func (s *Service) uploadPhoto(ctx context.Context, albumID, kind string, p Photo) (string, error) {
	ext, ok := photoExtension(p.ContentType)
	if !ok || len(p.Data) == 0 || len(p.Data) > MaxPhotoBytes {
		return "", ErrUnsupportedPhoto
	}
	id, err := newUUID()
	if err != nil {
		return "", err
	}
	key := fmt.Sprintf("albums/%s/%s/%s.%s", albumID, kind, id, ext)
	if err := s.storage.Put(ctx, key, p.ContentType, bytes.NewReader(p.Data), int64(len(p.Data))); err != nil {
		return "", err
	}
	return key, nil
}

// discardPhoto はDB登録に失敗した写真を削除する。失敗した場合は削除ジョブに登録する。
func (s *Service) discardPhoto(key string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.storage.Delete(ctx, key); err == nil {
		return
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO r2_deletion_jobs (object_key) VALUES ($1)
		ON CONFLICT (object_key) DO NOTHING`, key); err != nil {
		log.Printf("album: failed to enqueue orphan photo deletion: %v", err)
	}
}

// OpenPhoto は署名付きURLを検証して写真を返す。
func (s *Service) OpenPhoto(ctx context.Context, key, exp, sig string) (storage.Object, error) {
	if !storage.ValidKey(key) || !s.signer.Verify(key, exp, sig) {
		return storage.Object{}, ErrNotFound
	}
	obj, err := s.storage.Get(ctx, key)
	if errors.Is(err, storage.ErrNotFound) {
		return storage.Object{}, ErrNotFound
	}
	return obj, err
}
