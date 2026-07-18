// @author Seok Kyun. Choi.
// @since 2026-07-19
package grafana

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// Folder is a dashboard folder.
type Folder struct {
	ID        int64  `json:"id"`
	UID       string `json:"uid"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	ParentUID string `json:"parentUid,omitempty"`
}

// ListFolders lists the dashboard folders visible to the token.
func (c *Client) ListFolders() ([]Folder, error) {
	body, err := c.get(c.host + "/api/folders")
	if err != nil {
		return nil, fmt.Errorf("폴더 목록을 조회할 수 없습니다: %w", err)
	}
	var folders []Folder
	if err := json.Unmarshal(body, &folders); err != nil {
		return nil, fmt.Errorf("폴더 목록 응답을 파싱할 수 없습니다: %w", err)
	}
	return folders, nil
}

// GetFolder fetches a single folder by uid.
func (c *Client) GetFolder(uid string) (*Folder, error) {
	body, err := c.get(c.host + "/api/folders/" + url.PathEscape(uid))
	if err != nil {
		return nil, fmt.Errorf("폴더를 조회할 수 없습니다 (%s): %w", uid, err)
	}
	var folder Folder
	if err := json.Unmarshal(body, &folder); err != nil {
		return nil, fmt.Errorf("폴더 응답을 파싱할 수 없습니다: %w", err)
	}
	return &folder, nil
}
