package registration

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/shin31500929/Memoria/backend/internal/auth"
)

// 登録処理のエラー。ハンドラーはこの種別でHTTPステータスとエラーコードを決定する。
var (
	ErrSessionNotFound    = errors.New("registration: session not found")
	ErrSessionExpired     = errors.New("registration: session expired")
	ErrSessionUsed        = errors.New("registration: session already used")
	ErrInvitationNotFound = errors.New("registration: invitation not found")
	ErrInvitationExpired  = errors.New("registration: invitation expired")
	ErrInvitationRevoked  = errors.New("registration: invitation revoked")
	ErrUsernameTaken      = errors.New("registration: username already taken")
	ErrAlreadyRegistered  = errors.New("registration: identity already registered")
)

// Album は招待対象のアルバム。
type Album struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// Viewer は登録されたユーザー。
type Viewer struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// Session は登録用セッションの状態。
type Session struct {
	ProviderUserID string
	Provider       string
	ExpiresAt      time.Time
	UsedAt         *time.Time
}

// Invitation は招待コードの状態。
type Invitation struct {
	Album     Album
	ExpiresAt time.Time
	RevokedAt *time.Time
}

// CompleteParams は登録完了処理の入力。
type CompleteParams struct {
	SessionTokenHash    string
	InvitationCodeHash  string
	Username            string
	RefreshTokenHash    string
	RefreshTokenExpires time.Time
	Now                 time.Time
}

// CompleteResult は登録完了処理の結果。
type CompleteResult struct {
	Viewer Viewer
	Album  Album
}

// Store は登録処理で使用する永続化層。
type Store interface {
	FindSession(ctx context.Context, tokenHash string) (Session, error)
	FindInvitation(ctx context.Context, codeHash string) (Invitation, error)
	// Complete はセッション・招待コードを再検証し、Viewer・AuthIdentity・AlbumViewer・
	// Refresh Tokenの作成とセッションの使用済み更新を1つのトランザクションで行う。
	Complete(ctx context.Context, p CompleteParams) (CompleteResult, error)
}

// Service は初回登録の業務ロジック。
type Service struct {
	store Store
	now   func() time.Time
}

func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

// VerifyInvitation は登録用セッションと招待コードを事前確認し、招待先のアルバムを返す。
// 登録完了時にも同じ検証を再度行う。
func (s *Service) VerifyInvitation(ctx context.Context, sessionToken, invitationCode string) (Album, error) {
	code, err := NormalizeInvitationCode(invitationCode)
	if err != nil {
		return Album{}, err
	}

	now := s.now()
	session, err := s.store.FindSession(ctx, auth.HashToken(sessionToken))
	if err != nil {
		return Album{}, err
	}
	if err := CheckSession(session, now); err != nil {
		return Album{}, err
	}

	invitation, err := s.store.FindInvitation(ctx, HashInvitationCode(code))
	if err != nil {
		return Album{}, err
	}
	if err := CheckInvitation(invitation, now); err != nil {
		return Album{}, err
	}
	return invitation.Album, nil
}

// CompleteResultWithToken は登録完了の結果と、新しく発行したRefresh Token（平文）。
type CompleteResultWithToken struct {
	CompleteResult
	RefreshToken          string
	RefreshTokenExpiresAt time.Time
}

// Complete は初回登録を完了し、通常のログインセッション（Refresh Token）を発行する。
func (s *Service) Complete(ctx context.Context, sessionToken, invitationCode, username string) (CompleteResultWithToken, error) {
	code, err := NormalizeInvitationCode(invitationCode)
	if err != nil {
		return CompleteResultWithToken{}, err
	}
	if err := ValidateUsername(username); err != nil {
		return CompleteResultWithToken{}, err
	}

	refreshToken, err := auth.NewRandomToken()
	if err != nil {
		return CompleteResultWithToken{}, err
	}

	now := s.now()
	expiresAt := now.Add(auth.RefreshTokenTTL)
	result, err := s.store.Complete(ctx, CompleteParams{
		SessionTokenHash:    auth.HashToken(sessionToken),
		InvitationCodeHash:  HashInvitationCode(code),
		Username:            username,
		RefreshTokenHash:    auth.HashToken(refreshToken),
		RefreshTokenExpires: expiresAt,
		Now:                 now,
	})
	if err != nil {
		return CompleteResultWithToken{}, err
	}

	return CompleteResultWithToken{
		CompleteResult:        result,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: expiresAt,
	}, nil
}

// CheckSession は登録用セッションが利用可能かを判定する。
func CheckSession(s Session, now time.Time) error {
	if s.UsedAt != nil {
		return ErrSessionUsed
	}
	if !s.ExpiresAt.After(now) {
		return ErrSessionExpired
	}
	if s.Provider != auth.ProviderGoogle || s.ProviderUserID == "" {
		return fmt.Errorf("%w: unexpected provider", ErrSessionNotFound)
	}
	return nil
}

// CheckInvitation は招待コードが利用可能かを判定する。
func CheckInvitation(inv Invitation, now time.Time) error {
	if inv.RevokedAt != nil {
		return ErrInvitationRevoked
	}
	if !inv.ExpiresAt.After(now) {
		return ErrInvitationExpired
	}
	return nil
}

// HashInvitationCode は正規化済みの招待コードをDB保存用にハッシュ化する。
// 招待コードは約78bitのランダム値のため、SHA-256で十分に総当たりが困難である。
func HashInvitationCode(normalizedCode string) string {
	return auth.HashToken("invitation:" + normalizedCode)
}
