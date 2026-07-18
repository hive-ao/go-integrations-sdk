// @author Seok Kyun. Choi.
// @since 2026-07-19
package grafana

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// Datasource describes a configured Grafana datasource. Secure fields
// (credentials) are never included — the Grafana API itself omits them from
// this response.
type Datasource struct {
	ID        int64  `json:"id"`
	UID       string `json:"uid"`
	OrgID     int64  `json:"orgId"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	TypeName  string `json:"typeName"`
	Access    string `json:"access"`
	URL       string `json:"url"`
	IsDefault bool   `json:"isDefault"`
	ReadOnly  bool   `json:"readOnly"`
}

// ListDatasources lists the datasources configured in the organization.
func (c *Client) ListDatasources() ([]Datasource, error) {
	body, err := c.get(c.host + "/api/datasources")
	if err != nil {
		return nil, fmt.Errorf("데이터소스 목록을 조회할 수 없습니다: %w", err)
	}
	var datasources []Datasource
	if err := json.Unmarshal(body, &datasources); err != nil {
		return nil, fmt.Errorf("데이터소스 목록 응답을 파싱할 수 없습니다: %w", err)
	}
	return datasources, nil
}

// GetDatasource fetches a single datasource by uid.
func (c *Client) GetDatasource(uid string) (*Datasource, error) {
	body, err := c.get(c.host + "/api/datasources/uid/" + url.PathEscape(uid))
	if err != nil {
		return nil, fmt.Errorf("데이터소스를 조회할 수 없습니다 (%s): %w", uid, err)
	}
	var datasource Datasource
	if err := json.Unmarshal(body, &datasource); err != nil {
		return nil, fmt.Errorf("데이터소스 응답을 파싱할 수 없습니다: %w", err)
	}
	return &datasource, nil
}
