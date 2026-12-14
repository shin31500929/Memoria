package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/test", func(c *gin.Context) {
		Success(c, http.StatusOK, "success", gin.H{
			"database": "connected",
		})
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("JSON decode error: %v", err)
	}

	if got.Status != "ok" {
		t.Errorf("status = %q, want ok", got.Status)
	}
	if got.Message != "success" {
		t.Errorf("message = %q, want success", got.Message)
	}
}

func TestError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/test", func(c *gin.Context) {
		Error(c, http.StatusBadRequest, "invalid request")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	var got Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("JSON decode error: %v", err)
	}

	if got.Status != "error" {
		t.Errorf("status = %q, want error", got.Status)
	}
	if got.Message != "invalid request" {
		t.Errorf("message = %q, want invalid request", got.Message)
	}
}

func TestErrorWithCode(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/test", func(c *gin.Context) {
		ErrorWithCode(c, http.StatusUnprocessableEntity, "INVITATION_INVALID", "invalid invitation")
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))

	var got Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("JSON decode error: %v", err)
	}
	if rec.Code != http.StatusUnprocessableEntity || got.Status != "error" || got.Code != "INVITATION_INVALID" {
		t.Errorf("got %d %+v", rec.Code, got)
	}
}
