package handler

import (
	"context"
	"errors"
	"log"
	"mime"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shin31500929/Memoria/backend/internal/auth"
	"github.com/shin31500929/Memoria/backend/internal/registration"
	"github.com/shin31500929/Memoria/backend/internal/response"
)

// API設計書のエラーコード。
const (
	codeValidationError            = "VALIDATION_ERROR"
	codeUnauthorized               = "UNAUTHORIZED"
	codeRegistrationSessionExpired = "REGISTRATION_SESSION_EXPIRED"
	codeRegistrationSessionUsed    = "REGISTRATION_SESSION_USED"
	codeInvitationInvalid          = "INVITATION_INVALID"
	codeInvitationExpired          = "INVITATION_EXPIRED"
	codeUsernameTaken              = "USERNAME_TAKEN"
	codeConflict                   = "CONFLICT"
	codeRateLimited                = "RATE_LIMITED"
	codeInternalError              = "INTERNAL_ERROR"
)

// maxJSONBodyBytes は登録APIのリクエストボディの上限。
const maxJSONBodyBytes = 4 << 10

// RegistrationService はハンドラーが利用する登録処理。
type RegistrationService interface {
	VerifyInvitation(ctx context.Context, sessionToken, invitationCode string) (registration.Album, error)
	Complete(ctx context.Context, sessionToken, invitationCode, username string) (registration.CompleteResultWithToken, error)
}

// RateLimiter はキーごとのレート制限。
type RateLimiter interface {
	Allow(key string) bool
}

type RegistrationHandler struct {
	service      RegistrationService
	limiter      RateLimiter
	cookieSecure bool
	now          func() time.Time
}

func NewRegistrationHandler(service RegistrationService, limiter RateLimiter, cookieSecure bool) *RegistrationHandler {
	return &RegistrationHandler{
		service:      service,
		limiter:      limiter,
		cookieSecure: cookieSecure,
		now:          time.Now,
	}
}

type verifyInvitationRequest struct {
	InvitationCode string `json:"invitationCode"`
}

type completeRegistrationRequest struct {
	InvitationCode string `json:"invitationCode"`
	Username       string `json:"username"`
}

// VerifyInvitation は招待コードを事前確認する。
// POST /api/v1/registration/verify-invitation
func (h *RegistrationHandler) VerifyInvitation(c *gin.Context) {
	sessionToken, ok := h.prepare(c)
	if !ok {
		return
	}

	var req verifyInvitationRequest
	if !bindJSON(c, &req) {
		return
	}

	album, err := h.service.VerifyInvitation(c.Request.Context(), sessionToken, req.InvitationCode)
	if err != nil {
		h.writeError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Invitation is valid", gin.H{
		"valid": true,
		"album": album,
	})
}

// Complete は初回登録を完了し、通常のログインセッションを発行する。
// POST /api/v1/registration/complete
func (h *RegistrationHandler) Complete(c *gin.Context) {
	sessionToken, ok := h.prepare(c)
	if !ok {
		return
	}

	var req completeRegistrationRequest
	if !bindJSON(c, &req) {
		return
	}

	result, err := h.service.Complete(c.Request.Context(), sessionToken, req.InvitationCode, req.Username)
	if err != nil {
		h.writeError(c, err)
		return
	}

	// 登録用セッションは使用済みのためCookieを削除し、通常のRefresh Tokenを発行する。
	clearCookie(c, RegistrationCookieName, registrationCookiePath, h.cookieSecure)
	setCookie(c, RefreshTokenCookieName, result.RefreshToken, refreshTokenCookiePath,
		maxAgeUntil(result.RefreshTokenExpiresAt, h.now()), h.cookieSecure)

	response.Success(c, http.StatusCreated, "Registration completed", gin.H{
		"viewer": result.Viewer,
		"album":  result.Album,
	})
}

// prepare は共通の前処理（キャッシュ無効化・CSRF対策・セッション取得・レート制限）を行う。
func (h *RegistrationHandler) prepare(c *gin.Context) (string, bool) {
	c.Header("Cache-Control", "no-store")

	// JSON以外のContent-Typeを拒否する。クロスサイトのフォーム送信はCORSのプリフライトなしに
	// application/jsonを送信できないため、SameSite=Lax Cookieと合わせてCSRF対策になる。
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		response.ErrorWithCode(c, http.StatusUnsupportedMediaType, codeValidationError, "Content-Type must be application/json")
		return "", false
	}

	// 招待コードの総当たりを防ぐため、接続元IPごとに試行回数を制限する。
	if !h.limiter.Allow("ip:" + c.ClientIP()) {
		response.ErrorWithCode(c, http.StatusTooManyRequests, codeRateLimited, "Too many requests")
		return "", false
	}

	sessionToken, err := c.Cookie(RegistrationCookieName)
	if err != nil || sessionToken == "" {
		response.ErrorWithCode(c, http.StatusUnauthorized, codeUnauthorized, "Registration session is required")
		return "", false
	}

	// 同じ登録用セッションでの試行回数も制限する。
	if !h.limiter.Allow("session:" + auth.HashToken(sessionToken)) {
		response.ErrorWithCode(c, http.StatusTooManyRequests, codeRateLimited, "Too many requests")
		return "", false
	}

	return sessionToken, true
}

func bindJSON(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBodyBytes)
	if err := c.ShouldBindJSON(dst); err != nil {
		response.ErrorWithCode(c, http.StatusBadRequest, codeValidationError, "Invalid request body")
		return false
	}
	return true
}

func (h *RegistrationHandler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, registration.ErrInvalidInvitationCode):
		response.ErrorWithCode(c, http.StatusBadRequest, codeValidationError, "Invitation code format is invalid")
	case errors.Is(err, registration.ErrInvalidUsername):
		response.ErrorWithCode(c, http.StatusBadRequest, codeValidationError, "Username must be 1-30 characters without leading or trailing spaces")
	case errors.Is(err, registration.ErrSessionNotFound):
		response.ErrorWithCode(c, http.StatusUnauthorized, codeUnauthorized, "Registration session is invalid")
	case errors.Is(err, registration.ErrSessionExpired):
		response.ErrorWithCode(c, http.StatusUnauthorized, codeRegistrationSessionExpired, "Registration session has expired")
	case errors.Is(err, registration.ErrSessionUsed):
		response.ErrorWithCode(c, http.StatusUnauthorized, codeRegistrationSessionUsed, "Registration session has already been used")
	case errors.Is(err, registration.ErrInvitationNotFound), errors.Is(err, registration.ErrInvitationRevoked):
		// 失効済みかどうかは開示しない。
		response.ErrorWithCode(c, http.StatusUnprocessableEntity, codeInvitationInvalid, "Invitation code is invalid")
	case errors.Is(err, registration.ErrInvitationExpired):
		response.ErrorWithCode(c, http.StatusUnprocessableEntity, codeInvitationExpired, "Invitation code has expired")
	case errors.Is(err, registration.ErrUsernameTaken):
		response.ErrorWithCode(c, http.StatusConflict, codeUsernameTaken, "Username is already taken")
	case errors.Is(err, registration.ErrAlreadyRegistered):
		response.ErrorWithCode(c, http.StatusConflict, codeConflict, "This account is already registered")
	default:
		log.Printf("registration: request failed: %v", err)
		response.ErrorWithCode(c, http.StatusInternalServerError, codeInternalError, "Internal server error")
	}
}
