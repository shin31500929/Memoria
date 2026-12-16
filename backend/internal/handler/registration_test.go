package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shin31500929/Memoria/backend/internal/registration"
	"github.com/shin31500929/Memoria/backend/internal/response"
)

type fakeRegistrationService struct {
	album     registration.Album
	verifyErr error

	complete    registration.CompleteResultWithToken
	completeErr error

	gotSession, gotCode, gotUsername string
	called                           bool
}

func (f *fakeRegistrationService) VerifyInvitation(_ context.Context, sessionToken, code string) (registration.Album, error) {
	f.called = true
	f.gotSession, f.gotCode = sessionToken, code
	return f.album, f.verifyErr
}

func (f *fakeRegistrationService) Complete(_ context.Context, sessionToken, code, username string) (registration.CompleteResultWithToken, error) {
	f.called = true
	f.gotSession, f.gotCode, f.gotUsername = sessionToken, code, username
	return f.complete, f.completeErr
}

type allowAll struct{}

func (allowAll) Allow(string) bool { return true }

type denyAll struct{}

func (denyAll) Allow(string) bool { return false }

func newRegistrationRouter(service RegistrationService, limiter RateLimiter) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := NewRegistrationHandler(service, limiter, true)
	r := gin.New()
	r.POST("/api/v1/registration/verify-invitation", h.VerifyInvitation)
	r.POST("/api/v1/registration/complete", h.Complete)
	return r
}

func registrationRequest(path, body string, withSession bool) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/registration/"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if withSession {
		req.AddCookie(&http.Cookie{Name: RegistrationCookieName, Value: "session-token"})
	}
	return req
}

func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var got response.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v (%s)", err, rec.Body.String())
	}
	return got
}

func TestVerifyInvitationSuccess(t *testing.T) {
	service := &fakeRegistrationService{album: registration.Album{ID: "album-id", Title: "Our Memories"}}
	r := newRegistrationRouter(service, allowAll{})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, registrationRequest("verify-invitation", `{"invitationCode":"ABCD-EFGH-JKMN-PQRS"}`, true))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body.String())
	}
	if service.gotSession != "session-token" || service.gotCode != "ABCD-EFGH-JKMN-PQRS" {
		t.Errorf("service got session=%q code=%q", service.gotSession, service.gotCode)
	}
	if !strings.Contains(rec.Body.String(), `"valid":true`) || !strings.Contains(rec.Body.String(), `"title":"Our Memories"`) {
		t.Errorf("body = %s", rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("response must not be cached")
	}
}

func TestCompleteRegistrationSuccess(t *testing.T) {
	service := &fakeRegistrationService{complete: registration.CompleteResultWithToken{
		CompleteResult: registration.CompleteResult{
			Viewer: registration.Viewer{ID: "viewer-id", Username: "shin"},
			Album:  &registration.Album{ID: "album-id", Title: "Our Memories"},
		},
		RefreshToken:          "new-refresh-token",
		RefreshTokenExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}}
	r := newRegistrationRouter(service, allowAll{})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, registrationRequest("complete", `{"invitationCode":"ABCD-EFGH-JKMN-PQRS","username":"shin"}`, true))

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body.String())
	}
	if service.gotUsername != "shin" {
		t.Errorf("username = %q", service.gotUsername)
	}
	refresh := findCookie(rec, RefreshTokenCookieName)
	if refresh == nil || refresh.Value != "new-refresh-token" {
		t.Fatal("refresh token cookie must be set")
	}
	assertSecureCookie(t, refresh, "/api/v1/auth")
	if reg := findCookie(rec, RegistrationCookieName); reg == nil || reg.MaxAge >= 0 || reg.Path != "/api/v1/registration" {
		t.Error("registration cookie must be cleared")
	}
	if strings.Contains(rec.Body.String(), "new-refresh-token") {
		t.Error("refresh token must not be included in the body")
	}
	if !strings.Contains(rec.Body.String(), `"username":"shin"`) {
		t.Errorf("body = %s", rec.Body.String())
	}
}

func TestRegistrationRequestValidation(t *testing.T) {
	tests := []struct {
		name       string
		req        func() *http.Request
		limiter    RateLimiter
		wantStatus int
		wantCode   string
	}{
		{
			name: "missing session cookie",
			req: func() *http.Request {
				return registrationRequest("complete", `{"invitationCode":"x","username":"y"}`, false)
			},
			wantStatus: http.StatusUnauthorized, wantCode: "UNAUTHORIZED",
		},
		{
			name: "form content type is rejected",
			req: func() *http.Request {
				req := registrationRequest("complete", `invitationCode=x`, true)
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				return req
			},
			wantStatus: http.StatusUnsupportedMediaType, wantCode: "VALIDATION_ERROR",
		},
		{
			name: "malformed json",
			req: func() *http.Request {
				return registrationRequest("verify-invitation", `{"invitationCode":`, true)
			},
			wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR",
		},
		{
			name: "too large body",
			req: func() *http.Request {
				return registrationRequest("verify-invitation", `{"invitationCode":"`+strings.Repeat("A", 40000)+`"}`, true)
			},
			wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR",
		},
		{
			name: "rate limited",
			req: func() *http.Request {
				return registrationRequest("verify-invitation", `{"invitationCode":"x"}`, true)
			},
			limiter:    denyAll{},
			wantStatus: http.StatusTooManyRequests, wantCode: "RATE_LIMITED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limiter := tt.limiter
			if limiter == nil {
				limiter = allowAll{}
			}
			service := &fakeRegistrationService{}
			r := newRegistrationRouter(service, limiter)

			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, tt.req())

			got := decodeResponse(t, rec)
			if rec.Code != tt.wantStatus || got.Code != tt.wantCode {
				t.Fatalf("got %d %q, want %d %q", rec.Code, got.Code, tt.wantStatus, tt.wantCode)
			}
			if service.called {
				t.Error("service must not be called")
			}
		})
	}
}

func TestRegistrationErrorMapping(t *testing.T) {
	tests := []struct {
		err        error
		wantStatus int
		wantCode   string
	}{
		{registration.ErrInvalidInvitationCode, http.StatusBadRequest, "VALIDATION_ERROR"},
		{registration.ErrInvalidUsername, http.StatusBadRequest, "VALIDATION_ERROR"},
		{registration.ErrSessionNotFound, http.StatusUnauthorized, "UNAUTHORIZED"},
		{registration.ErrSessionExpired, http.StatusUnauthorized, "REGISTRATION_SESSION_EXPIRED"},
		{registration.ErrSessionUsed, http.StatusUnauthorized, "REGISTRATION_SESSION_USED"},
		{registration.ErrInvitationNotFound, http.StatusUnprocessableEntity, "INVITATION_INVALID"},
		{registration.ErrInvitationRevoked, http.StatusUnprocessableEntity, "INVITATION_INVALID"},
		{registration.ErrInvitationExpired, http.StatusUnprocessableEntity, "INVITATION_EXPIRED"},
		{registration.ErrUsernameTaken, http.StatusConflict, "USERNAME_TAKEN"},
		{registration.ErrAlreadyRegistered, http.StatusConflict, "CONFLICT"},
		{errors.New("db connection refused"), http.StatusInternalServerError, "INTERNAL_ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.wantCode+"/"+tt.err.Error(), func(t *testing.T) {
			service := &fakeRegistrationService{completeErr: tt.err}
			r := newRegistrationRouter(service, allowAll{})

			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, registrationRequest("complete", `{"invitationCode":"x","username":"y"}`, true))

			got := decodeResponse(t, rec)
			if rec.Code != tt.wantStatus || got.Code != tt.wantCode {
				t.Fatalf("got %d %q, want %d %q", rec.Code, got.Code, tt.wantStatus, tt.wantCode)
			}
			if strings.Contains(rec.Body.String(), "db connection") {
				t.Error("internal error details must not be returned")
			}
			if findCookie(rec, RefreshTokenCookieName) != nil {
				t.Error("refresh token must not be issued on error")
			}
		})
	}
}
