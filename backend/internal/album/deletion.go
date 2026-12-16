package album

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shin31500929/Memoria/backend/internal/storage"
)

const (
	deletionBatchSize   = 20
	deletionMaxAttempts = 10
	// deletionLockTimeout を過ぎたprocessingのジョブは、Workerが異常終了したとみなして再取得する。
	deletionLockTimeout = 10 * time.Minute
)

// DeletionWorker はr2_deletion_jobs（Outbox）を処理してストレージ上の写真を削除する。
type DeletionWorker struct {
	pool    *pgxpool.Pool
	storage storage.Storage
}

func NewDeletionWorker(pool *pgxpool.Pool, st storage.Storage) *DeletionWorker {
	return &DeletionWorker{pool: pool, storage: st}
}

// Run はctxが終了するまで定期的にジョブを処理する。
func (w *DeletionWorker) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if _, err := w.ProcessOnce(ctx); err != nil && ctx.Err() == nil {
			log.Printf("deletion worker: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

type deletionJob struct {
	id       string
	key      string
	attempts int
}

// ProcessOnce は処理待ちのジョブを1バッチ処理し、完了した件数を返す。
func (w *DeletionWorker) ProcessOnce(ctx context.Context) (int, error) {
	rows, err := w.pool.Query(ctx, `
		UPDATE r2_deletion_jobs SET status = 'processing', locked_at = now(), updated_at = now()
		WHERE id IN (
			SELECT id FROM r2_deletion_jobs
			WHERE (status = 'pending' AND next_attempt_at <= now())
			   OR (status = 'processing' AND locked_at < now() - $1::interval)
			ORDER BY next_attempt_at
			LIMIT $2
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id::text, object_key, attempt_count`,
		fmt.Sprintf("%d seconds", int(deletionLockTimeout.Seconds())), deletionBatchSize)
	if err != nil {
		return 0, fmt.Errorf("failed to claim jobs: %w", err)
	}
	var jobs []deletionJob
	for rows.Next() {
		var j deletionJob
		if err := rows.Scan(&j.id, &j.key, &j.attempts); err != nil {
			rows.Close()
			return 0, fmt.Errorf("failed to scan job: %w", err)
		}
		jobs = append(jobs, j)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	done := 0
	for _, j := range jobs {
		delErr := w.storage.Delete(ctx, j.key)
		if delErr == nil || delErr == storage.ErrInvalidKey {
			// 不正なキーは再試行しても成功しないため完了扱いにする。
			if _, err := w.pool.Exec(ctx, `
				UPDATE r2_deletion_jobs
				SET status = 'completed', completed_at = now(), updated_at = now(), locked_at = NULL,
				    attempt_count = attempt_count + 1, last_error = NULL
				WHERE id = $1`, j.id); err != nil {
				return done, fmt.Errorf("failed to complete job: %w", err)
			}
			done++
			continue
		}
		attempts := j.attempts + 1
		status := "pending"
		if attempts >= deletionMaxAttempts {
			status = "failed"
		}
		backoff := time.Duration(1<<min(attempts, 10)) * time.Minute
		if _, err := w.pool.Exec(ctx, `
			UPDATE r2_deletion_jobs
			SET status = $2, attempt_count = $3, last_error = $4, locked_at = NULL,
			    next_attempt_at = now() + $5::interval, updated_at = now()
			WHERE id = $1`,
			j.id, status, attempts, truncate(delErr.Error(), 500),
			fmt.Sprintf("%d seconds", int(backoff.Seconds())),
		); err != nil {
			return done, fmt.Errorf("failed to reschedule job: %w", err)
		}
	}
	return done, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
