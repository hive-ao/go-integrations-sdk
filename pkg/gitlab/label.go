// @author Seok Kyun. Choi.
// @since 2026-07-12
package gitlab

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// ListProjectLabelsInput filters the labels of a single project.
type ListProjectLabelsInput struct {
	ProjectPath string
	Search      string
	WithCounts  bool
	Page        int
	PerPage     int
}

// ListProjectLabels lists the labels defined on in.ProjectPath. The returned
// *gitlab.Response carries pagination metadata.
func ListProjectLabels(client *gitlab.Client, in ListProjectLabelsInput) ([]*gitlab.Label, *gitlab.Response, error) {
	opt := &gitlab.ListLabelsOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
	if in.Search != "" {
		opt.Search = gitlab.Ptr(in.Search)
	}
	if in.WithCounts {
		opt.WithCounts = gitlab.Ptr(in.WithCounts)
	}

	labels, resp, err := client.Labels.ListLabels(in.ProjectPath, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("라벨 목록을 조회할 수 없습니다 (%s): %w", in.ProjectPath, err)
	}
	return labels, resp, nil
}

// ListGroupLabelsInput filters the labels defined on a group.
type ListGroupLabelsInput struct {
	Group      string
	Search     string
	WithCounts bool
	Page       int
	PerPage    int
}

// ListGroupLabels lists the labels defined on in.Group. The returned
// *gitlab.Response carries pagination metadata.
func ListGroupLabels(client *gitlab.Client, in ListGroupLabelsInput) ([]*gitlab.GroupLabel, *gitlab.Response, error) {
	opt := &gitlab.ListGroupLabelsOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
	if in.Search != "" {
		opt.Search = gitlab.Ptr(in.Search)
	}
	if in.WithCounts {
		opt.WithCounts = gitlab.Ptr(in.WithCounts)
	}

	labels, resp, err := client.GroupLabels.ListGroupLabels(in.Group, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("그룹 라벨 목록을 조회할 수 없습니다 (%s): %w", in.Group, err)
	}
	return labels, resp, nil
}

// GetProjectLabel fetches a single project label by name.
func GetProjectLabel(client *gitlab.Client, projectPath, name string) (*gitlab.Label, error) {
	label, _, err := client.Labels.GetLabel(projectPath, name)
	if err != nil {
		return nil, fmt.Errorf("라벨을 조회할 수 없습니다 (%s, %s): %w", projectPath, name, err)
	}
	return label, nil
}

// GetGroupLabel fetches a single group label by name.
func GetGroupLabel(client *gitlab.Client, group, name string) (*gitlab.GroupLabel, error) {
	label, _, err := client.GroupLabels.GetGroupLabel(group, name)
	if err != nil {
		return nil, fmt.Errorf("그룹 라벨을 조회할 수 없습니다 (%s, %s): %w", group, name, err)
	}
	return label, nil
}

// CreateProjectLabelInput describes a project label to create.
type CreateProjectLabelInput struct {
	ProjectPath string
	Name        string
	Color       string
	Description string
	Priority    int
}

// CreateProjectLabel creates a new label on in.ProjectPath.
func CreateProjectLabel(client *gitlab.Client, in CreateProjectLabelInput) (*gitlab.Label, error) {
	opt := &gitlab.CreateLabelOptions{
		Name:  gitlab.Ptr(in.Name),
		Color: gitlab.Ptr(in.Color),
	}
	if in.Description != "" {
		opt.Description = gitlab.Ptr(in.Description)
	}
	if in.Priority > 0 {
		opt.Priority = gitlab.Ptr(in.Priority)
	}

	label, _, err := client.Labels.CreateLabel(in.ProjectPath, opt)
	if err != nil {
		return nil, fmt.Errorf("라벨을 생성할 수 없습니다 (%s, %s): %w", in.ProjectPath, in.Name, err)
	}
	return label, nil
}

// CreateGroupLabelInput describes a group label to create.
type CreateGroupLabelInput struct {
	Group       string
	Name        string
	Color       string
	Description string
	Priority    int
}

// CreateGroupLabel creates a new label on in.Group.
func CreateGroupLabel(client *gitlab.Client, in CreateGroupLabelInput) (*gitlab.GroupLabel, error) {
	opt := &gitlab.CreateGroupLabelOptions{
		Name:  gitlab.Ptr(in.Name),
		Color: gitlab.Ptr(in.Color),
	}
	if in.Description != "" {
		opt.Description = gitlab.Ptr(in.Description)
	}
	if in.Priority > 0 {
		opt.Priority = gitlab.Ptr(in.Priority)
	}

	label, _, err := client.GroupLabels.CreateGroupLabel(in.Group, opt)
	if err != nil {
		return nil, fmt.Errorf("그룹 라벨을 생성할 수 없습니다 (%s, %s): %w", in.Group, in.Name, err)
	}
	return label, nil
}

// UpdateLabelInput describes fields to change on an existing label. Only
// non-nil fields are sent to GitLab; nil fields leave the existing value
// untouched.
type UpdateLabelInput struct {
	NewName     *string
	Color       *string
	Description *string
	Priority    *int
}

// UpdateProjectLabel updates the project label identified by name.
func UpdateProjectLabel(client *gitlab.Client, projectPath, name string, in UpdateLabelInput) (*gitlab.Label, error) {
	opt := &gitlab.UpdateLabelOptions{Name: gitlab.Ptr(name)}
	if in.NewName != nil {
		opt.NewName = gitlab.Ptr(*in.NewName)
	}
	if in.Color != nil {
		opt.Color = gitlab.Ptr(*in.Color)
	}
	if in.Description != nil {
		opt.Description = gitlab.Ptr(*in.Description)
	}
	if in.Priority != nil {
		opt.Priority = gitlab.Ptr(*in.Priority)
	}

	label, _, err := client.Labels.UpdateLabel(projectPath, opt)
	if err != nil {
		return nil, fmt.Errorf("라벨을 수정할 수 없습니다 (%s, %s): %w", projectPath, name, err)
	}
	return label, nil
}

// UpdateGroupLabel updates the group label identified by name.
func UpdateGroupLabel(client *gitlab.Client, group, name string, in UpdateLabelInput) (*gitlab.GroupLabel, error) {
	opt := &gitlab.UpdateGroupLabelOptions{Name: gitlab.Ptr(name)}
	if in.NewName != nil {
		opt.NewName = gitlab.Ptr(*in.NewName)
	}
	if in.Color != nil {
		opt.Color = gitlab.Ptr(*in.Color)
	}
	if in.Description != nil {
		opt.Description = gitlab.Ptr(*in.Description)
	}
	if in.Priority != nil {
		opt.Priority = gitlab.Ptr(*in.Priority)
	}

	label, _, err := client.GroupLabels.UpdateGroupLabel(group, opt)
	if err != nil {
		return nil, fmt.Errorf("그룹 라벨을 수정할 수 없습니다 (%s, %s): %w", group, name, err)
	}
	return label, nil
}
