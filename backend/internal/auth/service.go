package auth

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	// OAuthTransactionTTL は認証開始からCallbackまでの有効期限。
	OAuthTransactionTTL = 10 * time.Minute
	// RegistrationSessionTTL は登録用セッションの有効期限（設計初期値：10分）。
	RegistrationSessionTTL = 10 * time.Minute
	// RefreshTokenTTL はRefresh Tokenの有効期限。
	RefreshTokenTTL = 30 * 24 * time.Hour

	// iatの許容する時計のずれ。
	clockSkew = time.Minute
	// provider_user_idのカラム長。
	maxProviderUserIDLength = 255
)

// 認証フローのエラー。ハンドラーはこの種別でエラーレスポンスを決定する。
var (
	ErrInvalidOAuthState = errors.New("auth: invalid oauth state")
	ErrOAuthFailed       = errors.New("auth: oauth authentication failed")
	ErrInvalidIDToken    = errors.New("auth: invalid id token")
)

// CallbackResultKind はCallback処理後の分岐先。
type CallbackResultKind int

const (
	// CallbackLogin は登録済みユーザーの通常ログイン。
	CallbackLogin CallbackResultKind = iota + 1
	// CallbackRegistration は未登録ユーザーの初回登録。
	CallbackRegistration
)

// CallbackResult はCallback処理の結果。
type CallbackResult struct {
	Kind CallbackResultKind
	// Token はKindに応じてRefresh Tokenまたは登録用セッショントークン（平文）。
	// DBにはハッシュのみを保存しており、Cookieとしてクライアントへ渡す。
	Token     string
	ExpiresAt time.Time
}

// LoginStart は認証開始時にクライアントへ渡す情報。
type LoginStart struct {
	AuthURL string
	// State はブラウザとトランザクションを紐付けるため、Cookieにも保存する。
	State     string
	ExpiresAt time.Time
}

// Service はGoogle OAuth認証の業務ロジック。
type Service struct {
	store         Store
	google        GoogleClient
	encryptionKey []byte
	now           func() time.Time
}

func NewService(store Store, google GoogleClient, encryptionKey []byte) *Service {
	return &Service{
		store:         store,
		google:        google,
		encryptionKey: encryptionKey,
		now:           time.Now,
	}
}

// StartGoogleLogin はstate・nonce・PKCEのcode_verifierを生成して保存し、
// Googleの認可URLを返す。
func (s *Service) StartGoogleLogin(ctx context.Context) (LoginStart, error) {
	state, err := newRandomToken()
	if err != nil {
		return LoginStart{}, err
	}
	nonce, err := newRandomToken()
	if err != nil {
		return LoginStart{}, err
	}
	codeVerifier, err := newRandomToken()
	if err != nil {
		return LoginStart{}, err
	}

	encryptedVerifier, err := encrypt(s.encryptionKey, codeVerifier)
	if err != nil {
		return LoginStart{}, fmt.Errorf("failed to encrypt code verifier: %w", err)
	}

	expiresAt := s.now().Add(OAuthTransactionTTL)
	if err := s.store.CreateOAuthTransaction(ctx, OAuthTransaction{
		Provider:              ProviderGoogle,
		StateHash:             hashToken(state),
		NonceHash:             hashToken(nonce),
		CodeVerifierEncrypted: encryptedVerifier,
		ExpiresAt:             expiresAt,
	}); err != nil {
		return LoginStart{}, err
	}

	return LoginStart{
		AuthURL:   s.google.AuthCodeURL(state, nonce, codeVerifier),
		State:     state,
		ExpiresAt: expiresAt,
	}, nil
}

// HandleGoogleCallback はstateを検証し、認可コードをトークンに交換してID Tokenを検証する。
// 登録済みユーザーにはRefresh Tokenを、未登録ユーザーには登録用セッションを発行する。
//
// stateCookieは認証開始時にブラウザへ保存したstate。クエリのstateと一致しない場合は拒否する。
func (s *Service) HandleGoogleCallback(ctx context.Context, state, stateCookie, code string) (CallbackResult, error) {
	if state == "" || stateCookie == "" || !equalHash(state, stateCookie) {
		return CallbackResult{}, ErrInvalidOAuthState
	}
	if code == "" {
		return CallbackResult{}, ErrOAuthFailed
	}

	// stateは一度だけ使用できる。
	tx, err := s.store.ConsumeOAuthTransaction(ctx, ProviderGoogle, hashToken(state), s.now())
	if errors.Is(err, ErrNotFound) {
		return CallbackResult{}, ErrInvalidOAuthState
	}
	if err != nil {
		return CallbackResult{}, err
	}

	codeVerifier, err := decrypt(s.encryptionKey, tx.CodeVerifierEncrypted)
	if err != nil {
		return CallbackResult{}, fmt.Errorf("failed to decrypt code verifier: %w", err)
	}

	identity, err := s.google.ExchangeAndVerify(ctx, code, codeVerifier)
	switch {
	case errors.Is(err, errTokenExchange):
		return CallbackResult{}, ErrOAuthFailed
	case err != nil:
		return CallbackResult{}, fmt.Errorf("%w: %v", ErrInvalidIDToken, err)
	}

	if err := s.validateIdentity(identity, tx.NonceHash); err != nil {
		return CallbackResult{}, err
	}

	viewerID, err := s.store.FindViewerIDByIdentity(ctx, ProviderGoogle, identity.Subject)
	switch {
	case errors.Is(err, ErrNotFound):
		return s.issueRegistrationSession(ctx, identity.Subject)
	case err != nil:
		return CallbackResult{}, err
	default:
		return s.issueRefreshToken(ctx, viewerID)
	}
}

// validateIdentity はgo-oidcが検証しないiatとnonce、subの形式を検証する。
func (s *Service) validateIdentity(identity GoogleIdentity, nonceHash string) error {
	if identity.IssuedAt.IsZero() || identity.IssuedAt.After(s.now().Add(clockSkew)) {
		return fmt.Errorf("%w: invalid iat", ErrInvalidIDToken)
	}
	if identity.Nonce == "" || !equalHash(hashToken(identity.Nonce), nonceHash) {
		return fmt.Errorf("%w: nonce mismatch", ErrInvalidIDToken)
	}
	if identity.Subject == "" || len(identity.Subject) > maxProviderUserIDLength {
		return fmt.Errorf("%w: invalid sub", ErrInvalidIDToken)
	}
	return nil
}

func (s *Service) issueRegistrationSession(ctx context.Context, providerUserID string) (CallbackResult, error) {
	token, err := newRandomToken()
	if err != nil {
		return CallbackResult{}, err
	}

	expiresAt := s.now().Add(RegistrationSessionTTL)
	if err := s.store.CreateRegistrationSession(ctx, RegistrationSession{
		TokenHash:      hashToken(token),
		Provider:       ProviderGoogle,
		ProviderUserID: providerUserID,
		ExpiresAt:      expiresAt,
	}); err != nil {
		return CallbackResult{}, err
	}

	return CallbackResult{Kind: CallbackRegistration, Token: token, ExpiresAt: expiresAt}, nil
}

func (s *Service) issueRefreshToken(ctx context.Context, viewerID string) (CallbackResult, error) {
	token, err := newRandomToken()
	if err != nil {
		return CallbackResult{}, err
	}

	expiresAt := s.now().Add(RefreshTokenTTL)
	if err := s.store.CreateRefreshToken(ctx, RefreshToken{
		ViewerID:  viewerID,
		TokenHash: hashToken(token),
		ExpiresAt: expiresAt,
	}); err != nil {
		return CallbackResult{}, err
	}

	return CallbackResult{Kind: CallbackLogin, Token: token, ExpiresAt: expiresAt}, nil
}
