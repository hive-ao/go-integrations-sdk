// @author Seok Kyun. Choi.
// @since 2026-07-09
package dooray

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// AdminClient is a minimal Dooray Admin API HTTP client. It authenticates
// against a separate host and token from the regular Client — Dooray's
// Admin API (org-wide member/organization listing) requires its own token,
// issued separately by Dooray on request (Basic plan or higher).
type AdminClient struct {
	host       string
	token      string
	httpClient *http.Client
}

// NewAdmin creates an Admin API client for the given host and token.
func NewAdmin(host, token string) *AdminClient {
	return &AdminClient{
		host:  host,
		token: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *AdminClient) get(u string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+c.token)
	return doHTTP(c.httpClient, req)
}

// AdminMember represents one member entry from ListMembers/GetMember.
type AdminMember struct {
	ID                   string
	Name                 string
	UserCode             string
	ExternalEmailAddress string
	TenantMemberRole     string // owner | admin | member | guest | leaver
}

type adminMemberDTO struct {
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	UserCode             string `json:"userCode"`
	ExternalEmailAddress string `json:"externalEmailAddress"`
	TenantMemberRole     string `json:"tenantMemberRole"`
}

func (d adminMemberDTO) toMember() AdminMember {
	return AdminMember{ID: d.ID, Name: d.Name, UserCode: d.UserCode, ExternalEmailAddress: d.ExternalEmailAddress, TenantMemberRole: d.TenantMemberRole}
}

// ListMembersOptions holds filters for ListMembers.
type ListMembersOptions struct {
	ExternalEmailAddress string
	UserCode             string
	TenantMemberRole     string // set to "leaver" to include former members (excluded by default)
}

// ListMembers lists every organization member matching opts, looping
// through all pages internally — unlike the regular API's
// GET /common/v1/members, this endpoint has no required filter and
// supports free listing.
func (c *AdminClient) ListMembers(opts ListMembersOptions) ([]AdminMember, int, error) {
	const pageSize = 100
	var all []AdminMember
	total := 0
	for page := 0; ; page++ {
		u := fmt.Sprintf("%s/admin/v1/members?page=%d&size=%d", c.host, page, pageSize)
		if opts.ExternalEmailAddress != "" {
			u += "&externalEmailAddress=" + url.QueryEscape(opts.ExternalEmailAddress)
		}
		if opts.UserCode != "" {
			u += "&userCode=" + url.QueryEscape(opts.UserCode)
		}
		if opts.TenantMemberRole != "" {
			u += "&tenantMemberRole=" + url.QueryEscape(opts.TenantMemberRole)
		}

		body, err := c.get(u)
		if err != nil {
			return nil, 0, fmt.Errorf("list members: %w", err)
		}
		var resp struct {
			TotalCount int              `json:"totalCount"`
			Result     []adminMemberDTO `json:"result"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, 0, fmt.Errorf("parse members: %w", err)
		}
		total = resp.TotalCount
		for _, r := range resp.Result {
			all = append(all, r.toMember())
		}
		if len(resp.Result) == 0 || (page+1)*pageSize >= resp.TotalCount {
			break
		}
	}
	return all, total, nil
}

// GetMember retrieves detail for one member by ID.
func (c *AdminClient) GetMember(memberID string) (*AdminMember, error) {
	u := c.host + "/admin/v1/members/" + memberID
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get member: %w", err)
	}
	var resp struct {
		Result adminMemberDTO `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse member: %w", err)
	}
	m := resp.Result.toMember()
	return &m, nil
}

// AdminOrganization represents one organization entry from ListOrganizations.
type AdminOrganization struct {
	ID          string
	Name        string
	Code        string
	Description string
}

// ListOrganizations lists the tenant's sub-organizations. Dooray does not
// paginate this endpoint — it always returns the full list. There is no
// single-organization detail endpoint.
func (c *AdminClient) ListOrganizations() ([]AdminOrganization, error) {
	u := c.host + "/admin/v1/organizations"
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	var resp struct {
		Result []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse organizations: %w", err)
	}
	orgs := make([]AdminOrganization, len(resp.Result))
	for i, r := range resp.Result {
		orgs[i] = AdminOrganization{ID: r.ID, Name: r.Name, Code: r.Code, Description: r.Description}
	}
	return orgs, nil
}

// AdminDepartment represents one department entry from ListDepartments.
type AdminDepartment struct {
	ID             string
	ExternalKey    string
	Name           string
	MemberCount    int
	PrimaryFlag    bool // true면 소속 조직(organization)의 최상위 부서
	OrganizationID string
}

type adminDepartmentDTO struct {
	ID           flexID `json:"id"`
	ExternalKey  string `json:"externalKey"`
	Name         string `json:"name"`
	MemberCount  int    `json:"memberCount"`
	PrimaryFlag  bool   `json:"primaryFlag"`
	Organization struct {
		ID flexID `json:"id"`
	} `json:"organization"`
}

func (d adminDepartmentDTO) toDepartment() AdminDepartment {
	return AdminDepartment{
		ID:             string(d.ID),
		ExternalKey:    d.ExternalKey,
		Name:           d.Name,
		MemberCount:    d.MemberCount,
		PrimaryFlag:    d.PrimaryFlag,
		OrganizationID: string(d.Organization.ID),
	}
}

// ListDepartmentsOptions holds filters for ListDepartments.
type ListDepartmentsOptions struct {
	// ParentDepartmentID, when set, limits the result to the direct
	// children of that department.
	ParentDepartmentID string
	// TopLevelOnly requests type=organization — only each organization's
	// root department. Combine with an empty ParentDepartmentID to
	// discover every tree's starting point before walking down.
	TopLevelOnly bool
}

// ListDepartments lists departments matching opts, looping through all
// pages internally. The response never includes a parent department ID, so
// building a full tree requires calling this once with TopLevelOnly to get
// each organization's root, then repeatedly with ParentDepartmentID set to
// each department found so far — the caller tracks parent/child
// relationships itself during traversal.
func (c *AdminClient) ListDepartments(opts ListDepartmentsOptions) ([]AdminDepartment, error) {
	const pageSize = 100
	var all []AdminDepartment
	for page := 0; ; page++ {
		u := fmt.Sprintf("%s/admin/v1/departments?page=%d&size=%d", c.host, page, pageSize)
		if opts.TopLevelOnly {
			u += "&type=organization"
		}
		if opts.ParentDepartmentID != "" {
			u += "&parentDepartmentId=" + url.QueryEscape(opts.ParentDepartmentID)
		}
		body, err := c.get(u)
		if err != nil {
			return nil, fmt.Errorf("list departments: %w", err)
		}
		var resp struct {
			TotalCount int                  `json:"totalCount"`
			Result     []adminDepartmentDTO `json:"result"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("parse departments: %w", err)
		}
		for _, r := range resp.Result {
			all = append(all, r.toDepartment())
		}
		if len(resp.Result) == 0 || (page+1)*pageSize >= resp.TotalCount {
			break
		}
	}
	return all, nil
}

// AdminDepartmentMember represents one organizationMember-department
// mapping from ListDepartmentMembers.
type AdminDepartmentMember struct {
	OrganizationMemberID string
	DepartmentID         string
	PrimaryFlag          bool // true면 이 부서가 해당 멤버의 대표(최종) 부서
	LeaderFlag           bool
}

// ListDepartmentMembersOptions holds filters for ListDepartmentMembers.
type ListDepartmentMembersOptions struct {
	// OrganizationMemberID, when set, limits the result to that member's
	// department memberships. Leave empty to fetch every mapping in the
	// tenant in one paginated sweep.
	OrganizationMemberID string
}

// ListDepartmentMembers lists organizationMember-department mappings
// matching opts, looping through all pages internally. Called with no
// filter, it returns every member's department assignment in the tenant —
// the primary source for resolving each member's final (leaf) department
// via the PrimaryFlag on each mapping.
func (c *AdminClient) ListDepartmentMembers(opts ListDepartmentMembersOptions) ([]AdminDepartmentMember, error) {
	const pageSize = 100
	var all []AdminDepartmentMember
	for page := 0; ; page++ {
		u := fmt.Sprintf("%s/admin/v1/department-members?page=%d&size=%d", c.host, page, pageSize)
		if opts.OrganizationMemberID != "" {
			u += "&organizationMemberId=" + url.QueryEscape(opts.OrganizationMemberID)
		}
		body, err := c.get(u)
		if err != nil {
			return nil, fmt.Errorf("list department members: %w", err)
		}
		var resp struct {
			TotalCount int `json:"totalCount"`
			Result     []struct {
				OrganizationMember struct {
					ID flexID `json:"id"`
				} `json:"organizationMember"`
				Department struct {
					ID flexID `json:"id"`
				} `json:"department"`
				PrimaryFlag bool `json:"primaryFlag"`
				LeaderFlag  bool `json:"leaderFlag"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("parse department members: %w", err)
		}
		for _, r := range resp.Result {
			all = append(all, AdminDepartmentMember{
				OrganizationMemberID: string(r.OrganizationMember.ID),
				DepartmentID:         string(r.Department.ID),
				PrimaryFlag:          r.PrimaryFlag,
				LeaderFlag:           r.LeaderFlag,
			})
		}
		if len(resp.Result) == 0 || (page+1)*pageSize >= resp.TotalCount {
			break
		}
	}
	return all, nil
}
