// @author Seok Kyun. Choi.
// @since 2026-07-26
package dooray

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// Milestone represents a Dooray project stage.
type Milestone struct {
	ID        string
	Name      string
	Status    string
	StartedAt string
	EndedAt   string
	ClosedAt  string
	CreatedAt string
	UpdatedAt string
}

// CreateMilestoneInput holds fields used to create a project stage.
type CreateMilestoneInput struct {
	Name      string
	StartedAt string
	EndedAt   string
}

// UpdateMilestoneInput holds fields used to update a project stage.
type UpdateMilestoneInput struct {
	Name      string
	Status    string
	StartedAt string
	EndedAt   string
}

// ListMilestonesOptions holds pagination and status filtering.
type ListMilestonesOptions struct {
	Status string
	Page   int
	Size   int
}

// CreateMilestone creates a project stage and returns its ID.
func (c *Client) CreateMilestone(projectID string, in CreateMilestoneInput) (string, error) {
	data, err := c.postJSON(c.projectBase(projectID)+"/milestones", map[string]string{
		"name": in.Name, "startedAt": in.StartedAt, "endedAt": in.EndedAt,
	})
	if err != nil {
		return "", fmt.Errorf("create milestone: %w", err)
	}
	var resp struct {
		Result struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse create milestone response: %w", err)
	}
	return resp.Result.ID, nil
}

// ListMilestones lists one page of project stages.
func (c *Client) ListMilestones(projectID string, opts ListMilestonesOptions) ([]Milestone, int, error) {
	size := opts.Size
	if size <= 0 {
		size = 20
	}
	params := url.Values{
		"page": {strconv.Itoa(opts.Page)},
		"size": {strconv.Itoa(size)},
	}
	if opts.Status != "" {
		params.Set("status", opts.Status)
	}
	body, err := c.get(c.projectBase(projectID) + "/milestones?" + params.Encode())
	if err != nil {
		return nil, 0, fmt.Errorf("list milestones: %w", err)
	}
	var resp struct {
		Result     []milestoneRaw `json:"result"`
		TotalCount int            `json:"totalCount"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, 0, fmt.Errorf("parse milestones: %w", err)
	}
	items := make([]Milestone, len(resp.Result))
	for i, item := range resp.Result {
		items[i] = item.milestone()
	}
	return items, resp.TotalCount, nil
}

// GetMilestone retrieves one project stage.
func (c *Client) GetMilestone(projectID, milestoneID string) (*Milestone, error) {
	body, err := c.get(c.projectBase(projectID) + "/milestones/" + milestoneID)
	if err != nil {
		return nil, fmt.Errorf("get milestone: %w", err)
	}
	var resp struct {
		Result milestoneRaw `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse milestone: %w", err)
	}
	item := resp.Result.milestone()
	return &item, nil
}

// UpdateMilestone updates a project stage.
func (c *Client) UpdateMilestone(projectID, milestoneID string, in UpdateMilestoneInput) error {
	_, err := c.sendJSON(http.MethodPut, c.projectBase(projectID)+"/milestones/"+milestoneID, map[string]string{
		"name": in.Name, "status": in.Status, "startedAt": in.StartedAt, "endedAt": in.EndedAt,
	})
	if err != nil {
		return fmt.Errorf("update milestone: %w", err)
	}
	return nil
}

type milestoneRaw struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	StartedAt string `json:"startedAt"`
	EndedAt   string `json:"endedAt"`
	ClosedAt  string `json:"closedAt"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

func (r milestoneRaw) milestone() Milestone {
	return Milestone{
		ID: r.ID, Name: r.Name, Status: r.Status, StartedAt: r.StartedAt,
		EndedAt: r.EndedAt, ClosedAt: r.ClosedAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}
