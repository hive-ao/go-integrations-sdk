// @author Seok Kyun. Choi.
// @since 2026-07-26
package gitlab

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// ListCommitsInput filters the commits of a single project.
type ListCommitsInput struct {
	ProjectPath string
	RefName     string // branch, tag, or SHA; defaults to the default branch
	Path        string // limit to commits touching this file path
	Author      string
	Page        int
	PerPage     int
}

// ListCommits lists the commits of in.ProjectPath.
func ListCommits(client *gitlab.Client, in ListCommitsInput) ([]*gitlab.Commit, *gitlab.Response, error) {
	opt := &gitlab.ListCommitsOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
	if in.RefName != "" {
		opt.RefName = gitlab.Ptr(in.RefName)
	}
	if in.Path != "" {
		opt.Path = gitlab.Ptr(in.Path)
	}
	if in.Author != "" {
		opt.Author = gitlab.Ptr(in.Author)
	}

	commits, resp, err := client.Commits.ListCommits(in.ProjectPath, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("커밋 목록을 조회할 수 없습니다 (%s): %w", in.ProjectPath, err)
	}
	return commits, resp, nil
}

// GetCommit fetches a single commit by SHA (or branch/tag name).
func GetCommit(client *gitlab.Client, projectPath, sha string) (*gitlab.Commit, error) {
	commit, _, err := client.Commits.GetCommit(projectPath, sha, nil)
	if err != nil {
		return nil, fmt.Errorf("커밋을 조회할 수 없습니다 (%s %s): %w", projectPath, sha, err)
	}
	return commit, nil
}

// CompareBranches compares two refs (branches, tags, or commit SHAs) and
// returns the commits and diffs between them.
func CompareBranches(client *gitlab.Client, projectPath, from, to string) (*gitlab.Compare, error) {
	opt := &gitlab.CompareOptions{
		From: gitlab.Ptr(from),
		To:   gitlab.Ptr(to),
	}

	cmp, _, err := client.Repositories.Compare(projectPath, opt)
	if err != nil {
		return nil, fmt.Errorf("브랜치를 비교할 수 없습니다 (%s %s..%s): %w", projectPath, from, to, err)
	}
	return cmp, nil
}

// GetCommitComments lists the comments posted on a commit.
func GetCommitComments(client *gitlab.Client, projectPath, sha string) ([]*gitlab.CommitComment, error) {
	comments, _, err := client.Commits.GetCommitComments(projectPath, sha, nil)
	if err != nil {
		return nil, fmt.Errorf("커밋 댓글을 조회할 수 없습니다 (%s %s): %w", projectPath, sha, err)
	}
	return comments, nil
}

// PostCommitComment posts a comment on a commit. path/line/lineType, if all
// set, anchor the comment to a specific line of the diff (lineType is
// "new" or "old"); leave them zero-valued for a general commit comment.
func PostCommitComment(client *gitlab.Client, projectPath, sha, body, path string, line int, lineType string) (*gitlab.CommitComment, error) {
	opt := &gitlab.PostCommitCommentOptions{Note: gitlab.Ptr(body)}
	if path != "" {
		opt.Path = gitlab.Ptr(path)
		opt.Line = gitlab.Ptr(line)
		opt.LineType = gitlab.Ptr(lineType)
	}

	comment, _, err := client.Commits.PostCommitComment(projectPath, sha, opt)
	if err != nil {
		return nil, fmt.Errorf("커밋 댓글을 작성할 수 없습니다 (%s %s): %w", projectPath, sha, err)
	}
	return comment, nil
}

// GetCommitStatuses lists the CI/external statuses reported for a commit.
func GetCommitStatuses(client *gitlab.Client, projectPath, sha string) ([]*gitlab.CommitStatus, error) {
	statuses, _, err := client.Commits.GetCommitStatuses(projectPath, sha, nil)
	if err != nil {
		return nil, fmt.Errorf("커밋 상태를 조회할 수 없습니다 (%s %s): %w", projectPath, sha, err)
	}
	return statuses, nil
}

// SetCommitStatusInput describes a status to report against a commit —
// typically used by external CI systems or bots to annotate a SHA with a
// build/check result.
type SetCommitStatusInput struct {
	State       string // pending|running|success|failed|canceled
	Ref         string
	Name        string
	Context     string
	TargetURL   string
	Description string
}

// SetCommitStatus reports a status against a commit.
func SetCommitStatus(client *gitlab.Client, projectPath, sha string, in SetCommitStatusInput) (*gitlab.CommitStatus, error) {
	opt := &gitlab.SetCommitStatusOptions{State: gitlab.BuildStateValue(in.State)}
	if in.Ref != "" {
		opt.Ref = gitlab.Ptr(in.Ref)
	}
	if in.Name != "" {
		opt.Name = gitlab.Ptr(in.Name)
	}
	if in.Context != "" {
		opt.Context = gitlab.Ptr(in.Context)
	}
	if in.TargetURL != "" {
		opt.TargetURL = gitlab.Ptr(in.TargetURL)
	}
	if in.Description != "" {
		opt.Description = gitlab.Ptr(in.Description)
	}

	status, _, err := client.Commits.SetCommitStatus(projectPath, sha, opt)
	if err != nil {
		return nil, fmt.Errorf("커밋 상태를 설정할 수 없습니다 (%s %s): %w", projectPath, sha, err)
	}
	return status, nil
}
