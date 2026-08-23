// @author Seok Kyun. Choi.
// @since 2026-08-23
package crypto

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"os"

	"github.com/tink-crypto/tink-go-awskms/v3/integration/awskms"
	"github.com/tink-crypto/tink-go/v2/insecurecleartextkeyset"
	"github.com/tink-crypto/tink-go/v2/keyset"
)

//go:embed keys/local-deterministic-keyset.json
var defaultDeterministicKeyset []byte

//go:embed keys/local-random-keyset.json
var defaultRandomKeyset []byte

func loadDeterministicKeysetHandle(ctx context.Context, cfg Config) (*keyset.Handle, error) {
	if cfg.KeySource == KeySourceKMS {
		return readKMSKeyset(ctx, cfg.DeterministicKeyset, cfg.KMSKeyURI)
	}
	return readCleartextKeyset(cfg.DeterministicKeysetLocation, defaultDeterministicKeyset)
}

func loadRandomKeysetHandle(ctx context.Context, cfg Config) (*keyset.Handle, error) {
	if cfg.KeySource == KeySourceKMS {
		return readKMSKeyset(ctx, cfg.RandomKeyset, cfg.KMSKeyURI)
	}
	return readCleartextKeyset(cfg.RandomKeysetLocation, defaultRandomKeyset)
}

// readCleartextKeyset reads a cleartext Tink keyset JSON from location, or
// from fallback when location is empty. It is safe for local development
// and tests only — the keyset material is never encrypted.
func readCleartextKeyset(location string, fallback []byte) (*keyset.Handle, error) {
	data := fallback
	if location != "" {
		b, err := os.ReadFile(location)
		if err != nil {
			return nil, fmt.Errorf("read cleartext keyset %q: %w", location, err)
		}
		data = b
	}
	handle, err := insecurecleartextkeyset.Read(keyset.NewJSONReader(bytes.NewReader(data)))
	if err != nil {
		return nil, fmt.Errorf("parse cleartext keyset: %w", err)
	}
	return handle, nil
}

// readKMSKeyset unwraps wrappedKeysetJSON (a Tink keyset envelope-encrypted
// with the AWS KMS key at kmsKeyURI) into a usable keyset handle.
func readKMSKeyset(ctx context.Context, wrappedKeysetJSON, kmsKeyURI string) (*keyset.Handle, error) {
	if wrappedKeysetJSON == "" || kmsKeyURI == "" {
		return nil, fmt.Errorf("kms key source requires both a wrapped keyset and KMSKeyURI")
	}
	client, err := awskms.NewClientWithOptions(ctx, kmsKeyURI)
	if err != nil {
		return nil, fmt.Errorf("create AWS KMS client for %q: %w", kmsKeyURI, err)
	}
	masterKeyAEAD, err := client.GetAEAD(kmsKeyURI)
	if err != nil {
		return nil, fmt.Errorf("get AWS KMS master key AEAD for %q: %w", kmsKeyURI, err)
	}
	handle, err := keyset.Read(keyset.NewJSONReader(bytes.NewReader([]byte(wrappedKeysetJSON))), masterKeyAEAD)
	if err != nil {
		return nil, fmt.Errorf("unwrap KMS keyset: %w", err)
	}
	return handle, nil
}
