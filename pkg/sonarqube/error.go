// @author Seok Kyun. Choi.
// @since 2026-10-09
package sonarqube

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ErrOrganizationRequired is returned by New when the deployment type is
// cloud but no organization key is configured.
var ErrOrganizationRequired = errors.New("sonarqube: organization is required for cloud")

// APIError is a SonarQube Web API error response (HTTP status >= 400).
type APIError struct {
	Method     string
	URL        string
	StatusCode int
	Message    string
	Body       []byte
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s %s: status %d: %s", e.Method, e.URL, e.StatusCode, e.Message)
	}
	return fmt.Sprintf("%s %s: status %d: %s", e.Method, e.URL, e.StatusCode, e.Body)
}

// IsAuth reports whether the error is an authentication or authorization failure (401/403).
func (e *APIError) IsAuth() bool {
	return e.StatusCode == 401 || e.StatusCode == 403
}

// newAPIError builds an APIError, best-effort parsing the { errors: [{ msg }] } envelope.
func newAPIError(method, url string, statusCode int, body []byte) *APIError {
	e := &APIError{Method: method, URL: url, StatusCode: statusCode, Body: body}
	var resp struct {
		Errors []struct {
			Msg string `json:"msg"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &resp); err == nil {
		msgs := make([]string, 0, len(resp.Errors))
		for _, x := range resp.Errors {
			msgs = append(msgs, x.Msg)
		}
		e.Message = strings.Join(msgs, "; ")
	}
	return e
}
