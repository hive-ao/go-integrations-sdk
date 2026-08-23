// @author Seok Kyun. Choi.
// @since 2026-08-23
package grafana

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"time"
)

// TraceSummary is a single entry in a Tempo trace search result.
type TraceSummary struct {
	TraceID           string `json:"traceID"`
	RootServiceName   string `json:"rootServiceName,omitempty"`
	RootTraceName     string `json:"rootTraceName,omitempty"`
	StartTimeUnixNano string `json:"startTimeUnixNano,omitempty"`
	DurationMs        int64  `json:"durationMs,omitempty"`
}

// tempoProxyBase builds the Grafana datasource proxy base URL for the
// Tempo HTTP API. Only this Tempo-specific proxy path is used — never the
// generic /api/ds/query executor.
func (c *Client) tempoProxyBase(datasourceUID string) string {
	return c.host + "/api/datasources/proxy/uid/" + url.PathEscape(datasourceUID)
}

// SearchTraces runs a TraceQL search against the Tempo datasource
// identified by datasourceUID, between start and end. limit <= 0 leaves
// the limit unset (Tempo applies its own default).
func (c *Client) SearchTraces(datasourceUID, traceQL string, start, end time.Time, limit int) ([]TraceSummary, error) {
	q := url.Values{}
	q.Set("q", traceQL)
	q.Set("start", strconv.FormatInt(start.Unix(), 10))
	q.Set("end", strconv.FormatInt(end.Unix(), 10))
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	body, err := c.get(c.tempoProxyBase(datasourceUID) + "/api/search?" + q.Encode())
	if err != nil {
		return nil, fmt.Errorf("Tempo 트레이스를 검색할 수 없습니다 (%s): %w", datasourceUID, err)
	}
	var resp struct {
		Traces []TraceSummary `json:"traces"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("Tempo 검색 응답을 파싱할 수 없습니다: %w", err)
	}
	return resp.Traces, nil
}

// GetTrace fetches a single trace by ID, as OpenTelemetry-compatible JSON.
// Left as raw JSON — the span tree is large and its shape is OpenTelemetry's,
// not Grafana's, so no Go struct is imposed on it (same reasoning as
// Dashboard.Model).
func (c *Client) GetTrace(datasourceUID, traceID string) (json.RawMessage, error) {
	body, err := c.get(c.tempoProxyBase(datasourceUID) + "/api/traces/" + url.PathEscape(traceID))
	if err != nil {
		return nil, fmt.Errorf("Tempo 트레이스를 조회할 수 없습니다 (%s, %s): %w", datasourceUID, traceID, err)
	}
	return json.RawMessage(body), nil
}

// ListTempoTagNames lists every tag name known to the Tempo datasource
// identified by datasourceUID. Tempo groups tags by scope (resource, span,
// intrinsic, ...); this flattens all scopes into one deduplicated, sorted
// list — callers needing the scope breakdown are not the target use case
// here (browsing "what tags exist" to build a search query).
func (c *Client) ListTempoTagNames(datasourceUID string) ([]string, error) {
	body, err := c.get(c.tempoProxyBase(datasourceUID) + "/api/v2/search/tags")
	if err != nil {
		return nil, fmt.Errorf("Tempo 태그 목록을 조회할 수 없습니다 (%s): %w", datasourceUID, err)
	}
	var resp struct {
		Scopes []struct {
			Name string   `json:"name"`
			Tags []string `json:"tags"`
		} `json:"scopes"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("Tempo 태그 응답을 파싱할 수 없습니다: %w", err)
	}

	seen := map[string]bool{}
	var tags []string
	for _, scope := range resp.Scopes {
		for _, t := range scope.Tags {
			if !seen[t] {
				seen[t] = true
				tags = append(tags, t)
			}
		}
	}
	sort.Strings(tags)
	return tags, nil
}

// ListTempoTagValues lists the values seen for tag on the Tempo datasource
// identified by datasourceUID. Tempo reports a type alongside each value
// (e.g. "string"); this returns only the values, matching the CLI/MCP
// contract of a flat value list.
func (c *Client) ListTempoTagValues(datasourceUID, tag string) ([]string, error) {
	body, err := c.get(c.tempoProxyBase(datasourceUID) + "/api/v2/search/tag/" + url.PathEscape(tag) + "/values")
	if err != nil {
		return nil, fmt.Errorf("Tempo 태그 값을 조회할 수 없습니다 (%s, %s): %w", datasourceUID, tag, err)
	}
	var resp struct {
		TagValues []struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		} `json:"tagValues"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("Tempo 태그 값 응답을 파싱할 수 없습니다: %w", err)
	}
	values := make([]string, len(resp.TagValues))
	for i, v := range resp.TagValues {
		values[i] = v.Value
	}
	return values, nil
}
