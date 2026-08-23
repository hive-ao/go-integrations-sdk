// @author Seok Kyun. Choi.
// @since 2026-08-23
package crypto

// KeySource selects how Config's keyset material is loaded.
type KeySource string

const (
	// KeySourceLocal reads a cleartext Tink keyset from a local file path
	// (or the package's bundled default keyset when the path is empty).
	// Use only for local development and tests.
	KeySourceLocal KeySource = "local"

	// KeySourceKMS reads a Tink keyset that has been envelope-encrypted
	// with an AWS KMS key. Config.KMSKeyURI selects the KMS key, and the
	// wrapped keyset JSON itself is supplied by the caller (typically
	// fetched from AWS Secrets Manager by the consuming service).
	KeySourceKMS KeySource = "kms"
)

// Config configures New. It mirrors frefins-spring-boot2-crypto's
// CryptoProperties: the same KeySource split between a local cleartext
// keyset and an AWS KMS-wrapped one, but this package never fetches secrets
// itself — the caller resolves DeterministicKeyset/RandomKeyset (or the
// local file paths) however it likes and passes the resulting values in.
type Config struct {
	// KeySource selects local or kms. Defaults to KeySourceLocal when empty.
	KeySource KeySource

	// DeterministicKeysetLocation is a file path to a cleartext Tink
	// keyset (AES-SIV) for KeySourceLocal. Empty uses the package's
	// bundled local development keyset.
	DeterministicKeysetLocation string

	// RandomKeysetLocation is a file path to a cleartext Tink keyset
	// (AES-GCM) for KeySourceLocal. Empty uses the package's bundled
	// local development keyset.
	RandomKeysetLocation string

	// DeterministicKeyset is an AWS KMS-wrapped Tink keyset (AES-SIV) JSON
	// string, required for KeySourceKMS.
	DeterministicKeyset string

	// RandomKeyset is an AWS KMS-wrapped Tink keyset (AES-GCM) JSON
	// string, required for KeySourceKMS.
	RandomKeyset string

	// KMSKeyURI is the AWS KMS master key URI that wrapped both keysets
	// above (e.g. "aws-kms://arn:aws:kms:ap-northeast-2:<account-id>:key/<id>"),
	// required for KeySourceKMS.
	KMSKeyURI string
}
