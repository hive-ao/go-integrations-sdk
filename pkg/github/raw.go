// @author Seok Kyun. Choi.
// @since 2026-11-12
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/go-github/v69/github"
)

// ErrDeleteNotSupported is returned by Raw for the HTTP DELETE method. This
// SDK does not provide delete operations; no request is sent.
var ErrDeleteNotSupported = errors.New("github: DELETE is not supported")

// RawResponse is the response of a successful Raw call.
type RawResponse struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// Raw calls any GitHub REST endpoint with client's host and credentials, for
// endpoints the go-github library has no function for.
//
// path is relative to the API root the client already points at, so
// "/repos/o/r/rulesets" reaches https://api.github.com/repos/o/r/rulesets (or
// <host>/api/v3/... on Enterprise Server). It must start with "/" and must not
// contain "://"; otherwise Raw fails before any request, so the token can
// never be sent to another host. A "?query" in path is merged with query.
// method is case-insensitive; DELETE returns ErrDeleteNotSupported without a
// request. Nothing else is filtered — deciding which methods and paths are
// safe is up to the caller. body, if any, must be valid JSON; go-github
// sends it as application/json with a trailing newline.
//
// A status >= 400 returns go-github's own error (*github.ErrorResponse,
// *github.RateLimitError, ...). Otherwise the status, headers and body are
// returned unmodified.
func Raw(ctx context.Context, client *github.Client, method, path string, query url.Values, body []byte) (*RawResponse, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		return nil, errors.New("github: method is required")
	}
	if method == http.MethodDelete {
		return nil, ErrDeleteNotSupported
	}
	if client == nil {
		return nil, errors.New("github: client is required")
	}
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.Contains(path, "://") || strings.Contains(path, `\`) {
		return nil, fmt.Errorf("github: path must start with a single \"/\" and must not contain \"://\" or backslash: %q", path)
	}
	// go-github resolves the path against BaseURL; a leading "/" would drop
	// the /api/v3/ prefix of an Enterprise Server base URL.
	u := path[1:]
	if len(query) > 0 {
		sep := "?"
		if strings.Contains(u, "?") {
			sep = "&"
		}
		u += sep + query.Encode()
	}
	var rd any
	if len(body) > 0 {
		rd = json.RawMessage(body)
	}
	req, err := client.NewRequest(method, u, rd)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	if req.URL.Scheme != client.BaseURL.Scheme || req.URL.Host != client.BaseURL.Host || req.URL.User != nil {
		return nil, fmt.Errorf("github: path escapes the API host: %q", path)
	}
	var buf bytes.Buffer
	resp, err := client.Do(ctx, req, &buf)
	if err != nil {
		return nil, err
	}
	return &RawResponse{StatusCode: resp.StatusCode, Header: resp.Header, Body: buf.Bytes()}, nil
}
