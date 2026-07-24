// @author Seok Kyun. Choi.
// @since 2026-07-09
package dooray

import (
	"encoding/json"
	"fmt"
	"time"
)

// Me represents the token owner's own member info.
type Me struct {
	ID                   string
	Name                 string
	UserCode             string
	ExternalEmailAddress string
	Nickname             string
}

// GetMe retrieves the member info for the token owner (GET
// /common/v1/members/me). Unlike member list/get, this uses the regular
// API token — no Admin API token is needed.
func (c *Client) GetMe() (*Me, error) {
	u := c.host + "/common/v1/members/me"
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get me: %w", err)
	}
	var resp struct {
		Result struct {
			ID                   string `json:"id"`
			Name                 string `json:"name"`
			UserCode             string `json:"userCode"`
			ExternalEmailAddress string `json:"externalEmailAddress"`
			Nickname             string `json:"nickname"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse me: %w", err)
	}
	r := resp.Result
	return &Me{ID: r.ID, Name: r.Name, UserCode: r.UserCode, ExternalEmailAddress: r.ExternalEmailAddress, Nickname: r.Nickname}, nil
}

// Member is a Dooray project member, optionally enriched with a linked
// GitLab account and department info (Organization/Department/Group/GitLab
// fields are left zero-value when the caller hasn't enriched them —
// FetchMembers never populates GitLab*, Department*, or Group*).
type Member struct {
	OrganizationMemberID string
	Name                 string
	Email                string // externalEmailAddress
	UserCode             string
	OrganizationID       string // defaultOrganization.id
	OrganizationName     string // caller-enriched (e.g. via AdminClient); empty unless set
	DepartmentID         string // caller-enriched (e.g. via AdminClient department-members); final (leaf) department
	DepartmentName       string // caller-enriched; leaf department's name only
	DepartmentPath       string // caller-enriched; full path from root, e.g. "회사/개발본부/개발1팀"
	GroupID              string // caller-enriched; nearest ancestor (including self) classified as a "group"; empty if none
	GroupName            string // caller-enriched; that group's name
	GitLabID             string
	GitLabUsername       string
	GitLabName           string
}

// FetchMembers retrieves all members of a project.
func (c *Client) FetchMembers(projectID string) ([]Member, error) {
	body, err := c.get(c.projectBase(projectID) + "/members?size=100")
	if err != nil {
		return nil, fmt.Errorf("fetch members: %w", err)
	}
	var resp struct {
		Result []struct {
			OrganizationMemberID string `json:"organizationMemberId"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse members: %w", err)
	}

	members := make([]Member, 0, len(resp.Result))
	for _, r := range resp.Result {
		time.Sleep(150 * time.Millisecond) // Dooray API 429 방지
		m, err := c.fetchMemberDetail(r.OrganizationMemberID)
		if err != nil {
			members = append(members, Member{OrganizationMemberID: r.OrganizationMemberID})
			continue
		}
		members = append(members, *m)
	}
	return members, nil
}

func (c *Client) fetchMemberDetail(memberID string) (*Member, error) {
	body, err := c.get(c.host + "/common/v1/members/" + memberID)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Result struct {
			ID                   string `json:"id"`
			Name                 string `json:"name"`
			UserCode             string `json:"userCode"`
			ExternalEmailAddress string `json:"externalEmailAddress"`
			DefaultOrganization  struct {
				ID string `json:"id"`
			} `json:"defaultOrganization"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse member detail: %w", err)
	}
	return &Member{
		OrganizationMemberID: resp.Result.ID,
		Name:                 resp.Result.Name,
		Email:                resp.Result.ExternalEmailAddress,
		UserCode:             resp.Result.UserCode,
		OrganizationID:       resp.Result.DefaultOrganization.ID,
	}, nil
}
