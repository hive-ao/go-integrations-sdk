// @author Seok Kyun. Choi.
// @since 2026-07-11
package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v69/github"
)

// ListPullRequestsInput filters the pull requests of a single repository.
type ListPullRequestsInput struct {
	Owner     string
	Repo      string
	State     string
	Head      string
	Base      string
	Sort      string
	Direction string
	Page      int
	PerPage   int
}

// ListPullRequests lists the pull requests of a repository.
func ListPullRequests(ctx context.Context, client *github.Client, in ListPullRequestsInput) ([]*github.PullRequest, *github.Response, error) {
	opt := &github.PullRequestListOptions{
		State:       in.State,
		Head:        in.Head,
		Base:        in.Base,
		Sort:        in.Sort,
		Direction:   in.Direction,
		ListOptions: github.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}

	prs, resp, err := client.PullRequests.List(ctx, in.Owner, in.Repo, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("PR 목록을 조회할 수 없습니다 (%s/%s): %w", in.Owner, in.Repo, err)
	}
	return prs, resp, nil
}

// GetPullRequest fetches a single pull request by number.
func GetPullRequest(ctx context.Context, client *github.Client, owner, repo string, number int) (*github.PullRequest, error) {
	pr, _, err := client.PullRequests.Get(ctx, owner, repo, number)
	if err != nil {
		return nil, fmt.Errorf("PR을 조회할 수 없습니다 (%s/%s !%d): %w", owner, repo, number, err)
	}
	return pr, nil
}

// CreatePullRequestInput describes a pull request to create.
type CreatePullRequestInput struct {
	Owner string
	Repo  string
	Title string
	Head  string
	Base  string
	Body  string
	Draft bool
}

// CreatePullRequest opens a new pull request.
func CreatePullRequest(ctx context.Context, client *github.Client, in CreatePullRequestInput) (*github.PullRequest, error) {
	req := &github.NewPullRequest{
		Title: github.Ptr(in.Title),
		Head:  github.Ptr(in.Head),
		Base:  github.Ptr(in.Base),
		Draft: github.Ptr(in.Draft),
	}
	if in.Body != "" {
		req.Body = github.Ptr(in.Body)
	}

	pr, _, err := client.PullRequests.Create(ctx, in.Owner, in.Repo, req)
	if err != nil {
		return nil, fmt.Errorf("PR을 생성할 수 없습니다 (%s/%s): %w", in.Owner, in.Repo, err)
	}
	return pr, nil
}

// UpdatePullRequestInput describes fields to change on an existing pull
// request. Only non-nil fields are sent to GitHub; nil fields leave the
// existing value untouched.
type UpdatePullRequestInput struct {
	Title *string
	Body  *string
	Base  *string
}

// UpdatePullRequest updates the pull request identified by number.
func UpdatePullRequest(ctx context.Context, client *github.Client, owner, repo string, number int, in UpdatePullRequestInput) (*github.PullRequest, error) {
	req := &github.PullRequest{
		Title: in.Title,
		Body:  in.Body,
	}
	if in.Base != nil {
		req.Base = &github.PullRequestBranch{Ref: in.Base}
	}

	pr, _, err := client.PullRequests.Edit(ctx, owner, repo, number, req)
	if err != nil {
		return nil, fmt.Errorf("PR을 수정할 수 없습니다 (%s/%s !%d): %w", owner, repo, number, err)
	}
	return pr, nil
}

// ClosePullRequest transitions the pull request to the closed state
// (without merging).
func ClosePullRequest(ctx context.Context, client *github.Client, owner, repo string, number int) (*github.PullRequest, error) {
	req := &github.PullRequest{State: github.Ptr("closed")}

	pr, _, err := client.PullRequests.Edit(ctx, owner, repo, number, req)
	if err != nil {
		return nil, fmt.Errorf("PR을 닫을 수 없습니다 (%s/%s !%d): %w", owner, repo, number, err)
	}
	return pr, nil
}

// ReopenPullRequest transitions a closed pull request back to the open
// state.
func ReopenPullRequest(ctx context.Context, client *github.Client, owner, repo string, number int) (*github.PullRequest, error) {
	req := &github.PullRequest{State: github.Ptr("open")}

	pr, _, err := client.PullRequests.Edit(ctx, owner, repo, number, req)
	if err != nil {
		return nil, fmt.Errorf("PR을 재오픈할 수 없습니다 (%s/%s !%d): %w", owner, repo, number, err)
	}
	return pr, nil
}

// MergePullRequestInput describes how to merge a pull request.
type MergePullRequestInput struct {
	CommitMessage string
	CommitTitle   string
	MergeMethod   string // "merge", "squash", or "rebase" (default: "merge")
	SHA           string
}

// MergePullRequest merges the pull request identified by number.
func MergePullRequest(ctx context.Context, client *github.Client, owner, repo string, number int, in MergePullRequestInput) (*github.PullRequestMergeResult, error) {
	opt := &github.PullRequestOptions{
		CommitTitle: in.CommitTitle,
		SHA:         in.SHA,
		MergeMethod: in.MergeMethod,
	}

	result, _, err := client.PullRequests.Merge(ctx, owner, repo, number, in.CommitMessage, opt)
	if err != nil {
		return nil, fmt.Errorf("PR을 병합할 수 없습니다 (%s/%s !%d): %w", owner, repo, number, err)
	}
	return result, nil
}
