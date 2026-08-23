// @author Seok Kyun. Choi.
// @since 2026-08-23
package grafana

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// AlertRule is a Grafana-managed alert rule, as returned by the
// provisioning API.
type AlertRule struct {
	UID          string            `json:"uid"`
	Title        string            `json:"title"`
	FolderUID    string            `json:"folderUID"`
	RuleGroup    string            `json:"ruleGroup"`
	Condition    string            `json:"condition"`
	For          string            `json:"for"`
	NoDataState  string            `json:"noDataState"`
	ExecErrState string            `json:"execErrState"`
	IsPaused     bool              `json:"isPaused"`
	Labels       map[string]string `json:"labels,omitempty"`
	Annotations  map[string]string `json:"annotations,omitempty"`
}

// ListAlertRules lists every Grafana-managed alert rule.
func (c *Client) ListAlertRules() ([]AlertRule, error) {
	body, err := c.get(c.host + "/api/v1/provisioning/alert-rules")
	if err != nil {
		return nil, fmt.Errorf("알림 규칙 목록을 조회할 수 없습니다: %w", err)
	}
	var rules []AlertRule
	if err := json.Unmarshal(body, &rules); err != nil {
		return nil, fmt.Errorf("알림 규칙 목록 응답을 파싱할 수 없습니다: %w", err)
	}
	return rules, nil
}

// GetAlertRule fetches a single alert rule by uid.
func (c *Client) GetAlertRule(uid string) (*AlertRule, error) {
	body, err := c.get(c.host + "/api/v1/provisioning/alert-rules/" + url.PathEscape(uid))
	if err != nil {
		return nil, fmt.Errorf("알림 규칙을 조회할 수 없습니다 (%s): %w", uid, err)
	}
	var rule AlertRule
	if err := json.Unmarshal(body, &rule); err != nil {
		return nil, fmt.Errorf("알림 규칙 응답을 파싱할 수 없습니다: %w", err)
	}
	return &rule, nil
}

// ContactPoint is a Grafana notification contact point. Settings is masked
// before being returned — Grafana's own API omits fields marked "secure"
// (e.g. Slack/webhook tokens configured as secure settings), but plain
// settings can still carry sensitive values (e.g. a webhook URL with an
// embedded token), so any key matching a known-sensitive pattern is
// redacted regardless.
type ContactPoint struct {
	UID      string         `json:"uid"`
	Name     string         `json:"name"`
	Type     string         `json:"type"`
	Settings map[string]any `json:"settings,omitempty"`
}

// sensitiveSettingKeys are Settings keys masked by maskContactPointSettings,
// matched case-insensitively as a substring.
var sensitiveSettingKeys = []string{"token", "password", "secret", "apikey", "api_key", "url", "authorization"}

func maskContactPointSettings(settings map[string]any) map[string]any {
	masked := make(map[string]any, len(settings))
	for k, v := range settings {
		lower := strings.ToLower(k)
		sensitive := false
		for _, pattern := range sensitiveSettingKeys {
			if strings.Contains(lower, pattern) {
				sensitive = true
				break
			}
		}
		if sensitive {
			masked[k] = "***"
		} else {
			masked[k] = v
		}
	}
	return masked
}

// ListContactPoints lists every notification contact point. Settings
// values matching a known-sensitive key pattern (token, password, url,
// etc.) are masked — see ContactPoint.
func (c *Client) ListContactPoints() ([]ContactPoint, error) {
	body, err := c.get(c.host + "/api/v1/provisioning/contact-points")
	if err != nil {
		return nil, fmt.Errorf("컨택트 포인트 목록을 조회할 수 없습니다: %w", err)
	}
	var points []ContactPoint
	if err := json.Unmarshal(body, &points); err != nil {
		return nil, fmt.Errorf("컨택트 포인트 목록 응답을 파싱할 수 없습니다: %w", err)
	}
	for i := range points {
		points[i].Settings = maskContactPointSettings(points[i].Settings)
	}
	return points, nil
}

// GetNotificationPolicyTree fetches the notification routing policy tree.
// It is left as raw JSON — the tree is recursive (routes nest routes) and
// forcing it into a fixed Go struct risks silently dropping fields Grafana
// adds later, the same reasoning as Dashboard.Model.
func (c *Client) GetNotificationPolicyTree() (json.RawMessage, error) {
	body, err := c.get(c.host + "/api/v1/provisioning/policies")
	if err != nil {
		return nil, fmt.Errorf("알림 라우팅 정책을 조회할 수 없습니다: %w", err)
	}
	return json.RawMessage(body), nil
}

// FiringAlert is a currently firing (or recently resolved) alert, as
// reported by Grafana's embedded Alertmanager.
type FiringAlert struct {
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	StartsAt    string            `json:"startsAt"`
	EndsAt      string            `json:"endsAt"`
	Status      struct {
		State string `json:"state"`
	} `json:"status"`
	Fingerprint string `json:"fingerprint"`
}

// ListFiringAlerts lists every alert currently known to Grafana's embedded
// Alertmanager (firing, suppressed, or recently resolved).
func (c *Client) ListFiringAlerts() ([]FiringAlert, error) {
	body, err := c.get(c.host + "/api/alertmanager/grafana/api/v2/alerts")
	if err != nil {
		return nil, fmt.Errorf("발화 중인 알림 목록을 조회할 수 없습니다: %w", err)
	}
	var alerts []FiringAlert
	if err := json.Unmarshal(body, &alerts); err != nil {
		return nil, fmt.Errorf("발화 중인 알림 응답을 파싱할 수 없습니다: %w", err)
	}
	return alerts, nil
}
