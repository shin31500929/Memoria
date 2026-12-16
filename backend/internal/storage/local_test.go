package storage

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

const testKey = "albums/11111111-1111-1111-1111-111111111111/bouquet/22222222-2222-2222-2222-222222222222.jpg"

func TestLocalPutGetDelete(t *testing.T) {
	ctx := context.Background()
	s, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Put(ctx, testKey, "image/jpeg", strings.NewReader("data"), 4); err != nil {
		t.Fatal(err)
	}
	obj, err := s.Get(ctx, testKey)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(obj.Body)
	_ = obj.Body.Close()
	if string(b) != "data" || obj.ContentType != "image/jpeg" {
		t.Fatalf("got %q %q", b, obj.ContentType)
	}
	if err := s.Delete(ctx, testKey); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, testKey); err != nil {
		t.Fatalf("delete should be idempotent: %v", err)
	}
	if _, err := s.Get(ctx, testKey); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestValidKeyRejectsTraversal(t *testing.T) {
	for _, key := range []string{
		"../etc/passwd",
		"albums/11111111-1111-1111-1111-111111111111/../../x.jpg",
		"albums/11111111-1111-1111-1111-111111111111/other/22222222-2222-2222-2222-222222222222.jpg",
		testKey + ".exe",
	} {
		if ValidKey(key) {
			t.Errorf("ValidKey(%q) = true", key)
		}
	}
	if !ValidKey(testKey) {
		t.Error("valid key rejected")
	}
}
