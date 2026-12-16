package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shin31500929/Memoria/backend/internal/auth"
)

type fakeSessionService struct {
	refreshErr error
	gotToken   string
}

func (f *fakeSessionService) Refresh(_ context.Context, token string) (auth.Session, error) {
	f.gotToken = token
	if f.refreshErr != nil {
		return auth.Session{}, f.refreshErr
	}
	return auth.Session{
		Viewer:                auth.Viewer{ID: "v1", Username: "shin"},
		AccessToken:           "access",
		AccessTokenExpiresAt:  time.Now().Add(time.Minute),
		RefreshToken:          "new-refresh",
		RefreshTokenExpiresAt: time.Now().Add(time.Hour),
	}, nil
}
func (f *fakeSessionService) Logout(context.Context, string) error { return nil }
func (f *fakeSessionService) Authenticate(token string) (string, error) {
	if token == "good" {
		return "v1", nil
	}
	return "", auth.ErrInvalidAccessToken
}
func (f *fakeSessionService) Me(_ context.Context, id string) (auth.Viewer, error) {
	return auth.Viewer{ID: id, Username: "shin"}, nil
}

func newSessionRouter(s SessionService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := NewSessionHandler(s, true)
	r := gin.New()
	r.POST("/api/v1/auth/refresh", h.Refresh)
	r.GET("/api/v1/auth/me", h.RequireAuth, h.Me)
	return r
}

func TestRefreshRotatesCookie(t *testing.T) {
	svc := &fakeSessionService{}
	r := newSessionRouter(svc)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: RefreshTokenCookieName, Value: "old"})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || svc.gotToken != "old" {
		t.Fatalf("status = %d token = %q", rec.Code, svc.gotToken)
	}
	if !strings.Contains(rec.Header().Get("Set-Cookie"), RefreshTokenCookieName+"=new-refresh") {
		t.Fatalf("cookie not rotated: %q", rec.Header().Get("Set-Cookie"))
	}
	if !strings.Contains(rec.Body.String(), `"accessToken":"access"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestRefreshRejectsNonJSON(t *testing.T) {
	r := newSessionRouter(&fakeSessionService{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", strings.NewReader("a=b"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestRefreshInvalidTokenClearsCookie(t *testing.T) {
	r := newSessionRouter(&fakeSessionService{refreshErr: auth.ErrRefreshTokenReused})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Fatalf("status = %d cookie = %q", rec.Code, rec.Header().Get("Set-Cookie"))
	}
}

func TestRequireAuth(t *testing.T) {
	r := newSessionRouter(&fakeSessionService{})
	for _, tc := range []struct {
		header string
		want   int
	}{
		{"", http.StatusUnauthorized},
		{"Bearer bad", http.StatusUnauthorized},
		{"good", http.StatusUnauthorized},
		{"Bearer good", http.StatusOK},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		if tc.header != "" {
			req.Header.Set("Authorization", tc.header)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("Authorization %q: status = %d, want %d", tc.header, rec.Code, tc.want)
		}
	}
}
