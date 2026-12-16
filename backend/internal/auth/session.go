package auth

import (
	"context"
	"errors"
	"time"
)

// RefreshRaceWindow は、ローテーション直後の古いRefresh Tokenを
// 「複数タブからの同時更新」とみなして許容する期間。
// この期間内の再送はトークンファミリーを失効させず、ErrRefreshRacedを返す
// （ブラウザには既に新しいCookieが保存されているため、クライアントは再試行すればよい）。
const RefreshRaceWindow = 30 * time.Second

// セッション管理のエラー。
var (
	// ErrInvalidRefreshToken は存在しない・期限切れ・失効済みのRefresh Token。
	ErrInvalidRefreshToken = errors.New("auth: invalid refresh token")
	// ErrRefreshTokenReused はローテーション済みのRefresh Tokenが再利用されたこと（不正利用の疑い）。
	ErrRefreshTokenReused = errors.New("auth: refresh token reused")
	// ErrRefreshRaced は直前に別のリクエストでローテーション済みであること。
	ErrRefreshRaced = errors.New("auth: refresh token was just rotated")
)

// Viewer はログインユーザー。
type Viewer struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// RotateParams はRefresh Tokenのローテーションの入力。
type RotateParams struct {
	OldTokenHash string
	NewTokenHash string
	NewExpiresAt time.Time
	Now          time.Time
	RaceWindow   time.Duration
}

// SessionStore はセッション管理で使用する永続化層。
type SessionStore interface {
	// RotateRefreshToken は古いトークンを失効させ、同じファミリーで新しいトークンを保存する。
	// 再利用を検知した場合はファミリー全体を失効させてErrRefreshTokenReusedを返す。
	RotateRefreshToken(ctx context.Context, p RotateParams) (viewerID string, err error)
	// RevokeRefreshToken はトークンのファミリーを失効させる。存在しない場合も成功とする。
	RevokeRefreshToken(ctx context.Context, tokenHash string, now time.Time) error
	FindViewer(ctx context.Context, viewerID string) (Viewer, error)
}

// Session はRefresh Tokenの更新で発行した新しいトークン。
type Session struct {
	Viewer                Viewer
	AccessToken           string
	AccessTokenExpiresAt  time.Time
	RefreshToken          string
	RefreshTokenExpiresAt time.Time
}

// SessionService はAccess Token・Refresh Tokenの管理を行う。
type SessionService struct {
	store  SessionStore
	tokens *TokenIssuer
	now    func() time.Time
}

func NewSessionService(store SessionStore, tokens *TokenIssuer) *SessionService {
	return &SessionService{store: store, tokens: tokens, now: time.Now}
}

// Refresh はRefresh Tokenをローテーションし、新しいAccess Tokenを発行する。
func (s *SessionService) Refresh(ctx context.Context, refreshToken string) (Session, error) {
	if refreshToken == "" {
		return Session{}, ErrInvalidRefreshToken
	}
	newToken, err := newRandomToken()
	if err != nil {
		return Session{}, err
	}

	now := s.now()
	expiresAt := now.Add(RefreshTokenTTL)
	viewerID, err := s.store.RotateRefreshToken(ctx, RotateParams{
		OldTokenHash: hashToken(refreshToken),
		NewTokenHash: hashToken(newToken),
		NewExpiresAt: expiresAt,
		Now:          now,
		RaceWindow:   RefreshRaceWindow,
	})
	if err != nil {
		return Session{}, err
	}

	viewer, err := s.store.FindViewer(ctx, viewerID)
	if err != nil {
		return Session{}, err
	}

	accessToken, accessExpiresAt, err := s.tokens.Issue(viewerID)
	if err != nil {
		return Session{}, err
	}

	return Session{
		Viewer:                viewer,
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshToken:          newToken,
		RefreshTokenExpiresAt: expiresAt,
	}, nil
}

// Logout はRefresh Tokenを失効させる。
func (s *SessionService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	return s.store.RevokeRefreshToken(ctx, hashToken(refreshToken), s.now())
}

// Authenticate はAccess Tokenを検証してViewerのIDを返す。
func (s *SessionService) Authenticate(accessToken string) (string, error) {
	return s.tokens.Verify(accessToken)
}

// Me はログインユーザーの情報を返す。
func (s *SessionService) Me(ctx context.Context, viewerID string) (Viewer, error) {
	return s.store.FindViewer(ctx, viewerID)
}
