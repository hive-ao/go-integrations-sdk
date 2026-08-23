// @author Seok Kyun. Choi.
// @since 2026-08-23
package grafana

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// PromQueryResult is the decoded response of a Prometheus instant or range
// query. Result is left as raw JSON — its shape depends on ResultType
// (vector/matrix/scalar/string) and callers that need to render it decode
// based on that field, the same way Dashboard.Model is left raw.
type PromQueryResult struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string          `json:"resultType"`
		Result     json.RawMessage `json:"result"`
	} `json:"data"`
}

// PromMetadata describes a single Prometheus metric's type, help text, and
// unit, as returned by the metadata endpoint.
type PromMetadata struct {
	Type string `json:"type"`
	Help string `json:"help"`
	Unit string `json:"unit"`
}

// promProxyBase builds the Grafana datasource proxy base URL for the
// Prometheus HTTP API. Only this Prometheus-specific proxy path is used —
// never the generic /api/ds/query executor — so no other datasource type
// can be reached through these functions, and Prometheus's own write
// endpoints (remote_write etc.) are simply never wrapped.
func (c *Client) promProxyBase(datasourceUID string) string {
	return c.host + "/api/datasources/proxy/uid/" + url.PathEscape(datasourceUID) + "/api/v1"
}

func decodePromQueryResult(body []byte) (*PromQueryResult, error) {
	var result PromQueryResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("Prometheus 쿼리 응답을 파싱할 수 없습니다: %w", err)
	}
	return &result, nil
}

func decodePromStringList(body []byte) ([]string, error) {
	var resp struct {
		Data []string `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("Prometheus 응답을 파싱할 수 없습니다: %w", err)
	}
	return resp.Data, nil
}

// QueryPrometheus runs a PromQL instant query against the Prometheus
// datasource identified by datasourceUID, evaluated at ts.
func (c *Client) QueryPrometheus(datasourceUID, query string, ts time.Time) (*PromQueryResult, error) {
	q := url.Values{}
	q.Set("query", query)
	q.Set("time", ts.Format(time.RFC3339Nano))
	body, err := c.get(c.promProxyBase(datasourceUID) + "/query?" + q.Encode())
	if err != nil {
		return nil, fmt.Errorf("Prometheus 쿼리를 실행할 수 없습니다 (%s): %w", datasourceUID, err)
	}
	return decodePromQueryResult(body)
}

// QueryPrometheusRange runs a PromQL range query against the Prometheus
// datasource identified by datasourceUID, between start and end at the
// given step.
func (c *Client) QueryPrometheusRange(datasourceUID, query string, start, end time.Time, step time.Duration) (*PromQueryResult, error) {
	q := url.Values{}
	q.Set("query", query)
	q.Set("start", start.Format(time.RFC3339Nano))
	q.Set("end", end.Format(time.RFC3339Nano))
	q.Set("step", strconv.FormatFloat(step.Seconds(), 'f', -1, 64))
	body, err := c.get(c.promProxyBase(datasourceUID) + "/query_range?" + q.Encode())
	if err != nil {
		return nil, fmt.Errorf("Prometheus range 쿼리를 실행할 수 없습니다 (%s): %w", datasourceUID, err)
	}
	return decodePromQueryResult(body)
}

// ListPrometheusMetrics lists every metric name known to the Prometheus
// datasource identified by datasourceUID.
func (c *Client) ListPrometheusMetrics(datasourceUID string) ([]string, error) {
	body, err := c.get(c.promProxyBase(datasourceUID) + "/label/__name__/values")
	if err != nil {
		return nil, fmt.Errorf("Prometheus 메트릭 목록을 조회할 수 없습니다 (%s): %w", datasourceUID, err)
	}
	return decodePromStringList(body)
}

// ListPrometheusLabels lists the label names known to the Prometheus
// datasource identified by datasourceUID.
func (c *Client) ListPrometheusLabels(datasourceUID string) ([]string, error) {
	body, err := c.get(c.promProxyBase(datasourceUID) + "/labels")
	if err != nil {
		return nil, fmt.Errorf("Prometheus 라벨 목록을 조회할 수 없습니다 (%s): %w", datasourceUID, err)
	}
	return decodePromStringList(body)
}

// ListPrometheusLabelValues lists the values seen for label on the
// Prometheus datasource identified by datasourceUID.
func (c *Client) ListPrometheusLabelValues(datasourceUID, label string) ([]string, error) {
	body, err := c.get(c.promProxyBase(datasourceUID) + "/label/" + url.PathEscape(label) + "/values")
	if err != nil {
		return nil, fmt.Errorf("Prometheus 라벨 값을 조회할 수 없습니다 (%s, %s): %w", datasourceUID, label, err)
	}
	return decodePromStringList(body)
}

// ListPrometheusMetadata fetches type/help/unit metadata for metrics on the
// Prometheus datasource identified by datasourceUID. metric narrows to a
// single metric name; empty returns metadata for every metric.
func (c *Client) ListPrometheusMetadata(datasourceUID, metric string) (map[string][]PromMetadata, error) {
	q := url.Values{}
	if metric != "" {
		q.Set("metric", metric)
	}
	u := c.promProxyBase(datasourceUID) + "/metadata"
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("Prometheus 메트릭 메타데이터를 조회할 수 없습니다 (%s): %w", datasourceUID, err)
	}
	var resp struct {
		Data map[string][]PromMetadata `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("Prometheus 메타데이터 응답을 파싱할 수 없습니다: %w", err)
	}
	return resp.Data, nil
}

// ListPrometheusSeries lists the label sets of time series matching any of
// matches (PromQL series selectors, e.g. `up{job="api"}`) between start and
// end, on the Prometheus datasource identified by datasourceUID.
func (c *Client) ListPrometheusSeries(datasourceUID string, matches []string, start, end time.Time) ([]map[string]string, error) {
	q := url.Values{}
	for _, m := range matches {
		q.Add("match[]", m)
	}
	q.Set("start", start.Format(time.RFC3339Nano))
	q.Set("end", end.Format(time.RFC3339Nano))
	body, err := c.get(c.promProxyBase(datasourceUID) + "/series?" + q.Encode())
	if err != nil {
		return nil, fmt.Errorf("Prometheus 시리즈를 조회할 수 없습니다 (%s): %w", datasourceUID, err)
	}
	var resp struct {
		Data []map[string]string `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("Prometheus 시리즈 응답을 파싱할 수 없습니다: %w", err)
	}
	return resp.Data, nil
}
