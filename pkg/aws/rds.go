// @author Seok Kyun. Choi.
// @since 2026-10-09
package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/rds"
)

// RDSInstance is a DB instance summary.
type RDSInstance struct {
	ID            string `json:"id"`
	Engine        string `json:"engine"`
	EngineVersion string `json:"engineVersion"`
	Class         string `json:"class"`
	Status        string `json:"status"`
	Endpoint      string `json:"endpoint,omitempty"`
	Port          int32  `json:"port,omitempty"`
	MultiAZ       bool   `json:"multiAz"`
	StorageGB     int32  `json:"storageGb,omitempty"`
	Zone          string `json:"zone,omitempty"`
}

// ListRDSInstances lists DB instances (RDS DescribeDBInstances). Limit defaults to 50, max 500.
func (c *Client) ListRDSInstances(ctx context.Context, limit int) ([]RDSInstance, error) {
	limit = clampLimit(limit, 50, 500)
	in := &rds.DescribeDBInstancesInput{}
	out := []RDSInstance{}
	for len(out) < limit {
		resp, err := c.rds.DescribeDBInstances(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("rds DescribeDBInstances: %w", err)
		}
		for _, d := range resp.DBInstances {
			i := RDSInstance{
				ID: str(d.DBInstanceIdentifier), Engine: str(d.Engine), EngineVersion: str(d.EngineVersion),
				Class: str(d.DBInstanceClass), Status: str(d.DBInstanceStatus), MultiAZ: d.MultiAZ != nil && *d.MultiAZ,
				Zone: str(d.AvailabilityZone),
			}
			if d.AllocatedStorage != nil {
				i.StorageGB = *d.AllocatedStorage
			}
			if d.Endpoint != nil {
				i.Endpoint = str(d.Endpoint.Address)
				if d.Endpoint.Port != nil {
					i.Port = *d.Endpoint.Port
				}
			}
			out = append(out, i)
		}
		if resp.Marker == nil || *resp.Marker == "" {
			break
		}
		in.Marker = resp.Marker
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
