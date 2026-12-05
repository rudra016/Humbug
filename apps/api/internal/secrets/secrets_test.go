package secrets

import (
	"bytes"
	"crypto/rand"
	"errors"
	"testing"
)

func key(t *testing.T) []byte {
	t.Helper()
	k := make([]byte, 32)
	_, _ = rand.Read(k)
	return k
}

func TestSealOpen(t *testing.T) {
	master := key(t)
	aad := ProviderKeyAAD("org_1", "openai")
	ct, wrapped, err := Seal(master, []byte("sk-test-123"), aad)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(ct, []byte("sk-test")) {
		t.Fatal("ciphertext contains the plaintext")
	}
	got, err := Open(master, ct, wrapped, aad)
	if err != nil || string(got) != "sk-test-123" {
		t.Fatalf("open = %q, %v", got, err)
	}

	// Same plaintext twice gives different ciphertexts (fresh DEK and nonce).
	ct2, _, _ := Seal(master, []byte("sk-test-123"), aad)
	if bytes.Equal(ct, ct2) {
		t.Error("ciphertexts repeat")
	}
}

func TestOpenRejects(t *testing.T) {
	master := key(t)
	aad := ProviderKeyAAD("org_1", "openai")
	ct, wrapped, _ := Seal(master, []byte("sk-test-123"), aad)

	flip := func(b []byte) []byte {
		c := append([]byte(nil), b...)
		c[len(c)-1] ^= 1
		return c
	}
	cases := map[string]func() ([]byte, error){
		"wrong master":    func() ([]byte, error) { return Open(key(t), ct, wrapped, aad) },
		"tampered secret": func() ([]byte, error) { return Open(master, flip(ct), wrapped, aad) },
		"tampered DEK":    func() ([]byte, error) { return Open(master, ct, flip(wrapped), aad) },
		"other workspace": func() ([]byte, error) { return Open(master, ct, wrapped, ProviderKeyAAD("org_2", "openai")) },
		"other provider":  func() ([]byte, error) { return Open(master, ct, wrapped, ProviderKeyAAD("org_1", "gemini")) },
		"truncated":       func() ([]byte, error) { return Open(master, ct[:5], wrapped, aad) },
	}
	for name, fn := range cases {
		if got, err := fn(); !errors.Is(err, ErrDecrypt) || got != nil {
			t.Errorf("%s: got %q, err %v; want ErrDecrypt", name, got, err)
		}
	}
	if _, _, err := Seal(nil, []byte("x"), aad); !errors.Is(err, ErrNoMasterKey) {
		t.Errorf("no master: %v", err)
	}
}
