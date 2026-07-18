// @author Seok Kyun. Choi.
// @since 2026-07-19
package grafana

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// LokiQueryResult is the decoded response of a Loki instant or range query.
type LokiQueryResult struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string       `json:"resultType"`
		Result     []LokiStream `json:"result"`
	} `json:"data"`
}

// LokiStream is a single log stream (a unique label set) with its matching
// log lines. Each entry in Values is [nanosecond-unix-timestamp, log line].
type LokiStream struct {
	Stream map[string]string `json:"stream"`
	Values [][2]string       `json:"values"`
}

// lokiProxyBase builds the Grafana datasource proxy base URL for the Loki
// HTTP API. Only this Loki-specific proxy path is used — never the generic
// /api/ds/query executor — so no other datasource type (e.g. a SQL
// datasource where "query" could mean arbitrary SQL) can be reached through
// these functions, and Loki's own write endpoint (/loki/api/v1/push) is
// simply never wrapped.
func (c *Client) lokiProxyBase(datasourceUID string) string {
	return c.host + "/api/datasources/proxy/uid/" + url.PathEscape(datasourceUID) + "/loki/api/v1"
}

func decodeLokiQueryResult(body []byte) (*LokiQueryResult, error) {
	var result LokiQueryResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("Loki 쿼리 응답을 파싱할 수 없습니다: %w", err)
	}
	return &result, nil
}

// QueryLokiRange runs a LogQL range query against the Loki datasource
// identified by datasourceUID, between start and end. limit <= 0 leaves the
// limit unset (Loki defaults to 100).
func (c *Client) QueryLokiRange(datasourceUID, query string, start, end time.Time, limit int) (*LokiQueryResult, error) {
	q := url.Values{}
	q.Set("query", query)
	q.Set("start", start.Format(time.RFC3339Nano))
	q.Set("end", end.Format(time.RFC3339Nano))
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	body, err := c.get(c.lokiProxyBase(datasourceUID) + "/query_range?" + q.Encode())
	if err != nil {
		return nil, fmt.Errorf("Loki range 쿼리를 실행할 수 없습니다 (%s): %w", datasourceUID, err)
	}
	return decodeLokiQueryResult(body)
}

// QueryLoki runs a LogQL instant query against the Loki datasource
// identified by datasourceUID, evaluated at ts. limit <= 0 leaves the limit
// unset (Loki defaults to 100).
func (c *Client) QueryLoki(datasourceUID, query string, ts time.Time, limit int) (*LokiQueryResult, error) {
	q := url.Values{}
	q.Set("query", query)
	q.Set("time", ts.Format(time.RFC3339Nano))
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	body, err := c.get(c.lokiProxyBase(datasourceUID) + "/query?" + q.Encode())
	if err != nil {
		return nil, fmt.Errorf("Loki 쿼리를 실행할 수 없습니다 (%s): %w", datasourceUID, err)
	}
	return decodeLokiQueryResult(body)
}

func decodeLokiStringList(body []byte) ([]string, error) {
	var resp struct {
		Data []string `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("Loki 응답을 파싱할 수 없습니다: %w", err)
	}
	return resp.Data, nil
}

// ListLokiLabels lists the label names known to the Loki datasource
// identified by datasourceUID.
func (c *Client) ListLokiLabels(datasourceUID string) ([]string, error) {
	body, err := c.get(c.lokiProxyBase(datasourceUID) + "/labels")
	if err != nil {
		return nil, fmt.Errorf("Loki 라벨 목록을 조회할 수 없습니다 (%s): %w", datasourceUID, err)
	}
	return decodeLokiStringList(body)
}

// ListLokiLabelValues lists the values seen for label on the Loki
// datasource identified by datasourceUID.
func (c *Client) ListLokiLabelValues(datasourceUID, label string) ([]string, error) {
	body, err := c.get(c.lokiProxyBase(datasourceUID) + "/label/" + url.PathEscape(label) + "/values")
	if err != nil {
		return nil, fmt.Errorf("Loki 라벨 값을 조회할 수 없습니다 (%s, %s): %w", datasourceUID, label, err)
	}
	return decodeLokiStringList(body)
}
