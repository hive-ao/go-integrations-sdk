// @author Seok Kyun. Choi.
// @since 2026-10-09
package aws

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

// EC2Instance is an EC2 instance summary.
type EC2Instance struct {
	ID         string    `json:"id"`
	Name       string    `json:"name,omitempty"`
	State      string    `json:"state"`
	Type       string    `json:"type"`
	Zone       string    `json:"zone,omitempty"`
	PrivateIP  string    `json:"privateIp,omitempty"`
	PublicIP   string    `json:"publicIp,omitempty"`
	LaunchTime time.Time `json:"launchTime"`
}

// EC2Options filters ListEC2Instances.
type EC2Options struct {
	// States: pending, running, stopping, stopped, shutting-down, terminated.
	States []string
	// Tags are exact tag key=value filters (all must match).
	Tags map[string]string
	// Limit defaults to 50, max 500.
	Limit int
}

// ListEC2Instances lists instances (EC2 DescribeInstances), newest launch first.
func (c *Client) ListEC2Instances(ctx context.Context, opts EC2Options) ([]EC2Instance, error) {
	limit := clampLimit(opts.Limit, 50, 500)
	in := &ec2.DescribeInstancesInput{}
	if len(opts.States) > 0 {
		in.Filters = append(in.Filters, ec2types.Filter{Name: ptr("instance-state-name"), Values: opts.States})
	}
	keys := make([]string, 0, len(opts.Tags))
	for k := range opts.Tags {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		in.Filters = append(in.Filters, ec2types.Filter{Name: ptr("tag:" + k), Values: []string{opts.Tags[k]}})
	}
	out := []EC2Instance{}
	for {
		resp, err := c.ec2.DescribeInstances(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("ec2 DescribeInstances: %w", err)
		}
		for _, r := range resp.Reservations {
			for _, i := range r.Instances {
				inst := EC2Instance{ID: str(i.InstanceId), Type: string(i.InstanceType), PrivateIP: str(i.PrivateIpAddress), PublicIP: str(i.PublicIpAddress)}
				if i.State != nil {
					inst.State = string(i.State.Name)
				}
				if i.Placement != nil {
					inst.Zone = str(i.Placement.AvailabilityZone)
				}
				if i.LaunchTime != nil {
					inst.LaunchTime = *i.LaunchTime
				}
				for _, t := range i.Tags {
					if str(t.Key) == "Name" {
						inst.Name = str(t.Value)
					}
				}
				out = append(out, inst)
			}
		}
		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		in.NextToken = resp.NextToken
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].LaunchTime.After(out[b].LaunchTime) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func ptr[T any](v T) *T { return &v }
