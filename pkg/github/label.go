// @author Seok Kyun. Choi.
// @since 2026-07-12
package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v69/github"
)

// ListLabelsInput filters the labels of a single repository.
type ListLabelsInput struct {
	Owner   string
	Repo    string
	Page    int
	PerPage int
}

// ListLabels lists the labels defined on a repository.
func ListLabels(ctx context.Context, client *github.Client, in ListLabelsInput) ([]*github.Label, *github.Response, error) {
	opt := &github.ListOptions{Page: in.Page, PerPage: in.PerPage}

	labels, resp, err := client.Issues.ListLabels(ctx, in.Owner, in.Repo, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("라벨 목록을 조회할 수 없습니다 (%s/%s): %w", in.Owner, in.Repo, err)
	}
	return labels, resp, nil
}

// GetLabel fetches a single label by name.
func GetLabel(ctx context.Context, client *github.Client, owner, repo, name string) (*github.Label, error) {
	label, _, err := client.Issues.GetLabel(ctx, owner, repo, name)
	if err != nil {
		return nil, fmt.Errorf("라벨을 조회할 수 없습니다 (%s/%s %s): %w", owner, repo, name, err)
	}
	return label, nil
}

// CreateLabelInput describes a label to create.
type CreateLabelInput struct {
	Owner       string
	Repo        string
	Name        string
	Color       string
	Description string
}

// CreateLabel creates a new label on a repository.
func CreateLabel(ctx context.Context, client *github.Client, in CreateLabelInput) (*github.Label, error) {
	label := &github.Label{
		Name:  github.Ptr(in.Name),
		Color: github.Ptr(in.Color),
	}
	if in.Description != "" {
		label.Description = github.Ptr(in.Description)
	}

	l, _, err := client.Issues.CreateLabel(ctx, in.Owner, in.Repo, label)
	if err != nil {
		return nil, fmt.Errorf("라벨을 생성할 수 없습니다 (%s/%s %s): %w", in.Owner, in.Repo, in.Name, err)
	}
	return l, nil
}

// UpdateLabelInput describes fields to change on an existing label. Only
// non-nil fields are sent to GitHub; nil fields leave the existing value
// untouched. Set NewName to rename the label.
type UpdateLabelInput struct {
	NewName     *string
	Color       *string
	Description *string
}

// UpdateLabel updates the label identified by name.
func UpdateLabel(ctx context.Context, client *github.Client, owner, repo, name string, in UpdateLabelInput) (*github.Label, error) {
	label := &github.Label{
		Name:        in.NewName,
		Color:       in.Color,
		Description: in.Description,
	}

	l, _, err := client.Issues.EditLabel(ctx, owner, repo, name, label)
	if err != nil {
		return nil, fmt.Errorf("라벨을 수정할 수 없습니다 (%s/%s %s): %w", owner, repo, name, err)
	}
	return l, nil
}
