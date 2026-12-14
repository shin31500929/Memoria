package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	googleIssuer  = "https://accounts.google.com"
	googleJWKSURL = "https://www.googleapis.com/oauth2/v3/certs"
)

// GoogleIdentity はID Tokenの検証により確認できたGoogleアカウント情報。
type GoogleIdentity struct {
	// Subject はGoogleアカウントの不変ID（sub）。provider_user_idとして使用する。
	Subject string
	Nonce   string
	// IssuedAt はID Tokenの発行時刻（iat）。
	IssuedAt time.Time
}

// GoogleClient はGoogleとの通信（認可URL生成・トークン交換・ID Token検証）を担う。
type GoogleClient interface {
	AuthCodeURL(state, nonce, codeVerifier string) string
	// ExchangeAndVerify は認可コードをトークンに交換し、ID Tokenの署名・iss・aud・expを検証する。
	ExchangeAndVerify(ctx context.Context, code, codeVerifier string) (GoogleIdentity, error)
}

var (
	errTokenExchange   = errors.New("google: token exchange failed")
	errIDTokenMissing  = errors.New("google: id_token missing")
	errIDTokenRejected = errors.New("google: id_token verification failed")
)

type googleClient struct {
	oauth    *oauth2.Config
	verifier *oidc.IDTokenVerifier
}

// GoogleEndpoints はテスト時にGoogleのエンドポイントを差し替えるための設定。
type GoogleEndpoints struct {
	OAuth2  oauth2.Endpoint
	Issuer  string
	JWKSURL string
}

// DefaultGoogleEndpoints は本番のGoogleエンドポイント。
func DefaultGoogleEndpoints() GoogleEndpoints {
	return GoogleEndpoints{
		// golang.org/x/oauth2/google.Endpoint と同じ値。GCP向けの依存を避けるため直接定義する。
		OAuth2: oauth2.Endpoint{
			AuthURL:   "https://accounts.google.com/o/oauth2/auth",
			TokenURL:  "https://oauth2.googleapis.com/token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
		Issuer:  googleIssuer,
		JWKSURL: googleJWKSURL,
	}
}

// NewGoogleClient はGoogleClientを生成する。
// 公開鍵はJWKSから取得してキャッシュし、未知のkidを受け取った場合は再取得する（鍵ローテーション対応）。
func NewGoogleClient(ctx context.Context, cfg Config, endpoints GoogleEndpoints) GoogleClient {
	keySet := oidc.NewRemoteKeySet(ctx, endpoints.JWKSURL)
	return &googleClient{
		oauth: &oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cfg.GoogleRedirectURL,
			Endpoint:     endpoints.OAuth2,
			// 本人確認に必要なsubのみを利用するため、openidスコープのみを要求する。
			Scopes: []string{oidc.ScopeOpenID},
		},
		verifier: oidc.NewVerifier(endpoints.Issuer, keySet, &oidc.Config{
			ClientID: cfg.GoogleClientID,
		}),
	}
}

func (g *googleClient) AuthCodeURL(state, nonce, codeVerifier string) string {
	return g.oauth.AuthCodeURL(
		state,
		oidc.Nonce(nonce),
		oauth2.S256ChallengeOption(codeVerifier),
	)
}

func (g *googleClient) ExchangeAndVerify(ctx context.Context, code, codeVerifier string) (GoogleIdentity, error) {
	token, err := g.oauth.Exchange(ctx, code, oauth2.VerifierOption(codeVerifier))
	if err != nil {
		// エラー内容にはトークンエンドポイントの応答が含まれるため、呼び出し元へは種別のみ返す。
		return GoogleIdentity{}, errTokenExchange
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return GoogleIdentity{}, errIDTokenMissing
	}

	idToken, err := g.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return GoogleIdentity{}, fmt.Errorf("%w: %v", errIDTokenRejected, err)
	}

	return GoogleIdentity{
		Subject:  idToken.Subject,
		Nonce:    idToken.Nonce,
		IssuedAt: idToken.IssuedAt,
	}, nil
}
