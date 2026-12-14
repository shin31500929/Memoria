package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type mockDB struct{}

func (m *mockDB) Ping(ctx context.Context) error {
	return nil
}

func TestNewHealthRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := New(Dependencies{DB: &mockDB{}})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestNewNotFoundRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := New(Dependencies{DB: &mockDB{}})

	req := httptest.NewRequest(http.MethodGet, "/not-found", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestNewAuthRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := New(Dependencies{DB: &mockDB{}, FrontendURL: "http://localhost:5173"})

	for _, path := range []string{"/api/v1/auth/google", "/api/v1/auth/google/callback"} {
		routes := r.Routes()
		found := false
		for _, route := range routes {
			if route.Method == http.MethodGet && route.Path == path {
				found = true
			}
		}
		if !found {
			t.Errorf("route GET %s is not registered", path)
		}
	}
}

func TestLogFormatterOmitsQuery(t *testing.T) {
	line := logFormatter(gin.LogFormatterParams{
		Method: http.MethodGet,
		Path:   "/api/v1/auth/google/callback?code=secret-code&state=secret-state",
	})

	if strings.Contains(line, "secret") {
		t.Errorf("log line must not contain query values: %s", line)
	}
	if !strings.Contains(line, "/api/v1/auth/google/callback") {
		t.Errorf("log line must contain path: %s", line)
	}
}

func TestNewRegistrationRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := New(Dependencies{DB: &mockDB{}})

	want := map[string]bool{
		"/api/v1/registration/verify-invitation": false,
		"/api/v1/registration/complete":          false,
	}
	for _, route := range r.Routes() {
		if _, ok := want[route.Path]; ok && route.Method == http.MethodPost {
			want[route.Path] = true
		}
	}
	for path, found := range want {
		if !found {
			t.Errorf("route POST %s is not registered", path)
		}
	}
}
