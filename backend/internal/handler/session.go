package handler

import (
	"context"
	"errors"
	"log"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shin31500929/Memoria/backend/internal/auth"
	"github.com/shin31500929/Memoria/backend/internal/response"
)

const (
	codeRefreshRaced = "REFRESH_RACED"
	codeNotFound     = "NOT_FOUND"
	codeForbidden    = "FORBIDDEN"

	viewerIDKey = "memoria.viewerID"
)

// SessionService はハンドラーが利用するセッション管理。
type SessionService interface {
	Refresh(ctx context.Context, refreshToken string) (auth.Session, error)
	Logout(ctx context.Context, refreshToken string) error
	Authenticate(accessToken string) (string, error)
	Me(ctx context.Context, viewerID string) (auth.Viewer, error)
}

type SessionHandler struct {
	service      SessionService
	cookieSecure bool
	now          func() time.Time
}

func NewSessionHandler(service SessionService, cookieSecure bool) *SessionHandler {
	return &SessionHandler{service: service, cookieSecure: cookieSecure, now: time.Now}
}

// requireJSON はCookieで認証するPOSTのCSRF対策として、JSON以外のContent-Typeを拒否する。
// クロスサイトのフォーム送信ではapplication/jsonをプリフライトなしに送信できない。
func requireJSON(c *gin.Context) bool {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		response.ErrorWithCode(c, http.StatusUnsupportedMediaType, codeValidationError, "Content-Type must be application/json")
		return false
	}
	return true
}

// Refresh はRefresh Tokenをローテーションし、新しいAccess Tokenを返す。
// POST /api/v1/auth/refresh
func (h *SessionHandler) Refresh(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if !requireJSON(c) {
		return
	}
	token, _ := c.Cookie(RefreshTokenCookieName)
	session, err := h.service.Refresh(c.Request.Context(), token)
	switch {
	case errors.Is(err, auth.ErrRefreshRaced):
		// 別のタブが直前に更新済み。Cookieは更新済みのためクライアントは再試行する。
		response.ErrorWithCode(c, http.StatusConflict, codeRefreshRaced, "Session was refreshed by another request")
		return
	case errors.Is(err, auth.ErrInvalidRefreshToken), errors.Is(err, auth.ErrRefreshTokenReused), errors.Is(err, auth.ErrNotFound):
		if errors.Is(err, auth.ErrRefreshTokenReused) {
			log.Printf("auth: refresh token reuse detected; session family revoked")
		}
		clearCookie(c, RefreshTokenCookieName, refreshTokenCookiePath, h.cookieSecure)
		response.ErrorWithCode(c, http.StatusUnauthorized, codeUnauthorized, "Not logged in")
		return
	case err != nil:
		log.Printf("auth: refresh failed: %v", err)
		response.ErrorWithCode(c, http.StatusInternalServerError, codeInternalError, "Internal server error")
		return
	}

	setCookie(c, RefreshTokenCookieName, session.RefreshToken, refreshTokenCookiePath,
		maxAgeUntil(session.RefreshTokenExpiresAt, h.now()), h.cookieSecure)
	response.Success(c, http.StatusOK, "Session refreshed", gin.H{
		"accessToken": session.AccessToken,
		"expiresAt":   session.AccessTokenExpiresAt,
		"viewer":      session.Viewer,
	})
}

// Logout はRefresh Tokenを失効させてCookieを削除する。
// POST /api/v1/auth/logout
func (h *SessionHandler) Logout(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if !requireJSON(c) {
		return
	}
	token, _ := c.Cookie(RefreshTokenCookieName)
	if err := h.service.Logout(c.Request.Context(), token); err != nil {
		log.Printf("auth: logout failed: %v", err)
		response.ErrorWithCode(c, http.StatusInternalServerError, codeInternalError, "Internal server error")
		return
	}
	clearCookie(c, RefreshTokenCookieName, refreshTokenCookiePath, h.cookieSecure)
	c.Status(http.StatusNoContent)
}

// Me はログインユーザーを返す。
// GET /api/v1/auth/me
func (h *SessionHandler) Me(c *gin.Context) {
	viewer, err := h.service.Me(c.Request.Context(), ViewerID(c))
	if errors.Is(err, auth.ErrNotFound) {
		response.ErrorWithCode(c, http.StatusUnauthorized, codeUnauthorized, "Not logged in")
		return
	}
	if err != nil {
		log.Printf("auth: me failed: %v", err)
		response.ErrorWithCode(c, http.StatusInternalServerError, codeInternalError, "Internal server error")
		return
	}
	response.Success(c, http.StatusOK, "", gin.H{"viewer": viewer})
}

// RequireAuth はAuthorizationヘッダーのAccess Tokenを検証するミドルウェア。
func (h *SessionHandler) RequireAuth(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	header := c.GetHeader("Authorization")
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || token == "" {
		response.ErrorWithCode(c, http.StatusUnauthorized, codeUnauthorized, "Access token is required")
		c.Abort()
		return
	}
	viewerID, err := h.service.Authenticate(token)
	if err != nil {
		response.ErrorWithCode(c, http.StatusUnauthorized, codeUnauthorized, "Access token is invalid or expired")
		c.Abort()
		return
	}
	c.Set(viewerIDKey, viewerID)
	c.Next()
}

// ViewerID はRequireAuthで検証したログインユーザーのIDを返す。
func ViewerID(c *gin.Context) string {
	return c.GetString(viewerIDKey)
}
