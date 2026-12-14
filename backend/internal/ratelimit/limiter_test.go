package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterAllowsUpToLimitPerWindow(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(3, time.Minute)
	l.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if !l.Allow("a") {
			t.Fatalf("request %d must be allowed", i+1)
		}
	}
	if l.Allow("a") {
		t.Fatal("4th request must be rejected")
	}
	if !l.Allow("b") {
		t.Fatal("other keys must not be affected")
	}

	now = now.Add(time.Minute)
	if !l.Allow("a") {
		t.Fatal("request in the next window must be allowed")
	}
}

func TestLimiterRemovesExpiredWindows(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(1, time.Minute)
	l.now = func() time.Time { return now }

	l.Allow("a")
	l.Allow("b")
	now = now.Add(2 * time.Minute)
	l.Allow("c")

	if len(l.windows) != 1 {
		t.Errorf("windows = %d, want 1", len(l.windows))
	}
}
