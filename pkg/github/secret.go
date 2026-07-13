// @author Seok Kyun. Choi.
// @since 2026-07-13
package github

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"github.com/google/go-github/v69/github"
	"golang.org/x/crypto/nacl/box"
)

// SecretInput describes a GitHub Actions repository secret to apply.
type SecretInput struct {
	Name  string
	Value string
}

// ApplySecrets encrypts each secret with the repository's Actions public key
// and upserts it via CreateOrUpdateRepoSecret. GitHub never returns a
// secret's plaintext value, so unlike ApplyWebhooks/ApplyVariables this
// cannot skip unchanged secrets — every call re-encrypts and overwrites.
// The resulting state is still idempotent for a given input.
func ApplySecrets(ctx context.Context, client *github.Client, owner, repo string, secrets []SecretInput) error {
	if len(secrets) == 0 {
		return nil
	}

	pubKey, _, err := client.Actions.GetRepoPublicKey(ctx, owner, repo)
	if err != nil {
		return fmt.Errorf("public key를 조회할 수 없습니다: %w", err)
	}

	for _, s := range secrets {
		encrypted, err := encryptSecret(pubKey.GetKey(), s.Value)
		if err != nil {
			return fmt.Errorf("시크릿을 암호화할 수 없습니다 (%s): %w", s.Name, err)
		}

		eSecret := &github.EncryptedSecret{
			Name:           s.Name,
			KeyID:          pubKey.GetKeyID(),
			EncryptedValue: encrypted,
		}
		if _, err := client.Actions.CreateOrUpdateRepoSecret(ctx, owner, repo, eSecret); err != nil {
			return fmt.Errorf("시크릿을 등록할 수 없습니다 (%s): %w", s.Name, err)
		}
	}
	return nil
}

// encryptSecret seals value with publicKeyB64 (base64-encoded, from
// GetRepoPublicKey) using anonymous NaCl box sealing, as required by the
// GitHub Actions secrets API, and returns the base64-encoded ciphertext.
func encryptSecret(publicKeyB64, value string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(publicKeyB64)
	if err != nil {
		return "", fmt.Errorf("공개키를 디코딩할 수 없습니다: %w", err)
	}
	if len(decoded) != 32 {
		return "", fmt.Errorf("공개키 길이가 올바르지 않습니다: %d바이트", len(decoded))
	}

	var recipientKey [32]byte
	copy(recipientKey[:], decoded)

	sealed, err := box.SealAnonymous(nil, []byte(value), &recipientKey, rand.Reader)
	if err != nil {
		return "", fmt.Errorf("값을 암호화할 수 없습니다: %w", err)
	}
	return base64.StdEncoding.EncodeToString(sealed), nil
}
