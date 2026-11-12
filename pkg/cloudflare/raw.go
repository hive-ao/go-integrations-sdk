// @author Seok Kyun. Choi.
// @since 2026-11-12
package cloudflare

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/cloudflare/cloudflare-go/v4/option"
)

// ErrDeleteNotSupported is returned by Raw for the HTTP DELETE method. This
// SDK does not provide delete operations; no request is sent.
var ErrDeleteNotSupported = errors.New("cloudflare: DELETE is not supported")

// RawResponse is the response of a successful Raw call.
type RawResponse struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// Raw calls any Cloudflare API endpoint with the client's credentials, for
// endpoints this package has no function for.
//
// path is relative to the API root, so "/zones/<id>/settings" reaches
// https://api.cloudflare.com/client/v4/zones/<id>/settings. It must start with
// "/" and must not contain "://"; otherwise Raw fails before any request, so
// the token can never be sent to another host. query is appended to path.
// method is case-insensitive; DELETE returns ErrDeleteNotSupported without a
// request. Nothing else is filtered — deciding which methods and paths are
// safe is up to the caller. body, if any, is sent as application/json.
//
// A status >= 400 returns *APIError. Otherwise the status, headers and the
// whole response body (including Cloudflare's result envelope) are returned.
func (c *Client) Raw(ctx context.Context, method, path string, query url.Values, body []byte) (*RawResponse, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		return nil, errors.New("cloudflare: method is required")
	}
	if method == http.MethodDelete {
		return nil, ErrDeleteNotSupported
	}
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.Contains(path, "://") || strings.Contains(path, `\`) {
		return nil, fmt.Errorf("cloudflare: path must start with a single \"/\" and must not contain \"://\" or backslash: %q", path)
	}
	// The library resolves the path against its base URL; a leading "/" would
	// drop the /client/v4 prefix.
	u := path[1:]
	if len(query) > 0 {
		sep := "?"
		if strings.Contains(u, "?") {
			sep = "&"
		}
		u += sep + query.Encode()
	}
	if base, err := url.Parse(c.baseURL); err != nil {
		return nil, fmt.Errorf("cloudflare: invalid base URL: %w", err)
	} else if ref, err := base.Parse(u); err != nil || ref.Scheme != base.Scheme || ref.Host != base.Host || ref.User != nil {
		return nil, fmt.Errorf("cloudflare: path escapes the API host: %q", path)
	}
	opts := []option.RequestOption{}
	if len(body) > 0 {
		opts = append(opts, option.WithRequestBody("application/json", body))
	}
	var httpResp *http.Response
	var raw []byte
	opts = append(opts, option.WithResponseInto(&httpResp))
	if err := c.api.Execute(ctx, method, u, nil, &raw, opts...); err != nil {
		return nil, wrapErr(err)
	}
	return &RawResponse{StatusCode: httpResp.StatusCode, Header: httpResp.Header, Body: raw}, nil
}
