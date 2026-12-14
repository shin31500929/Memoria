package auth

import (
	"context"
	"errors"
	"time"
)

// ProviderGoogle はauth_identities等で使用するプロバイダー名。
const ProviderGoogle = "google"

// ErrNotFound は対象のレコードが存在しない（または利用できない）ことを表す。
var ErrNotFound = errors.New("auth: record not found")

// OAuthTransaction は認証開始からCallbackまでの一時情報。
type OAuthTransaction struct {
	Provider              string
	StateHash             string
	NonceHash             string
	CodeVerifierEncrypted string
	ExpiresAt             time.Time
}

// RegistrationSession は初回登録用の一時セッション。
type RegistrationSession struct {
	TokenHash      string
	Provider       string
	ProviderUserID string
	ExpiresAt      time.Time
}

// RefreshToken は通常ログインセッションのRefresh Token。
type RefreshToken struct {
	ViewerID  string
	TokenHash string
	ExpiresAt time.Time
}

// Store は認証処理で使用する永続化層。
type Store interface {
	CreateOAuthTransaction(ctx context.Context, tx OAuthTransaction) error
	// ConsumeOAuthTransaction は未使用かつ有効期限内のトランザクションを
	// 使用済みにして返す。該当しない場合はErrNotFoundを返す。
	ConsumeOAuthTransaction(ctx context.Context, provider, stateHash string, now time.Time) (OAuthTransaction, error)
	// FindViewerIDByIdentity は外部認証アカウントに紐づくViewerのIDを返す。
	FindViewerIDByIdentity(ctx context.Context, provider, providerUserID string) (string, error)
	CreateRegistrationSession(ctx context.Context, s RegistrationSession) error
	// CreateRefreshToken は新しいトークンファミリーとしてRefresh Tokenを保存する。
	CreateRefreshToken(ctx context.Context, t RefreshToken) error
}
