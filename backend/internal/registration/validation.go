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

	// 招待コードの文字種。紛らわしい文字（0/O、1/I/L、U）を除いた30文字。
	invitationAlphabet = "ABCDEFGHJKMNPQRSTVWXYZ23456789"
	// 招待コードの文字数（区切りを除く）。
	invitationCodeLength = 16
	// 招待コードの表示用区切り間隔。
	invitationGroupSize = 4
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

// GenerateInvitationCode は新しい招待コードを生成する。
// 戻り値は表示用（XXXX-XXXX-XXXX-XXXX）。約78bitのエントロピーを持つ。
func GenerateInvitationCode() (string, error) {
	n := len(invitationAlphabet)
	// モジュロバイアスを避けるため、alphabetの倍数未満の値のみ使用する。
	limit := 256 - (256 % n)

	code := make([]byte, 0, invitationCodeLength)
	buf := make([]byte, 32)
	for len(code) < invitationCodeLength {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for _, v := range buf {
			if int(v) < limit && len(code) < invitationCodeLength {
				code = append(code, invitationAlphabet[int(v)%n])
			}
		}
	}

	groups := make([]string, 0, invitationCodeLength/invitationGroupSize)
	for i := 0; i < len(code); i += invitationGroupSize {
		groups = append(groups, string(code[i:i+invitationGroupSize]))
	}
	return strings.Join(groups, "-"), nil
}
