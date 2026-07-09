// @author Seok Kyun. Choi.
// @since 2026-07-09
package gitlab

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Client is a GitLab API client.
type Client struct {
	host       string
	token      string
	httpClient *http.Client
}

// New creates a GitLab API client.
func New(host, token string) *Client {
	return &Client{
		host:  host,
		token: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) get(u string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", u, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gitlab API status %d: %s", resp.StatusCode, body)
	}
	return body, nil
}

// Event represents a single entry from the GitLab user events API.
type Event struct {
	ID         int64     `json:"id"`
	ProjectID  int64     `json:"project_id"`
	ActionName string    `json:"action_name"`
	TargetType string    `json:"target_type"`
	CreatedAt  time.Time `json:"created_at"`
	PushData   *PushData `json:"push_data"`
}

// PushData holds commit information attached to push events.
type PushData struct {
	CommitCount int    `json:"commit_count"`
	Ref         string `json:"ref"`
}

// ProjectInfo represents a GitLab project summary as returned by FetchProject.
type ProjectInfo struct {
	ID                int64  `json:"id"`
	PathWithNamespace string `json:"path_with_namespace"`
}

// FetchUserEvents returns one page of events for a GitLab user filtered by date range.
// after and before are YYYY-MM-DD strings. page is 1-based.
// Returns an empty slice when there are no more events.
func (c *Client) FetchUserEvents(userID int64, after, before string, page int) ([]Event, error) {
	u := fmt.Sprintf("%s/api/v4/users/%d/events?after=%s&before=%s&per_page=100&page=%d",
		c.host, userID, url.QueryEscape(after), url.QueryEscape(before), page)
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("fetch user events: %w", err)
	}
	var events []Event
	if err := json.Unmarshal(body, &events); err != nil {
		return nil, fmt.Errorf("parse events: %w", err)
	}
	return events, nil
}

// FetchProject returns project info by GitLab project ID.
func (c *Client) FetchProject(projectID int64) (*ProjectInfo, error) {
	u := fmt.Sprintf("%s/api/v4/projects/%d", c.host, projectID)
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("fetch project: %w", err)
	}
	var info ProjectInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, fmt.Errorf("parse project: %w", err)
	}
	return &info, nil
}

// FetchGroupMembers returns one page of members from a GitLab group, including inherited members.
// group is the group path (e.g. "my-org/team-a") or numeric group ID.
// page is 1-based. Returns an empty slice when there are no more members.
func (c *Client) FetchGroupMembers(group string, page int) ([]User, error) {
	u := fmt.Sprintf("%s/api/v4/groups/%s/members/all?per_page=100&page=%d",
		c.host, url.PathEscape(group), page)
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("fetch group members: %w", err)
	}
	var users []User
	if err := json.Unmarshal(body, &users); err != nil {
		return nil, fmt.Errorf("parse members: %w", err)
	}
	return users, nil
}

// FindUserByEmail searches GitLab users by email and returns the matching user.
// Returns nil if no match is found.
func (c *Client) FindUserByEmail(email string) (*User, error) {
	u := fmt.Sprintf("%s/api/v4/users?search=%s&per_page=10", c.host, url.QueryEscape(email))
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	var users []User
	if err := json.Unmarshal(body, &users); err != nil {
		return nil, fmt.Errorf("parse users: %w", err)
	}

	// 이메일 정확히 일치하는 사용자 반환
	for _, u := range users {
		if u.Email == email {
			return &u, nil
		}
	}
	// 이메일이 응답에 포함되지 않은 경우(프라이버시 설정) 첫 번째 결과 반환
	if len(users) == 1 {
		return &users[0], nil
	}
	return nil, nil
}
