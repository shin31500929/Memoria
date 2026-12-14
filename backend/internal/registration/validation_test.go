package registration

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func TestValidateUsername(t *testing.T) {
	tests := []struct {
		name     string
		username string
		wantErr  bool
	}{
		{"ascii", "shin", false},
		{"japanese", "しん", false},
		{"inner space", "shin tanaka", false},
		{"30 characters", strings.Repeat("あ", 30), false},
		{"empty", "", true},
		{"spaces only", "   ", true},
		{"leading space", " shin", true},
		{"trailing full-width space", "shin　", true},
		{"31 characters", strings.Repeat("あ", 31), true},
		{"control character", "shin\n", true},
		{"invalid utf8", string([]byte{0xff}), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUsername(tt.username)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateUsername(%q) error = %v, wantErr %v", tt.username, err, tt.wantErr)
			}
		})
	}
}

func TestNormalizeInvitationCode(t *testing.T) {
	tests := []struct {
		input   string
		want    string
		wantErr bool
	}{
		{"AB23CD45", "AB23CD45", false},
		{"  ab23 cd45 ", "AB23CD45", false},
		{"AB23-CD45", "AB23CD45", false},
		{"AB23CD4", "", true},   // 7文字
		{"AB23CD456", "", true}, // 9文字
		{"AB23CD40", "", true},  // 使用しない文字（0）
		{"AB23CD4O", "", true},  // 使用しない文字（O）
		{"AB23CD4;", "", true},  // 記号
		{"ＡB23CD45", "", true},  // 全角
		{"", "", true},
	}

	for _, tt := range tests {
		got, err := NormalizeInvitationCode(tt.input)
		if tt.wantErr {
			if !errors.Is(err, ErrInvalidInvitationCode) {
				t.Errorf("NormalizeInvitationCode(%q) error = %v, want ErrInvalidInvitationCode", tt.input, err)
			}
			continue
		}
		if err != nil || got != tt.want {
			t.Errorf("NormalizeInvitationCode(%q) = %q, %v; want %q", tt.input, got, err, tt.want)
		}
	}
}

func TestGenerateInvitationCode(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		code, err := GenerateInvitationCode()
		if err != nil {
			t.Fatal(err)
		}
		if len(code) != 8 {
			t.Fatalf("code = %q, want 8 characters", code)
		}
		if !strings.ContainsAny(code, invitationLetters) || !strings.ContainsAny(code, invitationDigits) {
			t.Fatalf("code = %q, must contain both letters and digits", code)
		}
		normalized, err := NormalizeInvitationCode(code)
		if err != nil || normalized != code {
			t.Fatalf("generated code %q must be valid: %v", code, err)
		}
		if seen[code] {
			t.Fatalf("duplicate code %q", code)
		}
		seen[code] = true
	}
}

func TestHashInvitationCodeIsDeterministicAndNotPlaintext(t *testing.T) {
	secret := []byte(strings.Repeat("s", 32))
	a := HashInvitationCode(secret, "AB23CD45")
	if a != HashInvitationCode(secret, "AB23CD45") {
		t.Error("hash must be deterministic")
	}
	if strings.Contains(a, "AB23") || a == HashInvitationCode(secret, "AB23CD46") {
		t.Error("hash must not contain the code and must differ per code")
	}
	// 秘密鍵が異なれば別のハッシュになる（DBだけでは総当たりできない）。
	if a == HashInvitationCode([]byte(strings.Repeat("t", 32)), "AB23CD45") {
		t.Error("hash must depend on the secret")
	}
}

func TestLoadInvitationSecretFromEnv(t *testing.T) {
	t.Setenv("INVITATION_CODE_SECRET", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if secret, err := LoadInvitationSecretFromEnv(); err != nil || len(secret) != 32 {
		t.Fatalf("LoadInvitationSecretFromEnv() = %d bytes, %v", len(secret), err)
	}

	for _, v := range []string{"", "not base64!", base64.StdEncoding.EncodeToString(make([]byte, 16))} {
		t.Setenv("INVITATION_CODE_SECRET", v)
		if _, err := LoadInvitationSecretFromEnv(); err == nil {
			t.Errorf("LoadInvitationSecretFromEnv(%q) error = nil", v)
		}
	}
}
