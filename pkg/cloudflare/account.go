// @author Seok Kyun. Choi.
// @since 2026-10-09
package cloudflare

import (
	"context"
	"net/url"
	"strconv"
)

// Worker is a Workers script.
type Worker struct {
	Name       string `json:"name"`
	CreatedOn  string `json:"createdOn"`
	ModifiedOn string `json:"modifiedOn"`
}

// ListWorkers lists Workers scripts of the account (GET accounts/{id}/workers/scripts).
func (c *Client) ListWorkers(ctx context.Context) ([]Worker, error) {
	acct, err := c.resolveAccount(ctx)
	if err != nil {
		return nil, err
	}
	raw, _, err := get[[]struct {
		ID         string `json:"id"`
		CreatedOn  string `json:"created_on"`
		ModifiedOn string `json:"modified_on"`
	}](ctx, c, "/accounts/"+url.PathEscape(acct)+"/workers/scripts", nil)
	if err != nil {
		return nil, err
	}
	out := make([]Worker, 0, len(raw))
	for _, r := range raw {
		out = append(out, Worker{Name: r.ID, CreatedOn: r.CreatedOn, ModifiedOn: r.ModifiedOn})
	}
	return out, nil
}

// PagesProject is a Pages project.
type PagesProject struct {
	Name             string   `json:"name"`
	Subdomain        string   `json:"subdomain"`
	Domains          []string `json:"domains"`
	ProductionBranch string   `json:"productionBranch"`
	CreatedOn        string   `json:"createdOn"`
	LatestStatus     string   `json:"latestStatus,omitempty"`
}

// ListPagesProjects lists Pages projects of the account.
func (c *Client) ListPagesProjects(ctx context.Context) ([]PagesProject, error) {
	acct, err := c.resolveAccount(ctx)
	if err != nil {
		return nil, err
	}
	raw, _, err := get[[]struct {
		Name             string   `json:"name"`
		Subdomain        string   `json:"subdomain"`
		Domains          []string `json:"domains"`
		ProductionBranch string   `json:"production_branch"`
		CreatedOn        string   `json:"created_on"`
		LatestDeployment *struct {
			LatestStage struct {
				Status string `json:"status"`
			} `json:"latest_stage"`
		} `json:"latest_deployment"`
	}](ctx, c, "/accounts/"+url.PathEscape(acct)+"/pages/projects", nil)
	if err != nil {
		return nil, err
	}
	out := make([]PagesProject, 0, len(raw))
	for _, r := range raw {
		p := PagesProject{Name: r.Name, Subdomain: r.Subdomain, Domains: r.Domains,
			ProductionBranch: r.ProductionBranch, CreatedOn: r.CreatedOn}
		if r.LatestDeployment != nil {
			p.LatestStatus = r.LatestDeployment.LatestStage.Status
		}
		out = append(out, p)
	}
	return out, nil
}

// PagesDeployment is a Pages deployment.
type PagesDeployment struct {
	ID            string `json:"id"`
	Environment   string `json:"environment"`
	URL           string `json:"url"`
	Stage         string `json:"stage"`
	Status        string `json:"status"` // success, failure, active, idle, canceled, skipped
	Branch        string `json:"branch,omitempty"`
	CommitHash    string `json:"commitHash,omitempty"`
	CommitMessage string `json:"commitMessage,omitempty"`
	CreatedOn     string `json:"createdOn"`
}

// ListPagesDeployments lists the most recent deployments of a Pages project, newest first.
// limit defaults to 50, max 500.
func (c *Client) ListPagesDeployments(ctx context.Context, project string, limit int) ([]PagesDeployment, error) {
	acct, err := c.resolveAccount(ctx)
	if err != nil {
		return nil, err
	}
	limit = clampLimit(limit)
	out := []PagesDeployment{}
	err = collectPages(limit, 50, func(page, size int) (int, int, error) {
		q := url.Values{"page": {strconv.Itoa(page)}, "per_page": {strconv.Itoa(size)}}
		raw, info, err := get[[]struct {
			ID          string `json:"id"`
			Environment string `json:"environment"`
			URL         string `json:"url"`
			CreatedOn   string `json:"created_on"`
			LatestStage struct {
				Name   string `json:"name"`
				Status string `json:"status"`
			} `json:"latest_stage"`
			Trigger struct {
				Metadata struct {
					Branch        string `json:"branch"`
					CommitHash    string `json:"commit_hash"`
					CommitMessage string `json:"commit_message"`
				} `json:"metadata"`
			} `json:"deployment_trigger"`
		}](ctx, c, "/accounts/"+url.PathEscape(acct)+"/pages/projects/"+url.PathEscape(project)+"/deployments", q)
		if err != nil {
			return 0, 0, err
		}
		for _, r := range raw {
			out = append(out, PagesDeployment{
				ID: r.ID, Environment: r.Environment, URL: r.URL, CreatedOn: r.CreatedOn,
				Stage: r.LatestStage.Name, Status: r.LatestStage.Status,
				Branch: r.Trigger.Metadata.Branch, CommitHash: r.Trigger.Metadata.CommitHash,
				CommitMessage: r.Trigger.Metadata.CommitMessage,
			})
		}
		return len(raw), info.TotalPages, nil
	})
	if err != nil {
		return nil, err
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
