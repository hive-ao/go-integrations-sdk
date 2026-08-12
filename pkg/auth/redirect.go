// @author Seok Kyun. Choi.
// @since 2026-08-12
package auth

import "strings"

// defaultRedirect is returned by SanitizeRedirect whenever the requested
// path fails validation.
const defaultRedirect = "/"

// SanitizeRedirect validates a user-supplied return path, rejecting anything
// that could send the browser off-host (open redirect). Only same-origin
// paths starting with a single "/" are allowed — no scheme-relative URLs
// ("//host/…"), backslashes, or embedded CR/LF. Any violation falls back to
// defaultRedirect rather than erroring, since callers always have a safe
// default to fall back to.
func SanitizeRedirect(path string) string {
	if path == "" || path[0] != '/' {
		return defaultRedirect
	}
	if strings.HasPrefix(path, "//") {
		return defaultRedirect
	}
	if strings.ContainsAny(path, "\\\r\n") {
		return defaultRedirect
	}
	return path
}
