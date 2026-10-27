// @author Seok Kyun. Choi.
// @since 2026-10-27
package aws

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	smtypes "github.com/aws/aws-sdk-go-v2/service/secretsmanager/types"
)

// SecretsOptions filters ListSecrets. Prefix matches the secret name from its
// start (empty lists all). Limit defaults to 50, max 500.
type SecretsOptions struct {
	Prefix string
	Limit  int
}

// Secret is the metadata of a Secrets Manager secret. It never carries a value.
type Secret struct {
	Name         string    `json:"name"`
	ARN          string    `json:"arn"`
	Description  string    `json:"description,omitempty"`
	LastChanged  time.Time `json:"lastChanged"`
	LastAccessed time.Time `json:"lastAccessed"`
}

// SecretValue is one secret's current value. SecretString is exactly what
// AWS returned (a JSON document stays a string; extracting keys is the
// caller's job). A binary-only secret yields Binary true and an empty
// SecretString; the bytes are not returned.
type SecretValue struct {
	Name          string    `json:"name"`
	ARN           string    `json:"arn"`
	VersionID     string    `json:"versionId,omitempty"`
	VersionStages []string  `json:"versionStages,omitempty"`
	CreatedDate   time.Time `json:"createdDate"`
	SecretString  string    `json:"secretString,omitempty"`
	Binary        bool      `json:"binary,omitempty"`
}

// ListSecrets lists secret metadata in AWS response order (Secrets Manager
// ListSecrets). Values are never read.
func (c *Client) ListSecrets(ctx context.Context, opts SecretsOptions) ([]Secret, error) {
	limit := clampLimit(opts.Limit, 50, 500)
	in := &secretsmanager.ListSecretsInput{MaxResults: ptr(int32(min(limit, 100)))}
	if opts.Prefix != "" {
		in.Filters = []smtypes.Filter{{Key: smtypes.FilterNameStringTypeName, Values: []string{opts.Prefix}}}
	}
	out := []Secret{}
	for len(out) < limit {
		resp, err := c.secretsmanager.ListSecrets(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("secretsmanager ListSecrets: %w", err)
		}
		for _, s := range resp.SecretList {
			sec := Secret{Name: str(s.Name), ARN: str(s.ARN), Description: str(s.Description)}
			if s.LastChangedDate != nil {
				sec.LastChanged = *s.LastChangedDate
			}
			if s.LastAccessedDate != nil {
				sec.LastAccessed = *s.LastAccessedDate
			}
			out = append(out, sec)
		}
		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		in.NextToken = resp.NextToken
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// GetSecretValue reads one secret's value (Secrets Manager GetSecretValue).
// An empty versionStage means AWSCURRENT. A missing secret is an error for
// which IsNotFound is true. Errors never contain the value.
func (c *Client) GetSecretValue(ctx context.Context, secretID, versionStage string) (SecretValue, error) {
	in := &secretsmanager.GetSecretValueInput{SecretId: &secretID}
	if versionStage != "" {
		in.VersionStage = &versionStage
	}
	resp, err := c.secretsmanager.GetSecretValue(ctx, in)
	if err != nil {
		return SecretValue{}, fmt.Errorf("secretsmanager GetSecretValue %s: %w", secretID, err)
	}
	v := SecretValue{
		Name: str(resp.Name), ARN: str(resp.ARN), VersionID: str(resp.VersionId),
		VersionStages: resp.VersionStages,
	}
	if resp.CreatedDate != nil {
		v.CreatedDate = *resp.CreatedDate
	}
	if resp.SecretString != nil {
		v.SecretString = *resp.SecretString
	} else if len(resp.SecretBinary) > 0 {
		v.Binary = true
	}
	return v, nil
}
