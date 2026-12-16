package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRefreshTokenRotation(t *testing.T) {
	store, pool := newTestPostgresStore(t)
	ctx := context.Background()

	suffix, _ := newRandomToken()
	var viewerID string
	if err := pool.QueryRow(ctx, `INSERT INTO viewers (username) VALUES ($1) RETURNING id::text`, "rot-"+suffix[:10]).Scan(&viewerID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM viewers WHERE id = $1`, viewerID) })

	now := time.Now()
	first := "first-" + suffix
	if err := store.CreateRefreshToken(ctx, RefreshToken{ViewerID: viewerID, TokenHash: hashToken(first), ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	rotate := func(old, next string, at time.Time) (string, error) {
		return store.RotateRefreshToken(ctx, RotateParams{
			OldTokenHash: hashToken(old), NewTokenHash: hashToken(next),
			NewExpiresAt: at.Add(time.Hour), Now: at, RaceWindow: RefreshRaceWindow,
		})
	}

	second := "second-" + suffix
	if got, err := rotate(first, second, now); err != nil || got != viewerID {
		t.Fatalf("rotate: %q %v", got, err)
	}
	// 直後の同時更新は再利用とみなさない。
	if _, err := rotate(first, "race-"+suffix, now.Add(time.Second)); !errors.Is(err, ErrRefreshRaced) {
		t.Fatalf("race: %v", err)
	}
	// 時間が経ってからの再利用はファミリー全体を失効させる。
	if _, err := rotate(first, "reuse-"+suffix, now.Add(time.Minute)); !errors.Is(err, ErrRefreshTokenReused) {
		t.Fatalf("reuse: %v", err)
	}
	if _, err := rotate(second, "third-"+suffix, now.Add(time.Minute)); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("family should be revoked: %v", err)
	}
}

func TestRevokeRefreshToken(t *testing.T) {
	store, pool := newTestPostgresStore(t)
	ctx := context.Background()

	suffix, _ := newRandomToken()
	var viewerID string
	if err := pool.QueryRow(ctx, `INSERT INTO viewers (username) VALUES ($1) RETURNING id::text`, "rev-"+suffix[:10]).Scan(&viewerID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM viewers WHERE id = $1`, viewerID) })

	token := "logout-" + suffix
	now := time.Now()
	if err := store.CreateRefreshToken(ctx, RefreshToken{ViewerID: viewerID, TokenHash: hashToken(token), ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := store.RevokeRefreshToken(ctx, hashToken(token), now); err != nil {
		t.Fatal(err)
	}
	_, err := store.RotateRefreshToken(ctx, RotateParams{
		OldTokenHash: hashToken(token), NewTokenHash: hashToken("x" + suffix),
		NewExpiresAt: now.Add(time.Hour), Now: now.Add(time.Minute), RaceWindow: RefreshRaceWindow,
	})
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("logged out token accepted: %v", err)
	}
	v, err := store.FindViewer(ctx, viewerID)
	if err != nil || v.ID != viewerID {
		t.Fatalf("FindViewer: %+v %v", v, err)
	}
}
