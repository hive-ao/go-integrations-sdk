// @author Seok Kyun. Choi.
// @since 2026-10-09
package sonarqube

import (
	"context"
	"net/url"
	"strconv"
)

// Project is a SonarQube project.
type Project struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// ProjectsOptions filters ListProjects.
type ProjectsOptions struct {
	// Query matches project name or key.
	Query string
	// Limit defaults to 50, max 500.
	Limit int
}

// ListProjects searches projects (GET api/components/search, qualifiers=TRK).
// On Cloud the organization is added to the request.
func (c *Client) ListProjects(ctx context.Context, opts ProjectsOptions) ([]Project, error) {
	limit := clampLimit(opts.Limit, 50, 500)
	var out []Project
	err := collectPages(limit, 500, func(page, size int) (int, int, error) {
		q := url.Values{"qualifiers": {"TRK"}, "p": {strconv.Itoa(page)}, "ps": {strconv.Itoa(size)}}
		if opts.Query != "" {
			q.Set("q", opts.Query)
		}
		c.withOrg(q)
		var resp struct {
			Paging     paging    `json:"paging"`
			Components []Project `json:"components"`
		}
		if err := c.get(ctx, "/api/components/search", q, &resp); err != nil {
			return 0, 0, err
		}
		out = append(out, resp.Components...)
		return len(resp.Components), resp.Paging.Total, nil
	})
	if err != nil {
		return nil, err
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
