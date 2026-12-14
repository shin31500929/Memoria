package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shin31500929/Memoria/backend/internal/auth"
	"github.com/shin31500929/Memoria/backend/internal/response"
)

// Cookie名とPath。Pathを絞り、必要なエンドポイントにのみ送信されるようにする。
const (
	OAuthStateCookieName = "memoria_oauth_state"
	oauthStateCookiePath = "/api/v1/auth/google/callback"

	RefreshTokenCookieName = "memoria_refresh_token"
	refreshTokenCookiePath = "/api/v1/auth"

	RegistrationCookieName = "memoria_registration_session"
	registrationCookiePath = "/api/v1/registration"
)

// フロントエンドへのリダイレクト先。
const (
	frontendLoginSuccessPath = "/albums"
	frontendRegistrationPath = "/register"
	frontendLoginErrorPath   = "/login"
)

// Callback失敗時にフロントエンドへ渡すエラーコード。内部の詳細は含めない。
const (
	errorCodeInvalidOAuthState = "invalid_oauth_state"
	errorCodeOAuthFailed       = "oauth_failed"
	errorCodeInvalidIDToken    = "invalid_id_token"
	errorCodeInternal          = "internal_error"
)

// AuthService はハンドラーが利用する認証処理。
type AuthService interface {
	StartGoogleLogin(ctx context.Context) (auth.LoginStart, error)
	HandleGoogleCallback(ctx context.Context, state, stateCookie, code string) (auth.CallbackResult, error)
}

type AuthHandler struct {
	service      AuthService
	frontendURL  string
	cookieSecure bool
	now          func() time.Time
}

func NewAuthHandler(service AuthService, frontendURL string, cookieSecure bool) *AuthHandler {
	return &AuthHandler{
		service:      service,
		frontendURL:  frontendURL,
		cookieSecure: cookieSecure,
		now:          time.Now,
	}
}

// StartGoogle はGoogle OAuthを開始し、Googleの認証画面へリダイレクトする。
// GET /api/v1/auth/google
func (h *AuthHandler) StartGoogle(c *gin.Context) {
	start, err := h.service.StartGoogleLogin(c.Request.Context())
	if err != nil {
		log.Printf("auth: failed to start google login: %v", err)
		response.Error(c, http.StatusInternalServerError, "Failed to start login")
		return
	}

	h.setCookie(c, OAuthStateCookieName, start.State, oauthStateCookiePath, start.ExpiresAt)
	c.Header("Cache-Control", "no-store")
	c.Redirect(http.StatusFound, start.AuthURL)
}

// GoogleCallback はGoogleからの認証結果を受け取り、通常ログインまたは初回登録へ分岐する。
// GET /api/v1/auth/google/callback
func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	stateCookie, _ := c.Cookie(OAuthStateCookieName)
	// stateのCookieは結果にかかわらず一度で破棄する。
	h.clearCookie(c, OAuthStateCookieName, oauthStateCookiePath)

	// ユーザーがGoogleの同意画面でキャンセルした場合など。
	if c.Query("error") != "" {
		h.redirectWithError(c, errorCodeOAuthFailed)
		return
	}

	result, err := h.service.HandleGoogleCallback(
		c.Request.Context(),
		c.Query("state"),
		stateCookie,
		c.Query("code"),
	)
	if err != nil {
		h.handleCallbackError(c, err)
		return
	}

	switch result.Kind {
	case auth.CallbackLogin:
		h.setCookie(c, RefreshTokenCookieName, result.Token, refreshTokenCookiePath, result.ExpiresAt)
		c.Redirect(http.StatusFound, h.frontendURL+frontendLoginSuccessPath)
	case auth.CallbackRegistration:
		h.setCookie(c, RegistrationCookieName, result.Token, registrationCookiePath, result.ExpiresAt)
		c.Redirect(http.StatusFound, h.frontendURL+frontendRegistrationPath)
	default:
		log.Printf("auth: unknown callback result kind: %d", result.Kind)
		h.redirectWithError(c, errorCodeInternal)
	}
}

func (h *AuthHandler) handleCallbackError(c *gin.Context, err error) {
	// トークンやコードの値はエラーに含めていないため、種別のみログに出力する。
	switch {
	case errors.Is(err, auth.ErrInvalidOAuthState):
		log.Printf("auth: google callback rejected: invalid state")
		h.redirectWithError(c, errorCodeInvalidOAuthState)
	case errors.Is(err, auth.ErrOAuthFailed):
		log.Printf("auth: google callback rejected: oauth failed")
		h.redirectWithError(c, errorCodeOAuthFailed)
	case errors.Is(err, auth.ErrInvalidIDToken):
		log.Printf("auth: google callback rejected: %v", err)
		h.redirectWithError(c, errorCodeInvalidIDToken)
	default:
		log.Printf("auth: google callback failed: %v", err)
		h.redirectWithError(c, errorCodeInternal)
	}
}

func (h *AuthHandler) redirectWithError(c *gin.Context, code string) {
	q := url.Values{}
	q.Set("error", code)
	c.Redirect(http.StatusFound, h.frontendURL+frontendLoginErrorPath+"?"+q.Encode())
}

func (h *AuthHandler) setCookie(c *gin.Context, name, value, path string, expiresAt time.Time) {
	setCookie(c, name, value, path, maxAgeUntil(expiresAt, h.now()), h.cookieSecure)
}

func (h *AuthHandler) clearCookie(c *gin.Context, name, path string) {
	clearCookie(c, name, path, h.cookieSecure)
}

// maxAgeUntil はexpiresAtまでの秒数を返す。期限切れの場合は-1（即時削除）。
func maxAgeUntil(expiresAt, now time.Time) int {
	maxAge := int(expiresAt.Sub(now).Seconds())
	if maxAge <= 0 {
		return -1
	}
	return maxAge
}

func setCookie(c *gin.Context, name, value, path string, maxAge int, secure bool) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		// GoogleからのトップレベルGETリダイレクトでも送信されるようLaxとする。
		// クロスサイトのPOSTには送信されない。
		SameSite: http.SameSiteLaxMode,
	})
}

func clearCookie(c *gin.Context, name, path string, secure bool) {
	setCookie(c, name, "", path, -1, secure)
}
