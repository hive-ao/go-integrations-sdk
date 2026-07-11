// @author Seok Kyun. Choi.
// @since 2026-07-11
package github

import (
	"context"

	"github.com/google/go-github/v69/github"
)

// ListPullRequestCommentsInput filters the conversation comments of a
// single pull request. GitHub treats a pull request as an issue for
// conversation comments, so this delegates to the Issues API
// (client.Issues.*) — see pr_review.go for inline diff comments, which use
// a separate API.
type ListPullRequestCommentsInput struct {
	Owner   string
	Repo    string
	Number  int
	Page    int
	PerPage int
}

// ListPullRequestComments lists the conversation comments of a pull request.
func ListPullRequestComments(ctx context.Context, client *github.Client, in ListPullRequestCommentsInput) ([]*github.IssueComment, *github.Response, error) {
	return ListIssueComments(ctx, client, ListIssueCommentsInput{
		Owner: in.Owner, Repo: in.Repo, Number: in.Number, Page: in.Page, PerPage: in.PerPage,
	})
}

// GetPullRequestComment fetches a single conversation comment by ID.
func GetPullRequestComment(ctx context.Context, client *github.Client, owner, repo string, commentID int64) (*github.IssueComment, error) {
	return GetIssueComment(ctx, client, owner, repo, commentID)
}

// CreatePullRequestComment posts a new conversation comment on a pull request.
func CreatePullRequestComment(ctx context.Context, client *github.Client, owner, repo string, number int, body string) (*github.IssueComment, error) {
	return CreateIssueComment(ctx, client, owner, repo, number, body)
}

// UpdatePullRequestComment changes the body of an existing conversation comment.
func UpdatePullRequestComment(ctx context.Context, client *github.Client, owner, repo string, commentID int64, body string) (*github.IssueComment, error) {
	return UpdateIssueComment(ctx, client, owner, repo, commentID, body)
}
