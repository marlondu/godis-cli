package core

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestEncryptRoundTrip(t *testing.T) {
	tests := []string{
		"short",
		"I love you so how much you will never know",
		strings.Repeat("x", 100),
		"密码 with 中文 and symbols !@#$%^&*()",
	}
	for _, text := range tests {
		enc := Encrypt(text)
		if enc == "" {
			t.Fatalf("Encrypt(%q) returned empty", text)
		}
		if got := Decrypt(enc); got != text {
			t.Errorf("Decrypt(Encrypt(%q)) = %q", text, got)
		}
	}
}

func TestEncryptKnownVector(t *testing.T) {
	// Produced by the original implementation with the original key and IV.
	const plain = "I love you so how much you will never know"
	const want = "dn59CF4QjkBhwuTYuPnnt2o/o14Vz3vR3pl2/waF6mY+BEQTUgDM3tV/jQiu0Bf+"
	if got := Encrypt(plain); got != want {
		t.Errorf("Encrypt(%q) = %q, want %q", plain, got, want)
	}
	if got := Decrypt(want); got != plain {
		t.Errorf("Decrypt(%q) = %q, want %q", want, got, plain)
	}
}

func TestEmptyAndMalformed(t *testing.T) {
	if Encrypt("") != "" || Decrypt("") != "" {
		t.Error("empty input should stay empty")
	}
	for _, bad := range []string{"not base64!", base64.StdEncoding.EncodeToString([]byte("short"))} {
		if got := Decrypt(bad); got != "" {
			t.Errorf("Decrypt(%q) = %q, want empty", bad, got)
		}
	}
}

func TestDecryptRejectsBadPadding(t *testing.T) {
	raw, err := base64.StdEncoding.DecodeString(Encrypt("hello"))
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0xff
	if got := Decrypt(base64.StdEncoding.EncodeToString(raw)); got != "" {
		t.Errorf("tampered padding decrypted to %q", got)
	}
}
