// @author Seok Kyun. Choi.
// @since 2026-10-09
package aws

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ecs"
)

// ECSDeployment is one deployment of an ECS service.
type ECSDeployment struct {
	Status       string `json:"status"` // PRIMARY, ACTIVE, INACTIVE
	RolloutState string `json:"rolloutState,omitempty"`
	Desired      int32  `json:"desired"`
	Running      int32  `json:"running"`
	Pending      int32  `json:"pending"`
	Failed       int32  `json:"failed"`
}

// ECSService is an ECS service summary.
type ECSService struct {
	Name           string          `json:"name"`
	Status         string          `json:"status"`
	Desired        int32           `json:"desired"`
	Running        int32           `json:"running"`
	Pending        int32           `json:"pending"`
	LaunchType     string          `json:"launchType,omitempty"`
	TaskDefinition string          `json:"taskDefinition"`
	Deployments    []ECSDeployment `json:"deployments"`
}

// shortName returns the last path segment of an ARN ("…/name" → "name").
func shortName(arn string) string {
	if i := strings.LastIndex(arn, "/"); i >= 0 {
		return arn[i+1:]
	}
	return arn
}

// ListECSServices lists the services of a cluster with desired/running counts
// and deployment state (ECS ListServices + DescribeServices). Limit defaults to 50, max 500.
func (c *Client) ListECSServices(ctx context.Context, cluster string, limit int) ([]ECSService, error) {
	limit = clampLimit(limit, 50, 500)
	var arns []string
	in := &ecs.ListServicesInput{Cluster: &cluster}
	for len(arns) < limit {
		resp, err := c.ecs.ListServices(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("ecs ListServices: %w", err)
		}
		arns = append(arns, resp.ServiceArns...)
		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		in.NextToken = resp.NextToken
	}
	if len(arns) > limit {
		arns = arns[:limit]
	}
	out := []ECSService{}
	for start := 0; start < len(arns); start += 10 {
		end := min(start+10, len(arns))
		resp, err := c.ecs.DescribeServices(ctx, &ecs.DescribeServicesInput{Cluster: &cluster, Services: arns[start:end]})
		if err != nil {
			return nil, fmt.Errorf("ecs DescribeServices: %w", err)
		}
		for _, s := range resp.Services {
			svc := ECSService{
				Name: str(s.ServiceName), Status: str(s.Status), Desired: s.DesiredCount, Running: s.RunningCount,
				Pending: s.PendingCount, LaunchType: string(s.LaunchType), TaskDefinition: shortName(str(s.TaskDefinition)),
				Deployments: []ECSDeployment{},
			}
			for _, d := range s.Deployments {
				svc.Deployments = append(svc.Deployments, ECSDeployment{
					Status: str(d.Status), RolloutState: string(d.RolloutState), Desired: d.DesiredCount,
					Running: d.RunningCount, Pending: d.PendingCount, Failed: d.FailedTasks,
				})
			}
			out = append(out, svc)
		}
	}
	return out, nil
}

// ECSTask is an ECS task summary.
type ECSTask struct {
	ID             string     `json:"id"`
	TaskDefinition string     `json:"taskDefinition"`
	Group          string     `json:"group,omitempty"`
	LastStatus     string     `json:"lastStatus"`
	DesiredStatus  string     `json:"desiredStatus"`
	Health         string     `json:"health,omitempty"`
	LaunchType     string     `json:"launchType,omitempty"`
	StartedAt      *time.Time `json:"startedAt,omitempty"`
	StopCode       string     `json:"stopCode,omitempty"`
	StoppedReason  string     `json:"stoppedReason,omitempty"`
}

// ListECSTasks lists the running tasks of a cluster, optionally of one
// service (ECS ListTasks + DescribeTasks). Limit defaults to 50, max 500.
func (c *Client) ListECSTasks(ctx context.Context, cluster, service string, limit int) ([]ECSTask, error) {
	limit = clampLimit(limit, 50, 500)
	var arns []string
	in := &ecs.ListTasksInput{Cluster: &cluster}
	if service != "" {
		in.ServiceName = &service
	}
	for len(arns) < limit {
		resp, err := c.ecs.ListTasks(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("ecs ListTasks: %w", err)
		}
		arns = append(arns, resp.TaskArns...)
		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		in.NextToken = resp.NextToken
	}
	if len(arns) > limit {
		arns = arns[:limit]
	}
	out := []ECSTask{}
	for start := 0; start < len(arns); start += 100 {
		end := min(start+100, len(arns))
		resp, err := c.ecs.DescribeTasks(ctx, &ecs.DescribeTasksInput{Cluster: &cluster, Tasks: arns[start:end]})
		if err != nil {
			return nil, fmt.Errorf("ecs DescribeTasks: %w", err)
		}
		for _, t := range resp.Tasks {
			out = append(out, ECSTask{
				ID: shortName(str(t.TaskArn)), TaskDefinition: shortName(str(t.TaskDefinitionArn)), Group: str(t.Group),
				LastStatus: str(t.LastStatus), DesiredStatus: str(t.DesiredStatus), Health: string(t.HealthStatus),
				LaunchType: string(t.LaunchType), StartedAt: t.StartedAt, StopCode: string(t.StopCode), StoppedReason: str(t.StoppedReason),
			})
		}
	}
	return out, nil
}
