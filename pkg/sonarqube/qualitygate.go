// @author Seok Kyun. Choi.
// @since 2026-10-09
package sonarqube

import (
	"context"
	"net/url"
)

// Condition is a quality gate condition.
type Condition struct {
	Status         string `json:"status"`
	Metric         string `json:"metricKey"`
	Comparator     string `json:"comparator"`
	ErrorThreshold string `json:"errorThreshold"`
	ActualValue    string `json:"actualValue"`
}

// QualityGateStatus is a project's quality gate result.
type QualityGateStatus struct {
	// Status is OK, WARN, ERROR or NONE.
	Status string `json:"status"`
	// Failed holds only the conditions that are not OK.
	Failed []Condition `json:"failed"`
}

// GetQualityGateStatus returns the quality gate status with its failing
// conditions (GET api/qualitygates/project_status).
func (c *Client) GetQualityGateStatus(ctx context.Context, project string, scope Scope) (*QualityGateStatus, error) {
	q := url.Values{"projectKey": {project}}
	scope.apply(q)
	var resp struct {
		ProjectStatus struct {
			Status     string      `json:"status"`
			Conditions []Condition `json:"conditions"`
		} `json:"projectStatus"`
	}
	if err := c.get(ctx, "/api/qualitygates/project_status", q, &resp); err != nil {
		return nil, err
	}
	out := &QualityGateStatus{Status: resp.ProjectStatus.Status, Failed: []Condition{}}
	for _, cond := range resp.ProjectStatus.Conditions {
		if cond.Status == "ERROR" || cond.Status == "WARN" {
			out.Failed = append(out.Failed, cond)
		}
	}
	return out, nil
}
