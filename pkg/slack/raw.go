// @author Seok Kyun. Choi.
// @since 2026-11-12
package slack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

const defaultAPIURL = "https://slack.com/api/"

// ErrDeleteNotSupported is returned by Call for Web API methods that delete
// (any method whose last name segment starts with "delete", such as
// chat.delete or files.delete). This SDK does not provide delete operations;
// no request is sent.
var ErrDeleteNotSupported = errors.New("slack: delete methods are not supported")

var methodName = regexp.MustCompile(`^[A-Za-z0-9_]+(\.[A-Za-z0-9_]+)*$`)

// Call invokes any Slack Web API method with the client's bot token, for
// methods that have no typed function in this package.
//
// apiMethod is the method name, such as "conversations.list" or
// "auth.test". It may only contain letters, digits, "_" and "."; anything
// else (a "/", "://", "?") fails before any request, so the token can never
// be sent to another host. A method whose last segment starts with "delete"
// (chat.delete, files.delete …) returns ErrDeleteNotSupported without a
// request. Nothing else is filtered — deciding which methods are safe is up
// to the caller. params are sent as an application/x-www-form-urlencoded
// body.
//
// Slack answers 200 with {"ok":false,"error":"..."} for failures; that is
// returned as *APIError (Op is the method name, Err the Slack error code).
// Other non-200 statuses and 429 rate limits are also *APIError. On success
// the response JSON is returned unmodified.
func (c *Client) Call(ctx context.Context, apiMethod string, params url.Values) (json.RawMessage, error) {
	if !methodName.MatchString(apiMethod) {
		return nil, fmt.Errorf("slack: invalid api method name %q", apiMethod)
	}
	last := apiMethod[strings.LastIndex(apiMethod, ".")+1:]
	if strings.HasPrefix(strings.ToLower(last), "delete") {
		return nil, ErrDeleteNotSupported
	}
	base := c.apiURL
	if base == "" {
		base = defaultAPIURL
	}
	hc := c.hc
	if hc == nil {
		hc = http.DefaultClient
	}
	target := strings.TrimRight(base, "/") + "/" + apiMethod
	if !sameOrigin(base, target) {
		return nil, fmt.Errorf("slack: api method escapes the API host: %q", apiMethod)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(params.Encode()))
	if err != nil {
		return nil, &APIError{Op: apiMethod, Err: err}
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := hc.Do(req)
	if err != nil {
		return nil, &APIError{Op: apiMethod, Err: err}
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, &APIError{Op: apiMethod, Err: fmt.Errorf("rate limited, retry after %ss", resp.Header.Get("Retry-After"))}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{Op: apiMethod, Err: fmt.Errorf("status %d", resp.StatusCode)}
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &APIError{Op: apiMethod, Err: err}
	}
	var head struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &head); err != nil {
		return nil, &APIError{Op: apiMethod, Err: fmt.Errorf("decode response: %w", err)}
	}
	if !head.OK {
		return nil, &APIError{Op: apiMethod, Err: errors.New(head.Error)}
	}
	return json.RawMessage(body), nil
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
