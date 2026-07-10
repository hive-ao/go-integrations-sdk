// @author Seok Kyun. Choi.
// @since 2026-07-10
package grafana

import (
	"encoding/json"
	"fmt"
	"time"
)

// GrafanaWebhook is the payload sent by a Grafana Alerting webhook contact
// point (Prometheus Alertmanager-compatible format).
type GrafanaWebhook struct {
	Receiver string  `json:"receiver"`
	Status   string  `json:"status"` // firing | resolved
	OrgID    int64   `json:"orgId"`
	GroupKey string  `json:"groupKey"`
	Alerts   []Alert `json:"alerts"`
}

// Alert is a single alert within a Grafana webhook payload.
type Alert struct {
	Status      string            `json:"status"` // firing | resolved
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	StartsAt    time.Time         `json:"startsAt"`
	EndsAt      time.Time         `json:"endsAt"`
	Fingerprint string            `json:"fingerprint"`
}

// ParseWebhook unmarshals a Grafana Alerting webhook payload and validates
// its shape: Status must be "firing" or "resolved", and Alerts must be
// non-empty. Grafana webhook contact points are typically registered as
// unauthenticated URLs, so callers rely on this shape check to reject
// unrelated requests before dispatching.
func ParseWebhook(payload []byte) (*GrafanaWebhook, error) {
	var wh GrafanaWebhook
	if err := json.Unmarshal(payload, &wh); err != nil {
		return nil, fmt.Errorf("grafana: parse webhook payload: %w", err)
	}

	if wh.Status != "firing" && wh.Status != "resolved" {
		return nil, fmt.Errorf("grafana: invalid status %q (want firing or resolved)", wh.Status)
	}
	if len(wh.Alerts) == 0 {
		return nil, fmt.Errorf("grafana: alerts is empty")
	}

	return &wh, nil
}
