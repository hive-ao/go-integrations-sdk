// @author Seok Kyun. Choi.
// @since 2026-08-23
package slack

import "fmt"

// APIError represents a failure from a Slack API call.
type APIError struct {
	Op  string
	Err error
}

// Error implements the error interface.
func (e *APIError) Error() string {
	return fmt.Sprintf("slack %s: %v", e.Op, e.Err)
}

// Unwrap allows errors.Is/errors.As to reach the underlying cause.
func (e *APIError) Unwrap() error {
	return e.Err
}
