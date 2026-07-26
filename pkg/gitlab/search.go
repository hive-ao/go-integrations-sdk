// @author Seok Kyun. Choi.
// @since 2026-07-26
package gitlab

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// SearchInput describes a GitLab search query and its scope. If ProjectPath
// is set, the search is scoped to that project. Otherwise, if Group is set,
// the search is scoped to that group (including subgroups). If neither is
// set, the search runs globally across everything the token can see.
type SearchInput struct {
	Query       string
	ProjectPath string
	Group       string
	Page        int
	PerPage     int
}

func (in SearchInput) toOptions() *gitlab.SearchOptions {
	return &gitlab.SearchOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
}

// SearchIssues searches issues matching in.Query within the scope described
// by in (project, group, or global).
func SearchIssues(client *gitlab.Client, in SearchInput) ([]*gitlab.Issue, *gitlab.Response, error) {
	opt := in.toOptions()

	var (
		issues []*gitlab.Issue
		resp   *gitlab.Response
		err    error
	)
	switch {
	case in.ProjectPath != "":
		issues, resp, err = client.Search.IssuesByProject(in.ProjectPath, in.Query, opt)
	case in.Group != "":
		issues, resp, err = client.Search.IssuesByGroup(in.Group, in.Query, opt)
	default:
		issues, resp, err = client.Search.Issues(in.Query, opt)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("이슈를 검색할 수 없습니다 (%q): %w", in.Query, err)
	}
	return issues, resp, nil
}

// SearchMergeRequests searches merge requests matching in.Query within the
// scope described by in (project, group, or global).
func SearchMergeRequests(client *gitlab.Client, in SearchInput) ([]*gitlab.MergeRequest, *gitlab.Response, error) {
	opt := in.toOptions()

	var (
		mrs  []*gitlab.MergeRequest
		resp *gitlab.Response
		err  error
	)
	switch {
	case in.ProjectPath != "":
		mrs, resp, err = client.Search.MergeRequestsByProject(in.ProjectPath, in.Query, opt)
	case in.Group != "":
		mrs, resp, err = client.Search.MergeRequestsByGroup(in.Group, in.Query, opt)
	default:
		mrs, resp, err = client.Search.MergeRequests(in.Query, opt)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("MR을 검색할 수 없습니다 (%q): %w", in.Query, err)
	}
	return mrs, resp, nil
}

// SearchCommits searches commits matching in.Query within the scope
// described by in (project or group — GitLab has no global commit search).
func SearchCommits(client *gitlab.Client, in SearchInput) ([]*gitlab.Commit, *gitlab.Response, error) {
	opt := in.toOptions()

	var (
		commits []*gitlab.Commit
		resp    *gitlab.Response
		err     error
	)
	switch {
	case in.ProjectPath != "":
		commits, resp, err = client.Search.CommitsByProject(in.ProjectPath, in.Query, opt)
	case in.Group != "":
		commits, resp, err = client.Search.CommitsByGroup(in.Group, in.Query, opt)
	default:
		return nil, nil, fmt.Errorf("커밋 검색은 프로젝트 또는 그룹 범위가 필요합니다 (%q)", in.Query)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("커밋을 검색할 수 없습니다 (%q): %w", in.Query, err)
	}
	return commits, resp, nil
}

// SearchProjects searches projects matching in.Query. If in.Group is set,
// the search is scoped to that group; in.ProjectPath is not applicable here
// since projects themselves are the result type.
func SearchProjects(client *gitlab.Client, in SearchInput) ([]*gitlab.Project, *gitlab.Response, error) {
	opt := in.toOptions()

	var (
		projects []*gitlab.Project
		resp     *gitlab.Response
		err      error
	)
	if in.Group != "" {
		projects, resp, err = client.Search.ProjectsByGroup(in.Group, in.Query, opt)
	} else {
		projects, resp, err = client.Search.Projects(in.Query, opt)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("프로젝트를 검색할 수 없습니다 (%q): %w", in.Query, err)
	}
	return projects, resp, nil
}
