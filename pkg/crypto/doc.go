// Package crypto provides deterministic and random authenticated encryption
// for values that consuming services store for external integrations — API
// tokens, bot tokens, and other secrets used by this SDK's other pkg/*
// clients. It does not read or manage "our infra" column encryption; that is
// go-frefins-sdk's responsibility (crypto package, our-infra scope).
//
// Deterministic encryption (AES-SIV) always produces the same ciphertext for
// the same plaintext, which allows equality search directly on the encrypted
// column. Random encryption (AES-GCM) produces a different ciphertext every
// time and cannot be searched — this is the mode external integration keys
// should use, since they must never be looked up by their plaintext value.
// See README.md for the full guidance on why a searchable field must not be
// added alongside a randomly-encrypted key column.
package crypto
