package storage

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
)

// Local はローカルディスクに保存するStorage。開発環境・単一サーバー向け。
// キーの形式の検証に加え、os.Rootで保存先のディレクトリの外へのアクセスをOSレベルでも防ぐ。
type Local struct {
	root *os.Root
}

func NewLocal(dir string) (*Local, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("invalid storage dir: %w", err)
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("failed to create storage dir: %w", err)
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		return nil, fmt.Errorf("failed to open storage dir: %w", err)
	}
	return &Local{root: root}, nil
}

// localPath は検証済みのキーを、保存先のディレクトリからの相対パスにする。
func localPath(key string) (string, error) {
	if !ValidKey(key) {
		return "", ErrInvalidKey
	}
	return filepath.FromSlash(key), nil
}

func (l *Local) Put(_ context.Context, key, _ string, body io.Reader, _ int64) error {
	p, err := localPath(key)
	if err != nil {
		return err
	}
	if err := l.root.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return fmt.Errorf("failed to create dir: %w", err)
	}
	// 書き込みの途中のファイルが読まれないよう、別名で書いてから名前を変える。
	tmpPath := p + ".upload-" + rand.Text()
	tmp, err := l.root.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer func() { _ = l.root.Remove(tmpPath) }()
	if _, err := io.Copy(tmp, body); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to write file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to close file: %w", err)
	}
	if err := l.root.Rename(tmpPath, p); err != nil {
		return fmt.Errorf("failed to save file: %w", err)
	}
	return nil
}

func (l *Local) Get(_ context.Context, key string) (Object, error) {
	p, err := localPath(key)
	if err != nil {
		return Object{}, err
	}
	f, err := l.root.Open(p)
	if errors.Is(err, os.ErrNotExist) {
		return Object{}, ErrNotFound
	}
	if err != nil {
		return Object{}, fmt.Errorf("failed to open file: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return Object{}, fmt.Errorf("failed to stat file: %w", err)
	}
	return Object{
		Body:        f,
		ContentType: mime.TypeByExtension(filepath.Ext(p)),
		Size:        info.Size(),
	}, nil
}

func (l *Local) Delete(_ context.Context, key string) error {
	p, err := localPath(key)
	if err != nil {
		return err
	}
	if err := l.root.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}
