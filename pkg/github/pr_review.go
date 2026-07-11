// @author Seok Kyun. Choi.
// @since 2026-07-11
package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v69/github"
)

// ListReviewCommentsInput filters the inline diff comments of a pull request.
type ListReviewCommentsInput struct {
	Owner   string
	Repo    string
	Number  int
	Page    int
	PerPage int
}

// ListReviewComments lists the inline diff comments of a pull request.
func ListReviewComments(ctx context.Context, client *github.Client, in ListReviewCommentsInput) ([]*github.PullRequestComment, *github.Response, error) {
	opt := &github.PullRequestListCommentsOptions{
		ListOptions: github.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}

	comments, resp, err := client.PullRequests.ListComments(ctx, in.Owner, in.Repo, in.Number, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("리뷰 댓글 목록을 조회할 수 없습니다 (%s/%s !%d): %w", in.Owner, in.Repo, in.Number, err)
	}
	return comments, resp, nil
}

// ReviewCommentInput describes a single inline diff comment to include in a
// review created by CreateReview.
type ReviewCommentInput struct {
	Path string
	Line int
	Body string
}

// CreateReviewInput describes a pull request review to create.
type CreateReviewInput struct {
	Owner    string
	Repo     string
	Number   int
	Body     string
	Event    string // "APPROVE", "REQUEST_CHANGES", "COMMENT"
	Comments []ReviewCommentInput
}

// CreateReview submits a pull request review, optionally with inline diff
// comments anchored to specific files and lines.
func CreateReview(ctx context.Context, client *github.Client, in CreateReviewInput) (*github.PullRequestReview, error) {
	req := &github.PullRequestReviewRequest{}
	if in.Body != "" {
		req.Body = github.Ptr(in.Body)
	}
	if in.Event != "" {
		req.Event = github.Ptr(in.Event)
	}
	if len(in.Comments) > 0 {
		comments := make([]*github.DraftReviewComment, len(in.Comments))
		for i, c := range in.Comments {
			comments[i] = &github.DraftReviewComment{
				Path: github.Ptr(c.Path),
				Line: github.Ptr(c.Line),
				Body: github.Ptr(c.Body),
			}
		}
		req.Comments = comments
	}

	review, _, err := client.PullRequests.CreateReview(ctx, in.Owner, in.Repo, in.Number, req)
	if err != nil {
		return nil, fmt.Errorf("리뷰를 생성할 수 없습니다 (%s/%s !%d): %w", in.Owner, in.Repo, in.Number, err)
	}
	return review, nil
}
