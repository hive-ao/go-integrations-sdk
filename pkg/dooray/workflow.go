// @author Seok Kyun. Choi.
// @since 2026-07-16
package dooray

import (
	"encoding/json"
	"fmt"
)

// Workflow represents one workflow (status) defined on a Dooray project.
type Workflow struct {
	ID    string
	Name  string
	Class string // backlog | registered | working | closed
	Order int
}

// ListWorkflows lists every workflow defined on a project. Workflows are a
// small, fixed-size set (usually under a dozen) — the endpoint is not
// paginated, unlike ListTags.
func (c *Client) ListWorkflows(projectID string) ([]Workflow, error) {
	u := c.projectBase(projectID) + "/workflows"
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("list workflows: %w", err)
	}
	var resp struct {
		Result []struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Class string `json:"class"`
			Order int    `json:"order"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse workflows: %w", err)
	}
	workflows := make([]Workflow, len(resp.Result))
	for i, r := range resp.Result {
		workflows[i] = Workflow{ID: r.ID, Name: r.Name, Class: r.Class, Order: r.Order}
	}
	return workflows, nil
}
