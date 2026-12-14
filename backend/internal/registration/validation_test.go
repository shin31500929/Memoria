package registration

import (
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
		{"ABCD-EFGH-JKMN-PQRS", "ABCDEFGHJKMNPQRS", false},
		{"  abcd efgh jkmn pqrs ", "ABCDEFGHJKMNPQRS", false},
		{"abcdefghjkmnpqrs", "ABCDEFGHJKMNPQRS", false},
		{"ABCD-EFGH-JKMN", "", true},        // 短い
		{"ABCD-EFGH-JKMN-PQRS-T", "", true}, // 長い
		{"ABCD-EFGH-JKMN-PQR0", "", true},   // 使用しない文字
		{"ABCD-EFGH-JKMN-PQR;", "", true},   // 記号
		{"ＡBCD-EFGH-JKMN-PQRS", "", true},   // 全角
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
	for i := 0; i < 100; i++ {
		code, err := GenerateInvitationCode()
		if err != nil {
			t.Fatal(err)
		}
		if len(code) != 19 || strings.Count(code, "-") != 3 {
			t.Fatalf("code = %q, want XXXX-XXXX-XXXX-XXXX", code)
		}
		normalized, err := NormalizeInvitationCode(code)
		if err != nil {
			t.Fatalf("generated code %q must be valid: %v", code, err)
		}
		if seen[normalized] {
			t.Fatalf("duplicate code %q", code)
		}
		seen[normalized] = true
	}
}

func TestHashInvitationCodeIsDeterministicAndNotPlaintext(t *testing.T) {
	a := HashInvitationCode("ABCDEFGHJKMNPQRS")
	if a != HashInvitationCode("ABCDEFGHJKMNPQRS") {
		t.Error("hash must be deterministic")
	}
	if strings.Contains(a, "ABCD") || a == HashInvitationCode("ABCDEFGHJKMNPQRT") {
		t.Error("hash must not contain the code and must differ per code")
	}
}
