// @author Seok Kyun. Choi.
// @since 2026-07-19
package grafana

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// DashboardSearchResult is a single entry in a dashboard search result.
type DashboardSearchResult struct {
	ID          int64    `json:"id"`
	UID         string   `json:"uid"`
	Title       string   `json:"title"`
	URI         string   `json:"uri"`
	URL         string   `json:"url"`
	Type        string   `json:"type"`
	Tags        []string `json:"tags"`
	FolderID    int64    `json:"folderId"`
	FolderUID   string   `json:"folderUid"`
	FolderTitle string   `json:"folderTitle"`
}

// ListDashboards searches dashboards by title/tag query. An empty query
// returns every dashboard visible to the token.
func (c *Client) ListDashboards(query string) ([]DashboardSearchResult, error) {
	q := url.Values{}
	q.Set("type", "dash-db")
	if query != "" {
		q.Set("query", query)
	}
	body, err := c.get(c.host + "/api/search?" + q.Encode())
	if err != nil {
		return nil, fmt.Errorf("대시보드 목록을 조회할 수 없습니다: %w", err)
	}
	var results []DashboardSearchResult
	if err := json.Unmarshal(body, &results); err != nil {
		return nil, fmt.Errorf("대시보드 목록 응답을 파싱할 수 없습니다: %w", err)
	}
	return results, nil
}

// DashboardMeta carries metadata about a dashboard (folder, version, URL) as
// returned alongside its JSON model.
type DashboardMeta struct {
	Type      string `json:"type"`
	Slug      string `json:"slug"`
	URL       string `json:"url"`
	FolderUID string `json:"folderUid"`
	Version   int    `json:"version"`
}

// Dashboard is a dashboard's JSON model and metadata, as returned by the
// Grafana API. Model is left as raw JSON — the dashboard schema is large and
// version-dependent, and callers typically only need a handful of fields.
type Dashboard struct {
	Model json.RawMessage `json:"dashboard"`
	Meta  DashboardMeta   `json:"meta"`
}

// GetDashboard fetches a single dashboard by uid, including its full JSON
// model.
func (c *Client) GetDashboard(uid string) (*Dashboard, error) {
	body, err := c.get(c.host + "/api/dashboards/uid/" + url.PathEscape(uid))
	if err != nil {
		return nil, fmt.Errorf("대시보드를 조회할 수 없습니다 (%s): %w", uid, err)
	}
	var dash Dashboard
	if err := json.Unmarshal(body, &dash); err != nil {
		return nil, fmt.Errorf("대시보드 응답을 파싱할 수 없습니다: %w", err)
	}
	return &dash, nil
}
