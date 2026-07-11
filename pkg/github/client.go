// @author Seok Kyun. Choi.
// @since 2026-07-11
package github

import (
	"fmt"
	"net/http"
	"time"

	"github.com/google/go-github/v69/github"
)

// NewClient builds a GitHub API client (github.com only, no GitHub
// Enterprise support) authenticated with token. timeoutSeconds sets the
// HTTP client timeout.
func NewClient(token string, timeoutSeconds int) (*github.Client, error) {
	if token == "" {
		return nil, fmt.Errorf("GitHub 토큰이 비어있습니다")
	}

	httpClient := &http.Client{Timeout: time.Duration(timeoutSeconds) * time.Second}
	client := github.NewClient(httpClient).WithAuthToken(token)

	return client, nil
}
