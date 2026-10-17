// @author Seok Kyun. Choi.
// @since 2026-10-09
package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// Identity is the caller identity.
type Identity struct {
	Account string `json:"account"`
	ARN     string `json:"arn"`
	UserID  string `json:"userId"`
}

// CallerIdentity returns the account and principal the credentials resolve to (STS GetCallerIdentity).
func (c *Client) CallerIdentity(ctx context.Context) (*Identity, error) {
	out, err := c.sts.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return nil, fmt.Errorf("sts GetCallerIdentity: %w", err)
	}
	return &Identity{Account: str(out.Account), ARN: str(out.Arn), UserID: str(out.UserId)}, nil
}
