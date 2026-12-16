package album

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"strconv"
	"time"
)

// FilePathPrefix は写真配信APIのパス。
const FilePathPrefix = "/api/v1/files/"

// URLSigner は写真の署名付きURLを発行・検証する。
// <img>タグや花束画像の合成（canvas）からAuthorizationヘッダーなしで読み込めるよう、
// 参加者にだけ有効期限付きのURLを渡す。
type URLSigner struct {
	key []byte
	now func() time.Time
}

func NewURLSigner(secret []byte) *URLSigner {
	// Access Tokenの署名鍵から用途別の鍵を派生させる。
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("memoria-file-url-v1"))
	return &URLSigner{key: mac.Sum(nil), now: time.Now}
}

func (s *URLSigner) sign(key string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(key + "\n" + strconv.FormatInt(exp, 10)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// URL は1〜2時間有効な署名付きURLを返す。同じ1時間の間は同じURLになり、ブラウザでキャッシュできる。
func (s *URLSigner) URL(key string) string {
	exp := s.now().Truncate(time.Hour).Add(2 * time.Hour).Unix()
	q := url.Values{}
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("sig", s.sign(key, exp))
	return FilePathPrefix + key + "?" + q.Encode()
}

// Verify は署名と有効期限を検証する。
func (s *URLSigner) Verify(key, expRaw, sig string) bool {
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil || s.now().Unix() > exp {
		return false
	}
	return hmac.Equal([]byte(s.sign(key, exp)), []byte(sig))
}
