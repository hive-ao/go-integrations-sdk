// @author Seok Kyun. Choi.
// @since 2026-07-12
package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v69/github"
)

// ListPullRequestFilesInput filters the changed files of a pull request.
type ListPullRequestFilesInput struct {
	Owner   string
	Repo    string
	Number  int
	Page    int
	PerPage int
}

// ListPullRequestFiles lists the files changed by a pull request. Each
// github.CommitFile already includes a per-file unified diff (Patch), so
// callers don't need a separate diff-refs lookup to build inline review
// comments (unlike pkg/gitlab's mr diff).
func ListPullRequestFiles(ctx context.Context, client *github.Client, in ListPullRequestFilesInput) ([]*github.CommitFile, *github.Response, error) {
	opt := &github.ListOptions{Page: in.Page, PerPage: in.PerPage}

	files, resp, err := client.PullRequests.ListFiles(ctx, in.Owner, in.Repo, in.Number, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("PR 변경 파일 목록을 조회할 수 없습니다 (%s/%s !%d): %w", in.Owner, in.Repo, in.Number, err)
	}
	return files, resp, nil
}
