// @author Seok Kyun. Choi.
// @since 2026-11-12
package sonarqube

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// ErrDeleteNotSupported is returned by Raw for the HTTP DELETE method. This
// SDK does not provide delete operations; no request is sent.
var ErrDeleteNotSupported = errors.New("sonarqube: DELETE is not supported")

// RawResponse is the response of a successful (status < 400) Raw call.
type RawResponse struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// Raw calls an arbitrary API endpoint with the client's host and credentials.
//
// path is the part after the host and must start with "/" (for example
// "/api/system/status"); a path without a leading "/" or containing "://" is rejected before
// any request, so the credentials can never be sent to another host. query is
// appended to path; body may be nil. method is case-insensitive; DELETE
// returns ErrDeleteNotSupported without a request. Nothing else is filtered —
// deciding which methods and paths are safe is up to the caller.
//
// A status >= 400 is returned as *APIError. Other statuses return the status,
// headers and body unmodified in *RawResponse.
func (c *Client) Raw(ctx context.Context, method, path string, query url.Values, body []byte) (*RawResponse, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		return nil, errors.New("sonarqube: method is required")
	}
	if method == http.MethodDelete {
		return nil, ErrDeleteNotSupported
	}
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.Contains(path, "://") || strings.Contains(path, `\`) {
		return nil, fmt.Errorf("sonarqube: path must start with a single \"/\" and must not contain \"://\" or backslash: %q", path)
	}
	u := c.base + path
	if len(query) > 0 {
		sep := "?"
		if strings.Contains(path, "?") {
			sep = "&"
		}
		u += sep + query.Encode()
	}
	if !sameOrigin(c.base, u) {
		return nil, fmt.Errorf("sonarqube: path escapes the API host: %q", path)
	}
	var rd io.Reader
	if len(body) > 0 {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("Accept", "application/json")
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, u, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, newAPIError(method, u, resp.StatusCode, data)
	}
	return &RawResponse{StatusCode: resp.StatusCode, Header: resp.Header, Body: data}, nil
}

// sameOrigin reports whether target has the scheme and host of base and no
// userinfo, so a request built from a caller path can never leave the API host.
func sameOrigin(base, target string) bool {
	b, err := url.Parse(base)
	if err != nil {
		return false
	}
	t, err := url.Parse(target)
	if err != nil {
		return false
	}
	return t.Scheme == b.Scheme && t.Host == b.Host && t.User == nil
}
