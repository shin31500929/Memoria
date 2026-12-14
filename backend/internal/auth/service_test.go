package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"golang.org/x/oauth2"
)

const (
	testClientID = "test-client-id.apps.googleusercontent.com"
	testCode     = "valid-authorization-code"
	testSubject  = "112233445566778899"
)

// memoryStore はテスト用のインメモリStore。
type memoryStore struct {
	mu                   sync.Mutex
	transactions         map[string]*storedTransaction
	identities           map[string]string // provider/sub -> viewerID
	registrationSessions []RegistrationSession
	refreshTokens        []RefreshToken
}

type storedTransaction struct {
	OAuthTransaction
	consumed bool
}

func newMemoryStore() *memoryStore {
	return &memoryStore{
		transactions: map[string]*storedTransaction{},
		identities:   map[string]string{},
	}
}

func (m *memoryStore) CreateOAuthTransaction(_ context.Context, tx OAuthTransaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.transactions[tx.StateHash] = &storedTransaction{OAuthTransaction: tx}
	return nil
}

func (m *memoryStore) ConsumeOAuthTransaction(_ context.Context, provider, stateHash string, now time.Time) (OAuthTransaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	tx, ok := m.transactions[stateHash]
	if !ok || tx.consumed || tx.Provider != provider || !tx.ExpiresAt.After(now) {
		return OAuthTransaction{}, ErrNotFound
	}
	tx.consumed = true
	return tx.OAuthTransaction, nil
}

func (m *memoryStore) FindViewerIDByIdentity(_ context.Context, provider, providerUserID string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	viewerID, ok := m.identities[provider+"/"+providerUserID]
	if !ok {
		return "", ErrNotFound
	}
	return viewerID, nil
}

func (m *memoryStore) CreateRegistrationSession(_ context.Context, s RegistrationSession) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.registrationSessions = append(m.registrationSessions, s)
	return nil
}

func (m *memoryStore) CreateRefreshToken(_ context.Context, t RefreshToken) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refreshTokens = append(m.refreshTokens, t)
	return nil
}

// fakeGoogle はGoogleのトークンエンドポイントとJWKSを模擬する。
type fakeGoogle struct {
	t      *testing.T
	server *httptest.Server
	key    *rsa.PrivateKey

	mu            sync.Mutex
	codeChallenge string
	nonce         string
	// claimsOverride はID Tokenのクレームを書き換える。
	claimsOverride func(claims map[string]any)
	// signingKey が設定されている場合、JWKSに公開していない鍵で署名する。
	signingKey *rsa.PrivateKey
}

func newFakeGoogle(t *testing.T) *fakeGoogle {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeGoogle{t: t, key: key}

	mux := http.NewServeMux()
	mux.HandleFunc("/certs", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{
			Key: &key.PublicKey, KeyID: "test-key", Algorithm: string(jose.RS256), Use: "sig",
		}}})
	})
	mux.HandleFunc("/token", f.handleToken)
	f.server = httptest.NewServer(mux)
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeGoogle) endpoints() GoogleEndpoints {
	return GoogleEndpoints{
		OAuth2: oauth2.Endpoint{
			AuthURL:   f.server.URL + "/auth",
			TokenURL:  f.server.URL + "/token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
		Issuer:  f.server.URL,
		JWKSURL: f.server.URL + "/certs",
	}
}

// rememberAuthRequest は認可URLのパラメータを記録する（Google側の認可画面の代わり）。
func (f *fakeGoogle) rememberAuthRequest(authURL string) {
	u, err := url.Parse(authURL)
	if err != nil {
		f.t.Fatal(err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.codeChallenge = u.Query().Get("code_challenge")
	f.nonce = u.Query().Get("nonce")
}

func (f *fakeGoogle) handleToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	// PKCE: code_verifierのS256がcode_challengeと一致することを確認する。
	sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	if r.PostForm.Get("code") != testCode || challenge != f.codeChallenge {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
		return
	}

	now := time.Now()
	claims := map[string]any{
		"iss":   f.server.URL,
		"aud":   testClientID,
		"sub":   testSubject,
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
		"nonce": f.nonce,
	}
	if f.claimsOverride != nil {
		f.claimsOverride(claims)
	}

	signingKey := f.key
	if f.signingKey != nil {
		signingKey = f.signingKey
	}
	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.RS256, Key: signingKey},
		(&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", "test-key"),
	)
	if err != nil {
		f.t.Fatal(err)
	}
	payload, _ := json.Marshal(claims)
	jws, err := signer.Sign(payload)
	if err != nil {
		f.t.Fatal(err)
	}
	idToken, _ := jws.CompactSerialize()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"access_token": "google-access-token",
		"token_type":   "Bearer",
		"expires_in":   3600,
		"id_token":     idToken,
	})
}

type testEnv struct {
	service *Service
	store   *memoryStore
	google  *fakeGoogle
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	google := newFakeGoogle(t)
	store := newMemoryStore()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	cfg := Config{
		GoogleClientID:     testClientID,
		GoogleClientSecret: "test-secret",
		GoogleRedirectURL:  "http://localhost:8080/api/v1/auth/google/callback",
	}
	client := NewGoogleClient(context.Background(), cfg, google.endpoints())
	return &testEnv{
		service: NewService(store, client, key),
		store:   store,
		google:  google,
	}
}

// start は認証開始とGoogle側の認可までを行い、stateを返す。
func (e *testEnv) start(t *testing.T) string {
	t.Helper()
	start, err := e.service.StartGoogleLogin(context.Background())
	if err != nil {
		t.Fatalf("StartGoogleLogin() error = %v", err)
	}
	e.google.rememberAuthRequest(start.AuthURL)
	return start.State
}

func TestStartGoogleLoginBuildsSecureAuthURL(t *testing.T) {
	env := newTestEnv(t)

	start, err := env.service.StartGoogleLogin(context.Background())
	if err != nil {
		t.Fatalf("StartGoogleLogin() error = %v", err)
	}

	u, err := url.Parse(start.AuthURL)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()

	checks := map[string]string{
		"client_id":             testClientID,
		"response_type":         "code",
		"scope":                 "openid",
		"state":                 start.State,
		"code_challenge_method": "S256",
	}
	for k, want := range checks {
		if got := q.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if q.Get("nonce") == "" || q.Get("code_challenge") == "" {
		t.Error("nonce and code_challenge must be set")
	}

	// DBには平文ではなくハッシュと暗号化済みの値のみを保存する。
	tx, ok := env.store.transactions[hashToken(start.State)]
	if !ok {
		t.Fatal("oauth transaction was not stored by state hash")
	}
	if tx.NonceHash != hashToken(q.Get("nonce")) {
		t.Error("nonce hash mismatch")
	}
	if tx.CodeVerifierEncrypted == "" {
		t.Error("code verifier must be stored encrypted")
	}
	if !start.ExpiresAt.Equal(tx.ExpiresAt) {
		t.Error("expiry mismatch")
	}
}

func TestHandleGoogleCallbackExistingViewerLogsIn(t *testing.T) {
	env := newTestEnv(t)
	env.store.identities[ProviderGoogle+"/"+testSubject] = "viewer-uuid"
	state := env.start(t)

	result, err := env.service.HandleGoogleCallback(context.Background(), state, state, testCode)
	if err != nil {
		t.Fatalf("HandleGoogleCallback() error = %v", err)
	}

	if result.Kind != CallbackLogin {
		t.Fatalf("Kind = %v, want CallbackLogin", result.Kind)
	}
	if len(env.store.refreshTokens) != 1 {
		t.Fatalf("refresh tokens = %d, want 1", len(env.store.refreshTokens))
	}
	stored := env.store.refreshTokens[0]
	if stored.ViewerID != "viewer-uuid" {
		t.Errorf("ViewerID = %q", stored.ViewerID)
	}
	if stored.TokenHash != hashToken(result.Token) || stored.TokenHash == result.Token {
		t.Error("refresh token must be stored as hash")
	}
	if len(env.store.registrationSessions) != 0 {
		t.Error("registration session must not be issued for existing viewer")
	}
}

func TestHandleGoogleCallbackNewUserStartsRegistration(t *testing.T) {
	env := newTestEnv(t)
	state := env.start(t)

	result, err := env.service.HandleGoogleCallback(context.Background(), state, state, testCode)
	if err != nil {
		t.Fatalf("HandleGoogleCallback() error = %v", err)
	}

	if result.Kind != CallbackRegistration {
		t.Fatalf("Kind = %v, want CallbackRegistration", result.Kind)
	}
	if len(env.store.registrationSessions) != 1 {
		t.Fatalf("registration sessions = %d, want 1", len(env.store.registrationSessions))
	}
	s := env.store.registrationSessions[0]
	if s.Provider != ProviderGoogle || s.ProviderUserID != testSubject {
		t.Errorf("session identity = %s/%s", s.Provider, s.ProviderUserID)
	}
	if s.TokenHash != hashToken(result.Token) {
		t.Error("registration token must be stored as hash")
	}
	if got := time.Until(s.ExpiresAt); got > RegistrationSessionTTL || got < RegistrationSessionTTL-time.Minute {
		t.Errorf("registration session ttl = %v", got)
	}
	if len(env.store.refreshTokens) != 0 {
		t.Error("login session must not be issued before registration")
	}
}

func TestHandleGoogleCallbackRejectsInvalidState(t *testing.T) {
	tests := []struct {
		name        string
		state       func(valid string) string
		stateCookie func(valid string) string
	}{
		{"cookie mismatch", func(v string) string { return v }, func(string) string { return "other" }},
		{"missing cookie", func(v string) string { return v }, func(string) string { return "" }},
		{"missing state", func(string) string { return "" }, func(v string) string { return v }},
		{"unknown state", func(string) string { return "unknown" }, func(string) string { return "unknown" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv(t)
			valid := env.start(t)

			_, err := env.service.HandleGoogleCallback(context.Background(), tt.state(valid), tt.stateCookie(valid), testCode)
			if !errors.Is(err, ErrInvalidOAuthState) {
				t.Fatalf("error = %v, want ErrInvalidOAuthState", err)
			}
		})
	}
}

func TestHandleGoogleCallbackStateIsSingleUse(t *testing.T) {
	env := newTestEnv(t)
	state := env.start(t)

	if _, err := env.service.HandleGoogleCallback(context.Background(), state, state, testCode); err != nil {
		t.Fatalf("first callback error = %v", err)
	}
	_, err := env.service.HandleGoogleCallback(context.Background(), state, state, testCode)
	if !errors.Is(err, ErrInvalidOAuthState) {
		t.Fatalf("second callback error = %v, want ErrInvalidOAuthState", err)
	}
}

func TestHandleGoogleCallbackRejectsExpiredState(t *testing.T) {
	env := newTestEnv(t)
	state := env.start(t)
	env.service.now = func() time.Time { return time.Now().Add(OAuthTransactionTTL + time.Second) }

	_, err := env.service.HandleGoogleCallback(context.Background(), state, state, testCode)
	if !errors.Is(err, ErrInvalidOAuthState) {
		t.Fatalf("error = %v, want ErrInvalidOAuthState", err)
	}
}

func TestHandleGoogleCallbackTokenExchangeFailure(t *testing.T) {
	env := newTestEnv(t)
	state := env.start(t)

	_, err := env.service.HandleGoogleCallback(context.Background(), state, state, "wrong-code")
	if !errors.Is(err, ErrOAuthFailed) {
		t.Fatalf("error = %v, want ErrOAuthFailed", err)
	}
}

func TestHandleGoogleCallbackMissingCode(t *testing.T) {
	env := newTestEnv(t)
	state := env.start(t)

	_, err := env.service.HandleGoogleCallback(context.Background(), state, state, "")
	if !errors.Is(err, ErrOAuthFailed) {
		t.Fatalf("error = %v, want ErrOAuthFailed", err)
	}
}

func TestHandleGoogleCallbackRejectsInvalidIDToken(t *testing.T) {
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		override   func(claims map[string]any)
		signingKey *rsa.PrivateKey
	}{
		{name: "nonce mismatch", override: func(c map[string]any) { c["nonce"] = "attacker-nonce" }},
		{name: "missing nonce", override: func(c map[string]any) { delete(c, "nonce") }},
		{name: "wrong audience", override: func(c map[string]any) { c["aud"] = "other-client" }},
		{name: "wrong issuer", override: func(c map[string]any) { c["iss"] = "https://evil.example.com" }},
		{name: "expired", override: func(c map[string]any) { c["exp"] = time.Now().Add(-time.Minute).Unix() }},
		{name: "issued in future", override: func(c map[string]any) { c["iat"] = time.Now().Add(time.Hour).Unix() }},
		{name: "missing iat", override: func(c map[string]any) { delete(c, "iat") }},
		{name: "missing sub", override: func(c map[string]any) { delete(c, "sub") }},
		{name: "unknown signing key", signingKey: otherKey},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv(t)
			env.google.claimsOverride = tt.override
			env.google.signingKey = tt.signingKey
			state := env.start(t)

			_, err := env.service.HandleGoogleCallback(context.Background(), state, state, testCode)
			if !errors.Is(err, ErrInvalidIDToken) {
				t.Fatalf("error = %v, want ErrInvalidIDToken", err)
			}
			if len(env.store.refreshTokens)+len(env.store.registrationSessions) != 0 {
				t.Error("no session must be issued for an invalid id token")
			}
		})
	}
}
