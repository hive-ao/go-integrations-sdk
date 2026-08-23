// @author Seok Kyun. Choi.
// @since 2026-08-23
package crypto

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/tink-crypto/tink-go/v2/aead"
	"github.com/tink-crypto/tink-go/v2/daead"
	"github.com/tink-crypto/tink-go/v2/tink"
)

// versionPrefix marks a ciphertext produced by this package, so a future
// algorithm change can introduce "v2:" without breaking existing values.
const versionPrefix = "v1:"

// noAssociatedData is passed to every Tink call. This package does not bind
// ciphertexts to associated data — keeping call sites simple was preferred
// over a feature no consumer has asked for.
var noAssociatedData = []byte(nil)

// ErrUnsupportedFormat is returned by Decrypt* when a ciphertext does not
// carry this package's version prefix.
var ErrUnsupportedFormat = errors.New("crypto: ciphertext missing \"v1:\" prefix")

// Service performs deterministic (AES-SIV) and random (AES-GCM) encryption
// backed by Google Tink. See doc.go for which mode to use.
type Service struct {
	deterministic tink.DeterministicAEAD
	random        tink.AEAD
}

// New builds a Service from cfg's keyset configuration (see Config).
func New(ctx context.Context, cfg Config) (*Service, error) {
	detHandle, err := loadDeterministicKeysetHandle(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("crypto: load deterministic keyset: %w", err)
	}
	randHandle, err := loadRandomKeysetHandle(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("crypto: load random keyset: %w", err)
	}

	det, err := daead.New(detHandle)
	if err != nil {
		return nil, fmt.Errorf("crypto: init deterministic AEAD: %w", err)
	}
	rnd, err := aead.New(randHandle)
	if err != nil {
		return nil, fmt.Errorf("crypto: init random AEAD: %w", err)
	}

	return &Service{deterministic: det, random: rnd}, nil
}

// EncryptDeterministic encrypts plaintext with AES-SIV. The same plaintext
// always yields the same ciphertext, so the result may be compared for
// equality (e.g. "WHERE column = ?") without decrypting. Do not use this for
// external integration keys — see doc.go and README.md.
func (s *Service) EncryptDeterministic(plaintext string) (string, error) {
	cipherBytes, err := s.deterministic.EncryptDeterministically([]byte(plaintext), noAssociatedData)
	if err != nil {
		return "", fmt.Errorf("crypto: deterministic encrypt: %w", err)
	}
	return encode(cipherBytes), nil
}

// DecryptDeterministic decrypts a ciphertext produced by
// EncryptDeterministic.
func (s *Service) DecryptDeterministic(ciphertext string) (string, error) {
	cipherBytes, err := decode(ciphertext)
	if err != nil {
		return "", err
	}
	plainBytes, err := s.deterministic.DecryptDeterministically(cipherBytes, noAssociatedData)
	if err != nil {
		return "", fmt.Errorf("crypto: deterministic decrypt: %w", err)
	}
	return string(plainBytes), nil
}

// EncryptRandom encrypts plaintext with AES-GCM. The same plaintext yields a
// different ciphertext every call — the result cannot be searched or
// compared for equality. Use this for external integration keys (API
// tokens, bot tokens) and any other value that must never be looked up by
// its plaintext content.
func (s *Service) EncryptRandom(plaintext string) (string, error) {
	cipherBytes, err := s.random.Encrypt([]byte(plaintext), noAssociatedData)
	if err != nil {
		return "", fmt.Errorf("crypto: random encrypt: %w", err)
	}
	return encode(cipherBytes), nil
}

// DecryptRandom decrypts a ciphertext produced by EncryptRandom.
func (s *Service) DecryptRandom(ciphertext string) (string, error) {
	cipherBytes, err := decode(ciphertext)
	if err != nil {
		return "", err
	}
	plainBytes, err := s.random.Decrypt(cipherBytes, noAssociatedData)
	if err != nil {
		return "", fmt.Errorf("crypto: random decrypt: %w", err)
	}
	return string(plainBytes), nil
}

func encode(cipherBytes []byte) string {
	return versionPrefix + base64.StdEncoding.EncodeToString(cipherBytes)
}

func decode(ciphertext string) ([]byte, error) {
	rest, ok := strings.CutPrefix(ciphertext, versionPrefix)
	if !ok {
		return nil, ErrUnsupportedFormat
	}
	cipherBytes, err := base64.StdEncoding.DecodeString(rest)
	if err != nil {
		return nil, fmt.Errorf("crypto: decode base64 ciphertext: %w", err)
	}
	return cipherBytes, nil
}
