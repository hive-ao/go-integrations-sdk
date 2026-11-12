// @author Seok Kyun. Choi.
// @since 2026-11-12
package gitlab

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/xanzy/go-gitlab"
)

// ErrDeleteNotSupported is returned by Raw for the HTTP DELETE method. This
// SDK does not provide delete operations; no request is sent.
var ErrDeleteNotSupported = errors.New("gitlab: DELETE is not supported")

// RawResponse is the response of a successful Raw call.
type RawResponse struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// Raw calls any GitLab REST endpoint with client's host and credentials,
// for endpoints the go-gitlab library has no function for.
//
// path is relative to the API root that the client already points at, so
// "/projects/42/issues" reaches <host>/api/v4/projects/42/issues. It must
// start with "/" and must not contain "://"; otherwise Raw fails before any
// request, so the token can never be sent to another host. A "?query" in path
// is merged with query. method is case-insensitive; DELETE returns
// ErrDeleteNotSupported without a request. Nothing else is filtered — deciding
// which methods and paths are safe is up to the caller. body, if any, is sent
// as application/json.
//
// A status >= 400 returns go-gitlab's own error (*gitlab.ErrorResponse, or
// gitlab.ErrNotFound for 404). Otherwise the status, headers and body are
// returned unmodified.
func Raw(ctx context.Context, client *gitlab.Client, method, path string, query url.Values, body []byte) (*RawResponse, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		return nil, errors.New("gitlab: method is required")
	}
	if method == http.MethodDelete {
		return nil, ErrDeleteNotSupported
	}
	if client == nil {
		return nil, errors.New("gitlab: client is required")
	}
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.Contains(path, "://") || strings.Contains(path, `\`) {
		return nil, fmt.Errorf("gitlab: path must start with a single \"/\" and must not contain \"://\" or backslash: %q", path)
	}
	p, rawQuery, _ := strings.Cut(path[1:], "?")
	req, err := client.NewRequest(method, p, nil, []gitlab.RequestOptionFunc{gitlab.WithContext(ctx)})
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	if req.URL.Scheme != client.BaseURL().Scheme || req.URL.Host != client.BaseURL().Host || req.URL.User != nil {
		return nil, fmt.Errorf("gitlab: path escapes the API host: %q", path)
	}
	if rawQuery != "" && len(query) > 0 {
		rawQuery += "&"
	}
	if len(query) > 0 {
		rawQuery += query.Encode()
	}
	req.URL.RawQuery = rawQuery
	if len(body) > 0 {
		if err := req.SetBody(body); err != nil {
			return nil, fmt.Errorf("set body: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
	}
	var buf bytes.Buffer
	resp, err := client.Do(req, &buf)
	if err != nil {
		return nil, err
	}
	return &RawResponse{StatusCode: resp.StatusCode, Header: resp.Header, Body: buf.Bytes()}, nil
}
