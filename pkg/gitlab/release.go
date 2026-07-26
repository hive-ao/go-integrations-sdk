// @author Seok Kyun. Choi.
// @since 2026-07-26
package gitlab

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// ListReleasesInput filters the releases of a single project.
type ListReleasesInput struct {
	ProjectPath string
	OrderBy     string
	Sort        string
	Page        int
	PerPage     int
}

// ListReleases lists the releases of in.ProjectPath, newest first by
// default.
func ListReleases(client *gitlab.Client, in ListReleasesInput) ([]*gitlab.Release, *gitlab.Response, error) {
	opt := &gitlab.ListReleasesOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
	if in.OrderBy != "" {
		opt.OrderBy = gitlab.Ptr(in.OrderBy)
	}
	if in.Sort != "" {
		opt.Sort = gitlab.Ptr(in.Sort)
	}

	releases, resp, err := client.Releases.ListReleases(in.ProjectPath, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("릴리스 목록을 조회할 수 없습니다 (%s): %w", in.ProjectPath, err)
	}
	return releases, resp, nil
}

// GetRelease fetches a single release by its tag name.
func GetRelease(client *gitlab.Client, projectPath, tagName string) (*gitlab.Release, error) {
	release, _, err := client.Releases.GetRelease(projectPath, tagName)
	if err != nil {
		return nil, fmt.Errorf("릴리스를 조회할 수 없습니다 (%s %s): %w", projectPath, tagName, err)
	}
	return release, nil
}

// CreateReleaseInput describes a release to create.
//
// If TagName does not already exist in the repository, GitLab creates it
// automatically from Ref (or the default branch, if Ref is empty) as a
// side effect of creating the release — there is no separate confirmation
// step. Pass an existing tag name if the tag should already exist.
type CreateReleaseInput struct {
	ProjectPath string
	TagName     string
	Name        string
	Description string
	Ref         string // only used when TagName does not yet exist
}

// CreateRelease creates a new release. See CreateReleaseInput for the tag
// auto-creation side effect.
func CreateRelease(client *gitlab.Client, in CreateReleaseInput) (*gitlab.Release, error) {
	opt := &gitlab.CreateReleaseOptions{TagName: gitlab.Ptr(in.TagName)}
	if in.Name != "" {
		opt.Name = gitlab.Ptr(in.Name)
	}
	if in.Description != "" {
		opt.Description = gitlab.Ptr(in.Description)
	}
	if in.Ref != "" {
		opt.Ref = gitlab.Ptr(in.Ref)
	}

	release, _, err := client.Releases.CreateRelease(in.ProjectPath, opt)
	if err != nil {
		return nil, fmt.Errorf("릴리스를 생성할 수 없습니다 (%s %s): %w", in.ProjectPath, in.TagName, err)
	}
	return release, nil
}

// UpdateReleaseInput describes fields to change on an existing release.
// Only non-nil fields are sent to GitLab; nil fields leave the existing
// value untouched. There is no DeleteRelease.
type UpdateReleaseInput struct {
	Name        *string
	Description *string
}

// UpdateRelease updates the release identified by tagName.
func UpdateRelease(client *gitlab.Client, projectPath, tagName string, in UpdateReleaseInput) (*gitlab.Release, error) {
	opt := &gitlab.UpdateReleaseOptions{}
	if in.Name != nil {
		opt.Name = gitlab.Ptr(*in.Name)
	}
	if in.Description != nil {
		opt.Description = gitlab.Ptr(*in.Description)
	}

	release, _, err := client.Releases.UpdateRelease(projectPath, tagName, opt)
	if err != nil {
		return nil, fmt.Errorf("릴리스를 수정할 수 없습니다 (%s %s): %w", projectPath, tagName, err)
	}
	return release, nil
}
