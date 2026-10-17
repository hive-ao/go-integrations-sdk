// @author Seok Kyun. Choi.
// @since 2026-07-11
package github

import (
	"fmt"
	"net/http"
	"time"

	"github.com/google/go-github/v69/github"
)

// NewClient builds a GitHub API client for github.com authenticated with
// token. timeoutSeconds sets the HTTP client timeout.
func NewClient(token string, timeoutSeconds int) (*github.Client, error) {
	return NewClientWithBaseURL(token, timeoutSeconds, "")
}

// NewClientWithBaseURL is NewClient with an optional API base URL. An empty
// baseURL targets github.com; for GitHub Enterprise Server pass the host
// (https://<host>/ or https://<host>/api/v3/) — the /api/v3/ suffix is
// added when missing and the upload URL is derived from it.
func NewClientWithBaseURL(token string, timeoutSeconds int, baseURL string) (*github.Client, error) {
	if token == "" {
		return nil, fmt.Errorf("GitHub 토큰이 비어있습니다")
	}

	httpClient := &http.Client{Timeout: time.Duration(timeoutSeconds) * time.Second}
	client := github.NewClient(httpClient).WithAuthToken(token)
	if baseURL == "" {
		return client, nil
	}

	client, err := client.WithEnterpriseURLs(baseURL, baseURL)
	if err != nil {
		return nil, fmt.Errorf("GitHub baseURL이 올바르지 않습니다: %w", err)
	}
	return client, nil
}
