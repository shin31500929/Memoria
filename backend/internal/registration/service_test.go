package registration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shin31500929/Memoria/backend/internal/auth"
)

const (
	testSessionToken   = "registration-session-token"
	testInvitationCode = "ab23-cd45"
)

var testSecret = []byte("test-invitation-secret-32-bytes!")

type fakeStore struct {
	session       Session
	sessionErr    error
	invitation    Invitation
	invitationErr error

	completeParams *CompleteParams
	completeResult CompleteResult
	completeErr    error

	gotSessionHash, gotInvitationHash string
}

func (f *fakeStore) FindSession(_ context.Context, tokenHash string) (Session, error) {
	f.gotSessionHash = tokenHash
	return f.session, f.sessionErr
}

func (f *fakeStore) FindInvitation(_ context.Context, codeHash string) (Invitation, error) {
	f.gotInvitationHash = codeHash
	return f.invitation, f.invitationErr
}

func (f *fakeStore) Complete(_ context.Context, p CompleteParams) (CompleteResult, error) {
	f.completeParams = &p
	return f.completeResult, f.completeErr
}

func newValidFakeStore(now time.Time) *fakeStore {
	return &fakeStore{
		session: Session{
			Provider:       auth.ProviderGoogle,
			ProviderUserID: "google-sub",
			ExpiresAt:      now.Add(5 * time.Minute),
		},
		invitation: Invitation{
			Album:     Album{ID: "album-id", Title: "Our Memories"},
			ExpiresAt: now.Add(24 * time.Hour),
		},
	}
}

func newTestService(store Store, now time.Time) *Service {
	s := NewService(store, testSecret)
	s.now = func() time.Time { return now }
	return s
}

func TestVerifyInvitationSuccess(t *testing.T) {
	now := time.Now()
	store := newValidFakeStore(now)

	album, err := newTestService(store, now).VerifyInvitation(context.Background(), testSessionToken, " ab23 cd45 ")
	if err != nil {
		t.Fatalf("VerifyInvitation() error = %v", err)
	}
	if album.ID != "album-id" || album.Title != "Our Memories" {
		t.Errorf("album = %+v", album)
	}
	if store.gotSessionHash != auth.HashToken(testSessionToken) {
		t.Error("session must be looked up by hash")
	}
	if store.gotInvitationHash != HashInvitationCode(testSecret, "AB23CD45") {
		t.Error("invitation must be looked up by hash of normalized code")
	}
}

func TestVerifyInvitationErrors(t *testing.T) {
	now := time.Now()
	used := now.Add(-time.Minute)
	revoked := now.Add(-time.Hour)

	tests := []struct {
		name   string
		code   string
		modify func(s *fakeStore)
		want   error
	}{
		{"invalid code format", "short", nil, ErrInvalidInvitationCode},
		{"unknown session", testInvitationCode, func(s *fakeStore) { s.sessionErr = ErrSessionNotFound }, ErrSessionNotFound},
		{"expired session", testInvitationCode, func(s *fakeStore) { s.session.ExpiresAt = now }, ErrSessionExpired},
		{"used session", testInvitationCode, func(s *fakeStore) { s.session.UsedAt = &used }, ErrSessionUsed},
		{"unknown invitation", testInvitationCode, func(s *fakeStore) { s.invitationErr = ErrInvitationNotFound }, ErrInvitationNotFound},
		{"expired invitation", testInvitationCode, func(s *fakeStore) { s.invitation.ExpiresAt = now.Add(-time.Second) }, ErrInvitationExpired},
		{"revoked invitation", testInvitationCode, func(s *fakeStore) { s.invitation.RevokedAt = &revoked }, ErrInvitationRevoked},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newValidFakeStore(now)
			if tt.modify != nil {
				tt.modify(store)
			}
			_, err := newTestService(store, now).VerifyInvitation(context.Background(), testSessionToken, tt.code)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestCompletePassesHashedValuesToStore(t *testing.T) {
	now := time.Now()
	store := newValidFakeStore(now)
	store.completeResult = CompleteResult{
		Viewer: Viewer{ID: "viewer-id", Username: "shin"},
		Album:  &Album{ID: "album-id", Title: "Our Memories"},
	}

	result, err := newTestService(store, now).Complete(context.Background(), testSessionToken, testInvitationCode, "shin")
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	p := store.completeParams
	if p == nil {
		t.Fatal("store.Complete was not called")
	}
	if p.SessionTokenHash != auth.HashToken(testSessionToken) {
		t.Error("session token must be passed as hash")
	}
	if p.InvitationCodeHash != HashInvitationCode(testSecret, "AB23CD45") {
		t.Error("invitation code must be passed as hash")
	}
	if p.Username != "shin" || !p.Now.Equal(now) {
		t.Errorf("params = %+v", p)
	}
	if result.RefreshToken == "" || p.RefreshTokenHash != auth.HashToken(result.RefreshToken) {
		t.Error("refresh token must be stored as hash and returned as plaintext")
	}
	if !result.RefreshTokenExpiresAt.Equal(now.Add(auth.RefreshTokenTTL)) || !p.RefreshTokenExpires.Equal(result.RefreshTokenExpiresAt) {
		t.Error("refresh token expiry mismatch")
	}
	if result.Viewer.ID != "viewer-id" || result.Album.ID != "album-id" {
		t.Errorf("result = %+v", result)
	}
}

func TestCompleteValidatesInputBeforeStore(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		username string
		want     error
	}{
		{"invalid code", "bad", "shin", ErrInvalidInvitationCode},
		{"empty username", testInvitationCode, "", ErrInvalidUsername},
		{"username with trailing space", testInvitationCode, "shin ", ErrInvalidUsername},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newValidFakeStore(time.Now())
			_, err := NewService(store, testSecret).Complete(context.Background(), testSessionToken, tt.code, tt.username)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if store.completeParams != nil {
				t.Error("store must not be called for invalid input")
			}
		})
	}
}

func TestCompletePropagatesStoreErrors(t *testing.T) {
	store := newValidFakeStore(time.Now())
	store.completeErr = ErrUsernameTaken

	_, err := NewService(store, testSecret).Complete(context.Background(), testSessionToken, testInvitationCode, "shin")
	if !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("error = %v, want ErrUsernameTaken", err)
	}
}
