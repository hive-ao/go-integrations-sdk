// @author Seok Kyun. Choi.
// @since 2026-07-11
package github

import (
	"context"
	"fmt"
	"time"

	"github.com/google/go-github/v69/github"
)

// ListIssuesInput filters the issues of a single repository.
type ListIssuesInput struct {
	Owner     string
	Repo      string
	State     string
	Labels    []string
	Milestone string
	Assignee  string
	Creator   string
	Sort      string
	Direction string
	Page      int
	PerPage   int
	// Since, if non-zero, limits results to issues updated at or after
	// this time (GitHub's since query param) — useful for polling for
	// changes since a cursor.
	Since time.Time
}

// ListIssues lists the issues of a repository. GitHub's Issues API also
// returns pull requests — callers that need issues only should check
// IsPullRequest() on each result.
func ListIssues(ctx context.Context, client *github.Client, in ListIssuesInput) ([]*github.Issue, *github.Response, error) {
	opt := &github.IssueListByRepoOptions{
		Milestone:   in.Milestone,
		State:       in.State,
		Assignee:    in.Assignee,
		Creator:     in.Creator,
		Labels:      in.Labels,
		Sort:        in.Sort,
		Direction:   in.Direction,
		Since:       in.Since,
		ListOptions: github.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}

	issues, resp, err := client.Issues.ListByRepo(ctx, in.Owner, in.Repo, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("이슈 목록을 조회할 수 없습니다 (%s/%s): %w", in.Owner, in.Repo, err)
	}
	return issues, resp, nil
}

// GetIssue fetches a single issue by number.
func GetIssue(ctx context.Context, client *github.Client, owner, repo string, number int) (*github.Issue, error) {
	issue, _, err := client.Issues.Get(ctx, owner, repo, number)
	if err != nil {
		return nil, fmt.Errorf("이슈를 조회할 수 없습니다 (%s/%s #%d): %w", owner, repo, number, err)
	}
	return issue, nil
}

// CreateIssueInput describes an issue to create.
type CreateIssueInput struct {
	Owner     string
	Repo      string
	Title     string
	Body      string
	Assignees []string
	Labels    []string
	Milestone int
}

// CreateIssue opens a new issue.
func CreateIssue(ctx context.Context, client *github.Client, in CreateIssueInput) (*github.Issue, error) {
	req := &github.IssueRequest{Title: github.Ptr(in.Title)}
	if in.Body != "" {
		req.Body = github.Ptr(in.Body)
	}
	if len(in.Assignees) > 0 {
		req.Assignees = &in.Assignees
	}
	if len(in.Labels) > 0 {
		req.Labels = &in.Labels
	}
	if in.Milestone > 0 {
		req.Milestone = github.Ptr(in.Milestone)
	}

	issue, _, err := client.Issues.Create(ctx, in.Owner, in.Repo, req)
	if err != nil {
		return nil, fmt.Errorf("이슈를 생성할 수 없습니다 (%s/%s): %w", in.Owner, in.Repo, err)
	}
	return issue, nil
}

// UpdateIssueInput describes fields to change on an existing issue. Only
// non-nil fields are sent to GitHub; nil fields leave the existing value
// untouched.
type UpdateIssueInput struct {
	Title     *string
	Body      *string
	Assignees *[]string
	Labels    *[]string
	Milestone *int
}

// UpdateIssue updates the issue identified by number.
func UpdateIssue(ctx context.Context, client *github.Client, owner, repo string, number int, in UpdateIssueInput) (*github.Issue, error) {
	req := &github.IssueRequest{
		Title:     in.Title,
		Body:      in.Body,
		Assignees: in.Assignees,
		Labels:    in.Labels,
		Milestone: in.Milestone,
	}

	issue, _, err := client.Issues.Edit(ctx, owner, repo, number, req)
	if err != nil {
		return nil, fmt.Errorf("이슈를 수정할 수 없습니다 (%s/%s #%d): %w", owner, repo, number, err)
	}
	return issue, nil
}

// CloseIssue transitions the issue to the closed state.
func CloseIssue(ctx context.Context, client *github.Client, owner, repo string, number int) (*github.Issue, error) {
	req := &github.IssueRequest{State: github.Ptr("closed")}

	issue, _, err := client.Issues.Edit(ctx, owner, repo, number, req)
	if err != nil {
		return nil, fmt.Errorf("이슈를 닫을 수 없습니다 (%s/%s #%d): %w", owner, repo, number, err)
	}
	return issue, nil
}

// ReopenIssue transitions the issue back to the open state.
func ReopenIssue(ctx context.Context, client *github.Client, owner, repo string, number int) (*github.Issue, error) {
	req := &github.IssueRequest{State: github.Ptr("open")}

	issue, _, err := client.Issues.Edit(ctx, owner, repo, number, req)
	if err != nil {
		return nil, fmt.Errorf("이슈를 재오픈할 수 없습니다 (%s/%s #%d): %w", owner, repo, number, err)
	}
	return issue, nil
}
