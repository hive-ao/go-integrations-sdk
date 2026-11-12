// @author Seok Kyun. Choi.
// @since 2026-10-09
package cloudflare

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	cf "github.com/cloudflare/cloudflare-go/v4"
	"github.com/cloudflare/cloudflare-go/v4/option"
)

// Options configures New.
type Options struct {
	// APIToken is a Cloudflare API token (Bearer). Required.
	APIToken string
	// AccountID scopes account-level calls (Workers, Pages). Optional: when
	// empty and the token sees exactly one account, that account is used.
	AccountID string
	// BaseURL overrides the API base URL (tests). Empty means https://api.cloudflare.com/client/v4/.
	BaseURL string
	// Timeout is the per-request timeout. Zero means 30 seconds.
	Timeout time.Duration
	// HTTPClient overrides the HTTP client used by the underlying library.
	HTTPClient option.HTTPClient
}

// Client is a Cloudflare API client built on the official cloudflare-go
// library. It exposes lookups and one non-destructive create (DNS record
// add); no update or delete call is provided. Library types are not exposed.
type Client struct {
	api       *cf.Client
	accountID string
	baseURL   string
}

// New builds a Client. It fails when APIToken is empty.
func New(opts Options) (*Client, error) {
	if strings.TrimSpace(opts.APIToken) == "" {
		return nil, errors.New("cloudflare: API token is required")
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	baseURL := "https://api.cloudflare.com/client/v4/"
	if opts.BaseURL != "" {
		baseURL = opts.BaseURL
	}
	ro := []option.RequestOption{option.WithAPIToken(opts.APIToken), option.WithRequestTimeout(timeout)}
	if opts.BaseURL != "" {
		ro = append(ro, option.WithBaseURL(opts.BaseURL))
	}
	if opts.HTTPClient != nil {
		ro = append(ro, option.WithHTTPClient(opts.HTTPClient))
	}
	return &Client{api: cf.NewClient(ro...), accountID: strings.TrimSpace(opts.AccountID), baseURL: baseURL}, nil
}

// APIError is a Cloudflare API error response.
type APIError struct {
	StatusCode int
	Message    string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	return fmt.Sprintf("cloudflare: status %d: %s", e.StatusCode, e.Message)
}

// IsAuth reports whether the error is an authentication or authorization failure (401/403).
func (e *APIError) IsAuth() bool { return e.StatusCode == 401 || e.StatusCode == 403 }

// wrapErr converts the library's error into *APIError.
func wrapErr(err error) error {
	var ce *cf.Error
	if errors.As(err, &ce) {
		msgs := make([]string, 0, len(ce.Errors))
		for _, e := range ce.Errors {
			msgs = append(msgs, e.Message)
		}
		return &APIError{StatusCode: ce.StatusCode, Message: strings.Join(msgs, "; ")}
	}
	return err
}

type resultInfo struct {
	Page       int `json:"page"`
	TotalPages int `json:"total_pages"`
	TotalCount int `json:"total_count"`
}

type envelope[T any] struct {
	Result     T          `json:"result"`
	ResultInfo resultInfo `json:"result_info"`
}

// get calls GET path?query and decodes result into T.
func get[T any](ctx context.Context, c *Client, path string, q url.Values) (T, resultInfo, error) {
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var env envelope[T]
	if err := c.api.Get(ctx, path, nil, &env); err != nil {
		return env.Result, resultInfo{}, wrapErr(err)
	}
	return env.Result, env.ResultInfo, nil
}

// collectPages calls fetch for page 1, 2, ... with a constant page size until
// limit items are gathered or the server runs out. fetch returns the item
// count of the page and total pages. The caller trims to limit.
func collectPages(limit, maxSize int, fetch func(page, size int) (n, totalPages int, err error)) error {
	size := limit
	if size > maxSize {
		size = maxSize
	}
	got := 0
	for page := 1; got < limit; page++ {
		n, totalPages, err := fetch(page, size)
		if err != nil {
			return err
		}
		got += n
		if n == 0 || page >= totalPages {
			return nil
		}
	}
	return nil
}

// clampLimit applies the default (50) and maximum (500) to a requested limit.
func clampLimit(limit int) int {
	if limit <= 0 {
		return 50
	}
	if limit > 500 {
		return 500
	}
	return limit
}

// resolveAccount returns the configured account ID, or the only account the token can see.
func (c *Client) resolveAccount(ctx context.Context) (string, error) {
	if c.accountID != "" {
		return c.accountID, nil
	}
	accts, _, err := get[[]struct {
		ID string `json:"id"`
	}](ctx, c, "/accounts", url.Values{"per_page": {"2"}})
	if err != nil {
		return "", err
	}
	if len(accts) != 1 {
		return "", errors.New("cloudflare: account ID is required (the token sees zero or several accounts)")
	}
	c.accountID = accts[0].ID
	return c.accountID, nil
}
