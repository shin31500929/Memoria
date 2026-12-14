package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shin31500929/Memoria/backend/internal/auth"
)

const testFrontendURL = "http://localhost:5173"

type fakeAuthService struct {
	start     auth.LoginStart
	startErr  error
	result    auth.CallbackResult
	resultErr error

	gotState, gotStateCookie, gotCode string
	callbackCalled                    bool
}

func (f *fakeAuthService) StartGoogleLogin(context.Context) (auth.LoginStart, error) {
	return f.start, f.startErr
}

func (f *fakeAuthService) HandleGoogleCallback(_ context.Context, state, stateCookie, code string) (auth.CallbackResult, error) {
	f.callbackCalled = true
	f.gotState, f.gotStateCookie, f.gotCode = state, stateCookie, code
	return f.result, f.resultErr
}

func newAuthRouter(service AuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := NewAuthHandler(service, testFrontendURL, true)
	r := gin.New()
	r.GET("/api/v1/auth/google", h.StartGoogle)
	r.GET("/api/v1/auth/google/callback", h.GoogleCallback)
	return r
}

func findCookie(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func assertSecureCookie(t *testing.T, c *http.Cookie, path string) {
	t.Helper()
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie %s must be HttpOnly, Secure and SameSite=Lax", c.Name)
	}
	if c.Path != path {
		t.Errorf("cookie %s path = %q, want %q", c.Name, c.Path, path)
	}
}

func TestStartGoogleRedirectsAndSetsStateCookie(t *testing.T) {
	service := &fakeAuthService{start: auth.LoginStart{
		AuthURL:   "https://accounts.google.com/o/oauth2/auth?state=abc",
		State:     "abc",
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}}
	r := newAuthRouter(service)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/auth/google", nil))

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != service.start.AuthURL {
		t.Errorf("Location = %q", got)
	}
	c := findCookie(rec, OAuthStateCookieName)
	if c == nil || c.Value != "abc" {
		t.Fatal("state cookie must be set")
	}
	assertSecureCookie(t, c, "/api/v1/auth/google/callback")
	if c.MaxAge <= 0 || c.MaxAge > 600 {
		t.Errorf("state cookie MaxAge = %d", c.MaxAge)
	}
}

func TestStartGoogleError(t *testing.T) {
	r := newAuthRouter(&fakeAuthService{startErr: errors.New("db down")})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/auth/google", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "db down") {
		t.Error("internal error details must not be returned")
	}
}

func callbackRequest(query string, stateCookie string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?"+query, nil)
	if stateCookie != "" {
		req.AddCookie(&http.Cookie{Name: OAuthStateCookieName, Value: stateCookie})
	}
	return req
}

func TestGoogleCallbackLogin(t *testing.T) {
	service := &fakeAuthService{result: auth.CallbackResult{
		Kind:      auth.CallbackLogin,
		Token:     "refresh-token",
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}}
	r := newAuthRouter(service)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, callbackRequest("state=s1&code=c1", "s1"))

	if service.gotState != "s1" || service.gotStateCookie != "s1" || service.gotCode != "c1" {
		t.Errorf("service got state=%q cookie=%q code=%q", service.gotState, service.gotStateCookie, service.gotCode)
	}
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != testFrontendURL+"/albums" {
		t.Fatalf("redirect = %d %q", rec.Code, rec.Header().Get("Location"))
	}
	c := findCookie(rec, RefreshTokenCookieName)
	if c == nil || c.Value != "refresh-token" {
		t.Fatal("refresh token cookie must be set")
	}
	assertSecureCookie(t, c, "/api/v1/auth")
	if findCookie(rec, RegistrationCookieName) != nil {
		t.Error("registration cookie must not be set on login")
	}
	if state := findCookie(rec, OAuthStateCookieName); state == nil || state.MaxAge >= 0 {
		t.Error("state cookie must be cleared")
	}
}

func TestGoogleCallbackRegistration(t *testing.T) {
	service := &fakeAuthService{result: auth.CallbackResult{
		Kind:      auth.CallbackRegistration,
		Token:     "registration-token",
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}}
	r := newAuthRouter(service)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, callbackRequest("state=s1&code=c1", "s1"))

	if rec.Header().Get("Location") != testFrontendURL+"/register" {
		t.Fatalf("Location = %q", rec.Header().Get("Location"))
	}
	c := findCookie(rec, RegistrationCookieName)
	if c == nil || c.Value != "registration-token" {
		t.Fatal("registration cookie must be set")
	}
	assertSecureCookie(t, c, "/api/v1/registration")
	if findCookie(rec, RefreshTokenCookieName) != nil {
		t.Error("refresh token must not be issued before registration")
	}
}

func TestGoogleCallbackErrors(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		err      error
		wantCode string
		wantCall bool
	}{
		{"invalid state", "state=s&code=c", auth.ErrInvalidOAuthState, "invalid_oauth_state", true},
		{"oauth failed", "state=s&code=c", auth.ErrOAuthFailed, "oauth_failed", true},
		{"invalid id token", "state=s&code=c", errors.Join(auth.ErrInvalidIDToken, errors.New("nonce")), "invalid_id_token", true},
		{"internal", "state=s&code=c", errors.New("db down"), "internal_error", true},
		{"access denied by user", "error=access_denied&state=s", nil, "oauth_failed", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeAuthService{resultErr: tt.err}
			r := newAuthRouter(service)

			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, callbackRequest(tt.query, "s"))

			want := testFrontendURL + "/login?error=" + tt.wantCode
			if rec.Code != http.StatusFound || rec.Header().Get("Location") != want {
				t.Fatalf("redirect = %d %q, want %q", rec.Code, rec.Header().Get("Location"), want)
			}
			if service.callbackCalled != tt.wantCall {
				t.Errorf("service called = %v, want %v", service.callbackCalled, tt.wantCall)
			}
			if findCookie(rec, RefreshTokenCookieName) != nil || findCookie(rec, RegistrationCookieName) != nil {
				t.Error("no session cookie must be set on error")
			}
			if state := findCookie(rec, OAuthStateCookieName); state == nil || state.MaxAge >= 0 {
				t.Error("state cookie must be cleared")
			}
		})
	}
}
