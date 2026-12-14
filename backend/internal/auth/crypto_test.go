package auth

import (
	"bytes"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key := bytes.Repeat([]byte{1}, 32)

	encrypted, err := encrypt(key, "code-verifier")
	if err != nil {
		t.Fatal(err)
	}
	if encrypted == "code-verifier" {
		t.Fatal("value must be encrypted")
	}

	got, err := decrypt(key, encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if got != "code-verifier" {
		t.Errorf("decrypt() = %q", got)
	}
}

func TestDecryptRejectsWrongKey(t *testing.T) {
	encrypted, err := encrypt(bytes.Repeat([]byte{1}, 32), "code-verifier")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decrypt(bytes.Repeat([]byte{2}, 32), encrypted); err == nil {
		t.Fatal("decrypt() with wrong key must fail")
	}
}

func TestNewRandomTokenIsUnique(t *testing.T) {
	a, err := newRandomToken()
	if err != nil {
		t.Fatal(err)
	}
	b, err := newRandomToken()
	if err != nil {
		t.Fatal(err)
	}
	if a == b || len(a) < 43 {
		t.Errorf("tokens must be unique and at least 256 bits: %q %q", a, b)
	}
}
