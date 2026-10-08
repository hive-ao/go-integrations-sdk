// @author Seok Kyun. Choi.
// @since 2026-07-09
package dooray

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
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
		m, err := c.GetMember(r.OrganizationMemberID)
		if err != nil {
			members = append(members, Member{OrganizationMemberID: r.OrganizationMemberID})
			continue
		}
		members = append(members, *m)
	}
	return members, nil
}

// GetMember retrieves one member by organizationMemberId (GET
// /common/v1/members/{id}) with the regular API token. Department fields
// are not part of this response and stay empty.
func (c *Client) GetMember(memberID string) (*Member, error) {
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

// SearchMembersOptions holds the filters for SearchMembers. At least one
// must be set — the regular API refuses an unfiltered member listing.
type SearchMembersOptions struct {
	Name                   string   // matching mode is decided by the server
	ExternalEmailAddresses []string // external e-mail addresses
	UserCode               string
}

// SearchMembers searches organization members with the regular API token
// (GET /common/v1/members), following every page. It returns an error
// without calling the API when all filters are empty.
func (c *Client) SearchMembers(opts SearchMembersOptions) ([]Member, error) {
	var emails []string
	for _, e := range opts.ExternalEmailAddresses {
		if e = strings.TrimSpace(e); e != "" {
			emails = append(emails, e)
		}
	}
	name := strings.TrimSpace(opts.Name)
	userCode := strings.TrimSpace(opts.UserCode)
	if name == "" && userCode == "" && len(emails) == 0 {
		return nil, fmt.Errorf("search members: at least one of name, email, userCode is required")
	}

	const pageSize = 100
	var all []Member
	for page := 0; ; page++ {
		q := url.Values{}
		q.Set("page", fmt.Sprint(page))
		q.Set("size", fmt.Sprint(pageSize))
		if name != "" {
			q.Set("name", name)
		}
		if userCode != "" {
			q.Set("userCode", userCode)
		}
		if len(emails) > 0 {
			q.Set("externalEmailAddresses", strings.Join(emails, ","))
		}
		body, err := c.get(c.host + "/common/v1/members?" + q.Encode())
		if err != nil {
			return nil, fmt.Errorf("search members: %w", err)
		}
		var resp struct {
			TotalCount int `json:"totalCount"`
			Result     []struct {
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
			return nil, fmt.Errorf("parse members: %w", err)
		}
		for _, r := range resp.Result {
			all = append(all, Member{
				OrganizationMemberID: r.ID,
				Name:                 r.Name,
				Email:                r.ExternalEmailAddress,
				UserCode:             r.UserCode,
				OrganizationID:       r.DefaultOrganization.ID,
			})
		}
		if len(resp.Result) == 0 || (page+1)*pageSize >= resp.TotalCount {
			break
		}
	}
	return all, nil
}
