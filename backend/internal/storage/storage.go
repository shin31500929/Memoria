// Package storage は写真ファイルの保存先（ローカルディスク・S3互換ストレージ）を抽象化する。
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
)

// ErrNotFound はオブジェクトが存在しないことを表す。
var ErrNotFound = errors.New("storage: object not found")

// ErrInvalidKey はオブジェクトキーの形式が不正であることを表す。
var ErrInvalidKey = errors.New("storage: invalid object key")

// keyPattern はアプリが発行するオブジェクトキーの形式。
// 例: albums/<uuid>/memories/<uuid>.jpg
var keyPattern = regexp.MustCompile(`^albums/[0-9a-f-]{36}/(memories|collages|bouquet)/[0-9a-f-]{36}\.(jpg|png|webp)$`)

// ValidKey はキーがアプリの発行する形式かどうかを返す。パストラバーサル対策を兼ねる。
func ValidKey(key string) bool {
	return keyPattern.MatchString(key)
}

// Object は取得したオブジェクト。Bodyは呼び出し側で閉じる。
type Object struct {
	Body        io.ReadCloser
	ContentType string
	Size        int64
}

// Storage は写真の保存先。
type Storage interface {
	Put(ctx context.Context, key, contentType string, body io.Reader, size int64) error
	Get(ctx context.Context, key string) (Object, error)
	// Delete はオブジェクトを削除する。存在しない場合も成功とする（冪等）。
	Delete(ctx context.Context, key string) error
}

// NewFromEnv は環境変数 STORAGE_DRIVER（local または s3）に応じてStorageを生成する。
func NewFromEnv(ctx context.Context) (Storage, error) {
	switch driver := os.Getenv("STORAGE_DRIVER"); driver {
	case "", "local":
		dir := os.Getenv("STORAGE_LOCAL_DIR")
		if dir == "" {
			dir = "./data/uploads"
		}
		return NewLocal(dir)
	case "s3":
		return NewS3(ctx, S3Config{
			Endpoint:        os.Getenv("S3_ENDPOINT"),
			Region:          os.Getenv("S3_REGION"),
			Bucket:          os.Getenv("S3_BUCKET"),
			AccessKeyID:     os.Getenv("S3_ACCESS_KEY_ID"),
			SecretAccessKey: os.Getenv("S3_SECRET_ACCESS_KEY"),
		})
	default:
		return nil, fmt.Errorf("unknown STORAGE_DRIVER %q (use local or s3)", driver)
	}
}
