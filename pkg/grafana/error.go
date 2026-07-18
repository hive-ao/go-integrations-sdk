// @author Seok Kyun. Choi.
// @since 2026-07-19
package grafana

import (
	"encoding/json"
	"fmt"
)

// APIError represents a Grafana API error response (HTTP status >= 400).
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

// newAPIError builds an APIError from an HTTP response, best-effort parsing
// Grafana's common { message } error envelope.
func newAPIError(method, url string, statusCode int, body []byte) *APIError {
	e := &APIError{Method: method, URL: url, StatusCode: statusCode, Body: body}
	var resp struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &resp); err == nil {
		e.Message = resp.Message
	}
	return e
}
