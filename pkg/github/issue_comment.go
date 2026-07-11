// @author Seok Kyun. Choi.
// @since 2026-07-11
package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v69/github"
)

// ListIssueCommentsInput filters the comments of a single issue.
type ListIssueCommentsInput struct {
	Owner   string
	Repo    string
	Number  int
	Page    int
	PerPage int
}

// ListIssueComments lists the comments of an issue. Unlike GitLab's Notes
// API, GitHub's Issue Comments API only returns user-authored comments —
// system events (label changes, etc.) are separate Timeline events, so
// there is no IncludeSystem filter here.
func ListIssueComments(ctx context.Context, client *github.Client, in ListIssueCommentsInput) ([]*github.IssueComment, *github.Response, error) {
	opt := &github.IssueListCommentsOptions{
		ListOptions: github.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}

	comments, resp, err := client.Issues.ListComments(ctx, in.Owner, in.Repo, in.Number, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("댓글 목록을 조회할 수 없습니다 (%s/%s #%d): %w", in.Owner, in.Repo, in.Number, err)
	}
	return comments, resp, nil
}

// GetIssueComment fetches a single comment by ID.
func GetIssueComment(ctx context.Context, client *github.Client, owner, repo string, commentID int64) (*github.IssueComment, error) {
	comment, _, err := client.Issues.GetComment(ctx, owner, repo, commentID)
	if err != nil {
		return nil, fmt.Errorf("댓글을 조회할 수 없습니다 (%s/%s, comment %d): %w", owner, repo, commentID, err)
	}
	return comment, nil
}

// CreateIssueComment posts a new comment on an issue.
func CreateIssueComment(ctx context.Context, client *github.Client, owner, repo string, number int, body string) (*github.IssueComment, error) {
	comment := &github.IssueComment{Body: github.Ptr(body)}

	created, _, err := client.Issues.CreateComment(ctx, owner, repo, number, comment)
	if err != nil {
		return nil, fmt.Errorf("댓글을 작성할 수 없습니다 (%s/%s #%d): %w", owner, repo, number, err)
	}
	return created, nil
}

// UpdateIssueComment changes the body of an existing comment.
func UpdateIssueComment(ctx context.Context, client *github.Client, owner, repo string, commentID int64, body string) (*github.IssueComment, error) {
	comment := &github.IssueComment{Body: github.Ptr(body)}

	updated, _, err := client.Issues.EditComment(ctx, owner, repo, commentID, comment)
	if err != nil {
		return nil, fmt.Errorf("댓글을 수정할 수 없습니다 (%s/%s, comment %d): %w", owner, repo, commentID, err)
	}
	return updated, nil
}
