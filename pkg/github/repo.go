// @author Seok Kyun. Choi.
// @since 2026-07-11
package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v69/github"
)

// ListReposInput filters the repositories to list. Set Org to list an
// organization's repositories, User to list a specific user's public
// repositories, or leave both empty to list the authenticated user's
// repositories.
type ListReposInput struct {
	Org       string
	User      string
	Type      string
	Sort      string
	Direction string
	Page      int
	PerPage   int
}

// ListRepos lists repositories, scoped by in.Org, in.User, or the
// authenticated user (see ListReposInput).
func ListRepos(ctx context.Context, client *github.Client, in ListReposInput) ([]*github.Repository, *github.Response, error) {
	listOpts := github.ListOptions{Page: in.Page, PerPage: in.PerPage}

	switch {
	case in.Org != "":
		opt := &github.RepositoryListByOrgOptions{Type: in.Type, Sort: in.Sort, Direction: in.Direction, ListOptions: listOpts}
		repos, resp, err := client.Repositories.ListByOrg(ctx, in.Org, opt)
		if err != nil {
			return nil, nil, fmt.Errorf("조직 저장소 목록을 조회할 수 없습니다 (%s): %w", in.Org, err)
		}
		return repos, resp, nil
	case in.User != "":
		opt := &github.RepositoryListByUserOptions{Type: in.Type, Sort: in.Sort, Direction: in.Direction, ListOptions: listOpts}
		repos, resp, err := client.Repositories.ListByUser(ctx, in.User, opt)
		if err != nil {
			return nil, nil, fmt.Errorf("사용자 저장소 목록을 조회할 수 없습니다 (%s): %w", in.User, err)
		}
		return repos, resp, nil
	default:
		opt := &github.RepositoryListByAuthenticatedUserOptions{Type: in.Type, Sort: in.Sort, Direction: in.Direction, ListOptions: listOpts}
		repos, resp, err := client.Repositories.ListByAuthenticatedUser(ctx, opt)
		if err != nil {
			return nil, nil, fmt.Errorf("저장소 목록을 조회할 수 없습니다: %w", err)
		}
		return repos, resp, nil
	}
}

// GetRepo fetches a single repository.
func GetRepo(ctx context.Context, client *github.Client, owner, repo string) (*github.Repository, error) {
	r, _, err := client.Repositories.Get(ctx, owner, repo)
	if err != nil {
		return nil, fmt.Errorf("저장소를 조회할 수 없습니다 (%s/%s): %w", owner, repo, err)
	}
	return r, nil
}

// CreateRepoInput describes a repository to create. Leave Org empty to
// create the repository under the authenticated user.
type CreateRepoInput struct {
	Org         string
	Name        string
	Description string
	Private     bool
}

// CreateRepo creates a new repository.
func CreateRepo(ctx context.Context, client *github.Client, in CreateRepoInput) (*github.Repository, error) {
	repo := &github.Repository{
		Name:    github.Ptr(in.Name),
		Private: github.Ptr(in.Private),
	}
	if in.Description != "" {
		repo.Description = github.Ptr(in.Description)
	}

	r, _, err := client.Repositories.Create(ctx, in.Org, repo)
	if err != nil {
		return nil, fmt.Errorf("저장소를 생성할 수 없습니다 (%s): %w", in.Name, err)
	}
	return r, nil
}

// UpdateRepoInput describes fields to change on an existing repository.
// Only non-nil fields are sent to GitHub; nil fields leave the existing
// value untouched.
type UpdateRepoInput struct {
	Name          *string
	Description   *string
	Private       *bool
	DefaultBranch *string
}

// UpdateRepo updates the repository identified by owner/repo.
func UpdateRepo(ctx context.Context, client *github.Client, owner, repo string, in UpdateRepoInput) (*github.Repository, error) {
	req := &github.Repository{
		Name:          in.Name,
		Description:   in.Description,
		Private:       in.Private,
		DefaultBranch: in.DefaultBranch,
	}

	r, _, err := client.Repositories.Edit(ctx, owner, repo, req)
	if err != nil {
		return nil, fmt.Errorf("저장소를 수정할 수 없습니다 (%s/%s): %w", owner, repo, err)
	}
	return r, nil
}

// ArchiveRepo archives the repository identified by owner/repo, making it
// read-only. Only the archived flag is sent. GitHub's API cannot unarchive;
// that must be done in the web UI (Settings > Danger Zone).
func ArchiveRepo(ctx context.Context, client *github.Client, owner, repo string) (*github.Repository, error) {
	r, _, err := client.Repositories.Edit(ctx, owner, repo, &github.Repository{Archived: github.Ptr(true)})
	if err != nil {
		return nil, fmt.Errorf("저장소를 아카이브할 수 없습니다 (%s/%s): %w", owner, repo, err)
	}
	return r, nil
}
