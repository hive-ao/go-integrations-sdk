// @author Seok Kyun. Choi.
// @since 2026-10-09
package sonarqube

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Type is the SonarQube deployment type.
type Type string

const (
	// TypeServer is a self-hosted SonarQube Server.
	TypeServer Type = "server"
	// TypeCloud is SonarQube Cloud (sonarcloud.io, sonarqube.us); requires an organization.
	TypeCloud Type = "cloud"
)

// Options configures New.
type Options struct {
	// URL is the instance base URL (e.g. "http://localhost:9000", "https://sonarcloud.io").
	URL string
	// Token is a user token, sent as "Authorization: Bearer <token>".
	Token string
	// Type is TypeServer or TypeCloud. Empty detects it from the URL host.
	Type Type
	// Organization is the Cloud organization key. Ignored for Server.
	Organization string
	// Timeout is the per-request timeout. Zero means 30 seconds.
	Timeout time.Duration
	// HTTPClient overrides the HTTP client (Timeout is then ignored).
	HTTPClient *http.Client
}

// Client is a read-only SonarQube Web API client for Server and Cloud. It
// exposes only lookup functions — no issue transition, project creation or
// other write call is provided.
type Client struct {
	base       string
	token      string
	typ        Type
	org        string
	httpClient *http.Client
}

// DetectType returns TypeCloud for sonarcloud.io and sonarqube.us hosts, TypeServer otherwise.
func DetectType(rawURL string) Type {
	u, err := url.Parse(rawURL)
	if err != nil {
		return TypeServer
	}
	h := strings.ToLower(u.Hostname())
	for _, cloud := range []string{"sonarcloud.io", "sonarqube.us"} {
		if h == cloud || strings.HasSuffix(h, "."+cloud) {
			return TypeCloud
		}
	}
	return TypeServer
}

// New builds a Client. It fails before any request when the URL is empty,
// the type is unknown, or a cloud type has no organization.
func New(opts Options) (*Client, error) {
	base := strings.TrimRight(strings.TrimSpace(opts.URL), "/")
	if base == "" {
		return nil, fmt.Errorf("sonarqube: URL is required")
	}
	typ := opts.Type
	if typ == "" {
		typ = DetectType(base)
	}
	if typ != TypeServer && typ != TypeCloud {
		return nil, fmt.Errorf("sonarqube: unknown type %q (want server or cloud)", typ)
	}
	org := strings.TrimSpace(opts.Organization)
	if typ == TypeCloud && org == "" {
		return nil, ErrOrganizationRequired
	}
	if typ == TypeServer {
		org = ""
	}
	hc := opts.HTTPClient
	if hc == nil {
		timeout := opts.Timeout
		if timeout <= 0 {
			timeout = 30 * time.Second
		}
		hc = &http.Client{Timeout: timeout}
	}
	return &Client{base: base, token: opts.Token, typ: typ, org: org, httpClient: hc}, nil
}

// Type returns the resolved deployment type.
func (c *Client) Type() Type { return c.typ }

// Scope selects a branch or pull request of a project. Both empty means the main branch.
type Scope struct {
	Branch      string
	PullRequest string
}

func (s Scope) apply(q url.Values) {
	if s.Branch != "" {
		q.Set("branch", s.Branch)
	}
	if s.PullRequest != "" {
		q.Set("pullRequest", s.PullRequest)
	}
}

// withOrg adds the organization parameter on Cloud only.
func (c *Client) withOrg(q url.Values) {
	if c.typ == TypeCloud {
		q.Set("organization", c.org)
	}
}

// get calls GET path with q and decodes the JSON response into out.
func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	u := c.base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("GET %s: %w", u, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}
	if resp.StatusCode >= 400 {
		return newAPIError(http.MethodGet, u, resp.StatusCode, body)
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

// paging is the common { paging } envelope.
type paging struct {
	Total int `json:"total"`
}

// collectPages calls fetch for page 1, 2, ... with a constant page size until
// limit items are gathered or the server runs out. fetch returns how many
// items the page held and the server-side total. The caller trims to limit.
func collectPages(limit, maxSize int, fetch func(page, size int) (n, total int, err error)) error {
	size := limit
	if size > maxSize {
		size = maxSize
	}
	got := 0
	for page := 1; got < limit; page++ {
		n, total, err := fetch(page, size)
		if err != nil {
			return err
		}
		got += n
		if n == 0 || page*size >= total {
			return nil
		}
	}
	return nil
}

// clampLimit applies the default and maximum to a requested limit.
func clampLimit(limit, def, max int) int {
	if limit <= 0 {
		return def
	}
	if limit > max {
		return max
	}
	return limit
}
