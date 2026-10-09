// @author Seok Kyun. Choi.
// @since 2026-10-09
package aws

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"
)

// SSMParameter describes a Parameter Store parameter. The value is never
// read or returned.
type SSMParameter struct {
	Name         string    `json:"name"`
	Type         string    `json:"type"` // String, StringList, SecureString
	Version      int64     `json:"version"`
	Tier         string    `json:"tier,omitempty"`
	LastModified time.Time `json:"lastModified"`
}

// ListSSMParameters lists parameter metadata under a path, recursively
// (SSM DescribeParameters; GetParameter is never called). An empty path lists
// all parameters. Limit defaults to 50, max 500.
func (c *Client) ListSSMParameters(ctx context.Context, path string, limit int) ([]SSMParameter, error) {
	limit = clampLimit(limit, 50, 500)
	in := &ssm.DescribeParametersInput{MaxResults: ptr(int32(min(limit, 50)))}
	if path != "" {
		in.ParameterFilters = []ssmtypes.ParameterStringFilter{{
			Key: ptr("Path"), Option: ptr("Recursive"), Values: []string{path},
		}}
	}
	out := []SSMParameter{}
	for len(out) < limit {
		resp, err := c.ssm.DescribeParameters(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("ssm DescribeParameters: %w", err)
		}
		for _, p := range resp.Parameters {
			sp := SSMParameter{Name: str(p.Name), Type: string(p.Type), Version: p.Version, Tier: string(p.Tier)}
			if p.LastModifiedDate != nil {
				sp.LastModified = *p.LastModifiedDate
			}
			out = append(out, sp)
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
