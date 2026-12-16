package auth

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

func TestTokenIssuerRoundTrip(t *testing.T) {
	issuer := NewTokenIssuer(bytes.Repeat([]byte("k"), 32))
	token, expiresAt, err := issuer.Issue("viewer-1")
	if err != nil {
		t.Fatal(err)
	}
	if time.Until(expiresAt) > AccessTokenTTL {
		t.Fatalf("unexpected expiry %v", expiresAt)
	}
	got, err := issuer.Verify(token)
	if err != nil || got != "viewer-1" {
		t.Fatalf("Verify() = %q, %v", got, err)
	}
}

func TestTokenIssuerRejectsInvalidTokens(t *testing.T) {
	issuer := NewTokenIssuer(bytes.Repeat([]byte("k"), 32))
	token, _, err := issuer.Issue("viewer-1")
	if err != nil {
		t.Fatal(err)
	}

	other := NewTokenIssuer(bytes.Repeat([]byte("x"), 32))
	if _, err := other.Verify(token); !errors.Is(err, ErrInvalidAccessToken) {
		t.Fatalf("token signed with another key accepted: %v", err)
	}

	expired := NewTokenIssuer(bytes.Repeat([]byte("k"), 32))
	expired.now = func() time.Time { return time.Now().Add(AccessTokenTTL + time.Second) }
	if _, err := expired.Verify(token); !errors.Is(err, ErrInvalidAccessToken) {
		t.Fatalf("expired token accepted: %v", err)
	}

	if _, err := issuer.Verify("not-a-token"); !errors.Is(err, ErrInvalidAccessToken) {
		t.Fatalf("garbage accepted: %v", err)
	}
}
