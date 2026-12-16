package auth

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const (
	// AccessTokenTTL はAccess Tokenの有効期限。短くし、Refresh Tokenで更新する。
	AccessTokenTTL = 15 * time.Minute

	accessTokenIssuer   = "memoria"
	accessTokenAudience = "memoria-api"

	// MinAccessTokenSecretBytes はAccess Token署名鍵の最小バイト数。
	MinAccessTokenSecretBytes = 32
)

// ErrInvalidAccessToken はAccess Tokenが不正または期限切れであることを表す。
var ErrInvalidAccessToken = errors.New("auth: invalid access token")

// TokenIssuer はAccess Token（HS256署名のJWT）の発行と検証を行う。
type TokenIssuer struct {
	secret []byte
	now    func() time.Time
}

func NewTokenIssuer(secret []byte) *TokenIssuer {
	return &TokenIssuer{secret: secret, now: time.Now}
}

// LoadAccessTokenSecretFromEnv は環境変数 ACCESS_TOKEN_SECRET（base64）から署名鍵を読み込む。
func LoadAccessTokenSecretFromEnv() ([]byte, error) {
	raw := os.Getenv("ACCESS_TOKEN_SECRET")
	if raw == "" {
		return nil, errors.New("ACCESS_TOKEN_SECRET is required")
	}
	secret, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, errors.New("ACCESS_TOKEN_SECRET must be base64 encoded")
	}
	if len(secret) < MinAccessTokenSecretBytes {
		return nil, fmt.Errorf("ACCESS_TOKEN_SECRET must be at least %d bytes", MinAccessTokenSecretBytes)
	}
	return secret, nil
}

// Issue はViewerのAccess Tokenを発行する。
func (t *TokenIssuer) Issue(viewerID string) (string, time.Time, error) {
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.HS256, Key: t.secret},
		(&jose.SignerOptions{}).WithType("JWT"))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to create signer: %w", err)
	}

	now := t.now()
	expiresAt := now.Add(AccessTokenTTL)
	token, err := jwt.Signed(signer).Claims(jwt.Claims{
		Issuer:    accessTokenIssuer,
		Audience:  jwt.Audience{accessTokenAudience},
		Subject:   viewerID,
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		Expiry:    jwt.NewNumericDate(expiresAt),
	}).Serialize()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to sign access token: %w", err)
	}
	return token, expiresAt, nil
}

// Verify はAccess Tokenの署名・発行者・有効期限を検証し、ViewerのIDを返す。
func (t *TokenIssuer) Verify(token string) (string, error) {
	parsed, err := jwt.ParseSigned(token, []jose.SignatureAlgorithm{jose.HS256})
	if err != nil {
		return "", ErrInvalidAccessToken
	}
	var claims jwt.Claims
	if err := parsed.Claims(t.secret, &claims); err != nil {
		return "", ErrInvalidAccessToken
	}
	if err := claims.ValidateWithLeeway(jwt.Expected{
		Issuer:      accessTokenIssuer,
		AnyAudience: jwt.Audience{accessTokenAudience},
		Time:        t.now(),
	}, 0); err != nil {
		return "", ErrInvalidAccessToken
	}
	if claims.Subject == "" {
		return "", ErrInvalidAccessToken
	}
	return claims.Subject, nil
}
