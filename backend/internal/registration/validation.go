package registration

import (
	"crypto/rand"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxUsernameLength はviewers.usernameの最大文字数（VARCHAR(30)）。
	MaxUsernameLength = 30

	// 招待コードに使用する英字と数字。読み間違えやすい文字（O/0、I/1/L、U/V）を除く。
	invitationLetters = "ABCDEFGHJKMNPQRSTWXYZ"
	invitationDigits  = "23456789"
	// 招待コードの文字種（英大文字＋数字の29文字）。
	invitationAlphabet = invitationLetters + invitationDigits
	// 招待コードの文字数。
	invitationCodeLength = 8
)

var (
	ErrInvalidUsername       = errors.New("registration: invalid username")
	ErrInvalidInvitationCode = errors.New("registration: invalid invitation code format")
)

// ValidateUsername はユーザー名の形式を検証する。DBのCHECK制約と同じ条件をBackendでも確認する。
//   - 1〜30文字
//   - 空白のみは不可
//   - 前後に空白を含めない
//   - 制御文字を含めない
func ValidateUsername(username string) error {
	if !utf8.ValidString(username) {
		return ErrInvalidUsername
	}
	length := utf8.RuneCountInString(username)
	if length == 0 || length > MaxUsernameLength {
		return ErrInvalidUsername
	}
	if strings.TrimSpace(username) != username {
		return ErrInvalidUsername
	}
	for _, r := range username {
		if unicode.IsControl(r) {
			return ErrInvalidUsername
		}
	}
	return nil
}

// NormalizeInvitationCode は入力された招待コードを正規化する。
// 前後の空白・区切り文字（ハイフン・空白）を除去し、大文字に揃える。
// 正規化後は英大文字と数字からなる8文字でなければならない。
func NormalizeInvitationCode(code string) (string, error) {
	var b strings.Builder
	for _, r := range strings.TrimSpace(code) {
		switch {
		case r == '-' || r == ' ':
			continue
		case r < utf8.RuneSelf && strings.ContainsRune(invitationAlphabet, unicode.ToUpper(r)):
			b.WriteRune(unicode.ToUpper(r))
		default:
			return "", ErrInvalidInvitationCode
		}
	}
	if b.Len() != invitationCodeLength {
		return "", ErrInvalidInvitationCode
	}
	return b.String(), nil
}

// GenerateInvitationCode は新しい招待コード（英大文字と数字からなる8文字）を生成する。
// 英字と数字をそれぞれ1文字以上含む。
func GenerateInvitationCode() (string, error) {
	for {
		code, err := randomString(invitationAlphabet, invitationCodeLength)
		if err != nil {
			return "", err
		}
		if strings.ContainsAny(code, invitationLetters) && strings.ContainsAny(code, invitationDigits) {
			return code, nil
		}
	}
}

// randomString はalphabetから一様にlength文字を選んだ文字列を返す。
func randomString(alphabet string, length int) (string, error) {
	n := len(alphabet)
	// モジュロバイアスを避けるため、alphabetの倍数未満の値のみ使用する。
	limit := 256 - (256 % n)

	out := make([]byte, 0, length)
	buf := make([]byte, 32)
	for len(out) < length {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for _, v := range buf {
			if int(v) < limit && len(out) < length {
				out = append(out, alphabet[int(v)%n])
			}
		}
	}
	return string(out), nil
}
