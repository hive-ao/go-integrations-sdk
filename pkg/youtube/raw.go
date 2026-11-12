// @author Seok Kyun. Choi.
// @since 2026-11-12
package youtube

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"google.golang.org/api/googleapi"
)

// ErrDeleteNotSupported is returned by Raw for the HTTP DELETE method. This
// SDK does not provide delete operations; no request is sent.
var ErrDeleteNotSupported = errors.New("youtube: DELETE is not supported")

// API selects which YouTube API host Raw calls.
type API int

const (
	// DataAPI is youtube.googleapis.com (YouTube Data API v3, paths under "/youtube/v3/").
	DataAPI API = iota
	// AnalyticsAPI is youtubeanalytics.googleapis.com (paths under "/v2/").
	AnalyticsAPI
)

// RawResponse is the response of a successful Raw call.
type RawResponse struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// Raw calls any YouTube REST endpoint with the client's credentials,
// for endpoints that have no typed function in this package.
//
// api picks the host. path is what follows the host, including the version,
// e.g. "/youtube/v3/channels". It must start with a single "/"
// and must not contain "://" or "\"; otherwise Raw fails before any request,
// so the credentials can never be sent to another host. A "?query" in path is
// merged with query. method is case-insensitive; DELETE returns
// ErrDeleteNotSupported without a request. Nothing else is filtered — deciding
// which methods and paths are safe is up to the caller. body, if any, is sent
// as application/json.
//
// A status >= 400 returns *APIError. Otherwise the status, headers and body
// are returned unmodified.
func (c *Client) Raw(ctx context.Context, api API, method, path string, query url.Values, body []byte) (*RawResponse, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		return nil, errors.New("youtube: method is required")
	}
	if method == http.MethodDelete {
		return nil, ErrDeleteNotSupported
	}
	if !validRawPath(path) {
		return nil, fmt.Errorf("youtube: path must start with a single \"/\" and must not contain \"://\" or \"\\\": %q", path)
	}
	var base string
	switch api {
	case DataAPI:
		base = c.data.BasePath
	case AnalyticsAPI:
		base = c.analytics.BasePath
	default:
		return nil, fmt.Errorf("youtube: unknown api %d", api)
	}
	target := strings.TrimRight(base, "/") + path
	if len(query) > 0 {
		if strings.Contains(target, "?") {
			target += "&"
		} else {
			target += "?"
		}
		target += query.Encode()
	}
	if !sameOrigin(base, target) {
		return nil, fmt.Errorf("youtube: path escapes the API host: %q", path)
	}
	var rd io.Reader
	if len(body) > 0 {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, rd)
	if err != nil {
		return nil, fmt.Errorf("youtube: create request: %w", err)
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("youtube: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	if err := googleapi.CheckResponse(resp); err != nil {
		return nil, wrapErr(err)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("youtube: read response: %w", err)
	}
	return &RawResponse{StatusCode: resp.StatusCode, Header: resp.Header, Body: b}, nil
}

// validRawPath reports whether path is a host-relative path: one leading "/",
// no scheme separator, no backslash.
func validRawPath(path string) bool {
	return strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "//") &&
		!strings.Contains(path, "://") && !strings.Contains(path, `\`)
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
