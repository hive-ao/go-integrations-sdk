// @author Seok Kyun. Choi.
// @since 2026-08-23
package crypto

import (
	"context"
	"errors"
	"testing"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	svc, err := New(context.Background(), Config{KeySource: KeySourceLocal})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return svc
}

func TestDeterministicRoundTrip(t *testing.T) {
	svc := newTestService(t)

	plaintext := "xoxb-example-bot-token"
	ciphertext, err := svc.EncryptDeterministic(plaintext)
	if err != nil {
		t.Fatalf("EncryptDeterministic: %v", err)
	}
	if got, want := ciphertext[:len(versionPrefix)], versionPrefix; got != want {
		t.Fatalf("ciphertext prefix = %q, want %q", got, want)
	}

	got, err := svc.DecryptDeterministic(ciphertext)
	if err != nil {
		t.Fatalf("DecryptDeterministic: %v", err)
	}
	if got != plaintext {
		t.Fatalf("DecryptDeterministic = %q, want %q", got, plaintext)
	}
}

func TestDeterministicIsRepeatable(t *testing.T) {
	svc := newTestService(t)

	a, err := svc.EncryptDeterministic("same-plaintext")
	if err != nil {
		t.Fatalf("EncryptDeterministic: %v", err)
	}
	b, err := svc.EncryptDeterministic("same-plaintext")
	if err != nil {
		t.Fatalf("EncryptDeterministic: %v", err)
	}
	if a != b {
		t.Fatalf("deterministic ciphertexts differ: %q != %q", a, b)
	}
}

func TestRandomRoundTrip(t *testing.T) {
	svc := newTestService(t)

	plaintext := "xoxb-example-bot-token"
	ciphertext, err := svc.EncryptRandom(plaintext)
	if err != nil {
		t.Fatalf("EncryptRandom: %v", err)
	}

	got, err := svc.DecryptRandom(ciphertext)
	if err != nil {
		t.Fatalf("DecryptRandom: %v", err)
	}
	if got != plaintext {
		t.Fatalf("DecryptRandom = %q, want %q", got, plaintext)
	}
}

func TestRandomIsNotRepeatable(t *testing.T) {
	svc := newTestService(t)

	a, err := svc.EncryptRandom("same-plaintext")
	if err != nil {
		t.Fatalf("EncryptRandom: %v", err)
	}
	b, err := svc.EncryptRandom("same-plaintext")
	if err != nil {
		t.Fatalf("EncryptRandom: %v", err)
	}
	if a == b {
		t.Fatalf("random ciphertexts should differ, both were %q", a)
	}
}

func TestDecryptRejectsUnsupportedFormat(t *testing.T) {
	svc := newTestService(t)

	for _, ciphertext := range []string{"", "not-encrypted", "v2:AAAA"} {
		if _, err := svc.DecryptRandom(ciphertext); !errors.Is(err, ErrUnsupportedFormat) {
			t.Errorf("DecryptRandom(%q) error = %v, want ErrUnsupportedFormat", ciphertext, err)
		}
		if _, err := svc.DecryptDeterministic(ciphertext); !errors.Is(err, ErrUnsupportedFormat) {
			t.Errorf("DecryptDeterministic(%q) error = %v, want ErrUnsupportedFormat", ciphertext, err)
		}
	}
}

func TestDeterministicAndRandomKeysetsAreIndependent(t *testing.T) {
	svc := newTestService(t)

	ciphertext, err := svc.EncryptDeterministic("plaintext")
	if err != nil {
		t.Fatalf("EncryptDeterministic: %v", err)
	}
	if _, err := svc.DecryptRandom(ciphertext); err == nil {
		t.Fatalf("DecryptRandom unexpectedly succeeded on a deterministic ciphertext")
	}
}
