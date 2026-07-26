// @author Seok Kyun. Choi.
// @since 2026-07-26
package gitlab

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// ListMilestonesInput filters the milestones of a single project.
type ListMilestonesInput struct {
	ProjectPath string
	State       string // active|closed
	Search      string
	Page        int
	PerPage     int
}

// ListMilestones lists the milestones of in.ProjectPath.
func ListMilestones(client *gitlab.Client, in ListMilestonesInput) ([]*gitlab.Milestone, *gitlab.Response, error) {
	opt := &gitlab.ListMilestonesOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
	if in.State != "" {
		opt.State = gitlab.Ptr(in.State)
	}
	if in.Search != "" {
		opt.Search = gitlab.Ptr(in.Search)
	}

	milestones, resp, err := client.Milestones.ListMilestones(in.ProjectPath, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("마일스톤 목록을 조회할 수 없습니다 (%s): %w", in.ProjectPath, err)
	}
	return milestones, resp, nil
}

// GetMilestone fetches a single milestone by ID.
func GetMilestone(client *gitlab.Client, projectPath string, milestoneID int) (*gitlab.Milestone, error) {
	milestone, _, err := client.Milestones.GetMilestone(projectPath, milestoneID)
	if err != nil {
		return nil, fmt.Errorf("마일스톤을 조회할 수 없습니다 (%s #%d): %w", projectPath, milestoneID, err)
	}
	return milestone, nil
}

// CreateMilestoneInput describes a milestone to create.
type CreateMilestoneInput struct {
	ProjectPath string
	Title       string
	Description string
	StartDate   string // YYYY-MM-DD
	DueDate     string // YYYY-MM-DD
}

// CreateMilestone creates a new project milestone.
func CreateMilestone(client *gitlab.Client, in CreateMilestoneInput) (*gitlab.Milestone, error) {
	opt := &gitlab.CreateMilestoneOptions{Title: gitlab.Ptr(in.Title)}
	if in.Description != "" {
		opt.Description = gitlab.Ptr(in.Description)
	}
	if in.StartDate != "" {
		t, err := gitlab.ParseISOTime(in.StartDate)
		if err != nil {
			return nil, fmt.Errorf("잘못된 시작일입니다 (%s): %w", in.StartDate, err)
		}
		opt.StartDate = &t
	}
	if in.DueDate != "" {
		t, err := gitlab.ParseISOTime(in.DueDate)
		if err != nil {
			return nil, fmt.Errorf("잘못된 마감일입니다 (%s): %w", in.DueDate, err)
		}
		opt.DueDate = &t
	}

	milestone, _, err := client.Milestones.CreateMilestone(in.ProjectPath, opt)
	if err != nil {
		return nil, fmt.Errorf("마일스톤을 생성할 수 없습니다 (%s): %w", in.ProjectPath, err)
	}
	return milestone, nil
}

// UpdateMilestoneInput describes fields to change on an existing milestone.
// Only non-nil fields are sent to GitLab; nil fields leave the existing
// value untouched. State is one of "close"|"activate" (GitLab's state_event).
type UpdateMilestoneInput struct {
	Title       *string
	Description *string
	StartDate   *string // YYYY-MM-DD
	DueDate     *string // YYYY-MM-DD
	State       *string
}

// UpdateMilestone updates the milestone identified by milestoneID. There is
// no DeleteMilestone — closing a milestone (State: "close") is the
// non-destructive equivalent.
func UpdateMilestone(client *gitlab.Client, projectPath string, milestoneID int, in UpdateMilestoneInput) (*gitlab.Milestone, error) {
	opt := &gitlab.UpdateMilestoneOptions{}

	if in.Title != nil {
		opt.Title = gitlab.Ptr(*in.Title)
	}
	if in.Description != nil {
		opt.Description = gitlab.Ptr(*in.Description)
	}
	if in.State != nil {
		opt.StateEvent = gitlab.Ptr(*in.State)
	}
	if in.StartDate != nil {
		t, err := gitlab.ParseISOTime(*in.StartDate)
		if err != nil {
			return nil, fmt.Errorf("잘못된 시작일입니다 (%s): %w", *in.StartDate, err)
		}
		opt.StartDate = &t
	}
	if in.DueDate != nil {
		t, err := gitlab.ParseISOTime(*in.DueDate)
		if err != nil {
			return nil, fmt.Errorf("잘못된 마감일입니다 (%s): %w", *in.DueDate, err)
		}
		opt.DueDate = &t
	}

	milestone, _, err := client.Milestones.UpdateMilestone(projectPath, milestoneID, opt)
	if err != nil {
		return nil, fmt.Errorf("마일스톤을 수정할 수 없습니다 (%s #%d): %w", projectPath, milestoneID, err)
	}
	return milestone, nil
}
