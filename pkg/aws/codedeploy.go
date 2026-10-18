// @author Seok Kyun. Choi.
// @since 2026-10-18
package aws

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/codedeploy"
	cdtypes "github.com/aws/aws-sdk-go-v2/service/codedeploy/types"
)

// CodeDeployDeployment is one deployment of a CodeDeploy deployment group.
type CodeDeployDeployment struct {
	ID           string     `json:"id"`
	Status       string     `json:"status"` // Created, Queued, InProgress, Baking, Succeeded, Failed, Stopped, Ready
	CreateTime   *time.Time `json:"createTime,omitempty"`
	CompleteTime *time.Time `json:"completeTime,omitempty"`
	Creator      string     `json:"creator,omitempty"`  // user, autoscaling, CodeDeployRollback, CloudFormation, …
	Revision     string     `json:"revision,omitempty"` // one line: "S3 bucket/key", "GitHub repo@commit", …
	ErrorCode    string     `json:"errorCode,omitempty"`
	ErrorMessage string     `json:"errorMessage,omitempty"`
}

// revisionSummary renders a revision's type and location as one line.
func revisionSummary(r *cdtypes.RevisionLocation) string {
	if r == nil {
		return ""
	}
	switch {
	case r.S3Location != nil:
		return fmt.Sprintf("S3 %s/%s", str(r.S3Location.Bucket), str(r.S3Location.Key))
	case r.GitHubLocation != nil:
		return fmt.Sprintf("GitHub %s@%s", str(r.GitHubLocation.Repository), str(r.GitHubLocation.CommitId))
	}
	return string(r.RevisionType)
}

// ListCodeDeployDeployments lists the most recent deployments of a deployment
// group, newest first (CodeDeploy ListDeployments + BatchGetDeployments).
// Limit defaults to 10, max 100.
func (c *Client) ListCodeDeployDeployments(ctx context.Context, app, group string, limit int) ([]CodeDeployDeployment, error) {
	limit = clampLimit(limit, 10, 100)
	var ids []string
	in := &codedeploy.ListDeploymentsInput{ApplicationName: &app, DeploymentGroupName: &group}
	for len(ids) < limit {
		resp, err := c.codedeploy.ListDeployments(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("codedeploy ListDeployments: %w", err)
		}
		ids = append(ids, resp.Deployments...)
		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		in.NextToken = resp.NextToken
	}
	if len(ids) > limit {
		ids = ids[:limit]
	}
	out := []CodeDeployDeployment{}
	for start := 0; start < len(ids); start += 25 {
		end := min(start+25, len(ids))
		resp, err := c.codedeploy.BatchGetDeployments(ctx, &codedeploy.BatchGetDeploymentsInput{DeploymentIds: ids[start:end]})
		if err != nil {
			return nil, fmt.Errorf("codedeploy BatchGetDeployments: %w", err)
		}
		for _, d := range resp.DeploymentsInfo {
			dep := CodeDeployDeployment{
				ID: str(d.DeploymentId), Status: string(d.Status), CreateTime: d.CreateTime, CompleteTime: d.CompleteTime,
				Creator: string(d.Creator), Revision: revisionSummary(d.Revision),
			}
			if d.ErrorInformation != nil {
				dep.ErrorCode, dep.ErrorMessage = string(d.ErrorInformation.Code), str(d.ErrorInformation.Message)
			}
			out = append(out, dep)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return deployTime(out[i]).After(deployTime(out[j])) })
	return out, nil
}

// deployTime is the creation time, zero when unknown.
func deployTime(d CodeDeployDeployment) time.Time {
	if d.CreateTime == nil {
		return time.Time{}
	}
	return *d.CreateTime
}
