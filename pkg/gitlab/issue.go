// @author Seok Kyun. Choi.
// @since 2026-07-11
package gitlab

import (
	"fmt"
	"time"

	"github.com/xanzy/go-gitlab"
)

// ListIssuesInput filters the issues of a single project.
type ListIssuesInput struct {
	ProjectPath string
	State       string
	Labels      []string
	Milestone   string
	Search      string
	Author      string
	Assignee    string
	Page        int
	PerPage     int
	OrderBy     string
	Sort        string
	// UpdatedAfter, if non-nil, limits results to issues updated at or
	// after this time (GitLab's updated_after query param) — useful for
	// polling for changes since a cursor.
	UpdatedAfter *time.Time
}

// ListIssues lists the issues of in.ProjectPath. The returned *gitlab.Response
// carries pagination metadata (TotalItems, CurrentPage, ItemsPerPage).
func ListIssues(client *gitlab.Client, in ListIssuesInput) ([]*gitlab.Issue, *gitlab.Response, error) {
	opt := &gitlab.ListProjectIssuesOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
	if in.State != "" {
		opt.State = gitlab.Ptr(in.State)
	}
	if in.Milestone != "" {
		opt.Milestone = gitlab.Ptr(in.Milestone)
	}
	if in.Search != "" {
		opt.Search = gitlab.Ptr(in.Search)
	}
	if in.Author != "" {
		opt.AuthorUsername = gitlab.Ptr(in.Author)
	}
	if in.OrderBy != "" {
		opt.OrderBy = gitlab.Ptr(in.OrderBy)
	}
	if in.Sort != "" {
		opt.Sort = gitlab.Ptr(in.Sort)
	}
	if len(in.Labels) > 0 {
		labels := gitlab.LabelOptions(in.Labels)
		opt.Labels = &labels
	}
	if in.Assignee != "" {
		opt.AssigneeUsername = gitlab.Ptr(in.Assignee)
	}
	if in.UpdatedAfter != nil {
		opt.UpdatedAfter = in.UpdatedAfter
	}

	issues, resp, err := client.Issues.ListProjectIssues(in.ProjectPath, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("이슈 목록을 조회할 수 없습니다 (%s): %w", in.ProjectPath, err)
	}
	return issues, resp, nil
}

// ListGroupIssuesInput filters the issues across every project in a group
// (including subgroups, per GitLab's default).
type ListGroupIssuesInput struct {
	Group     string
	State     string
	Labels    []string
	Milestone string
	Search    string
	Author    string
	Assignee  string
	Page      int
	PerPage   int
	OrderBy   string
	Sort      string
}

// ListGroupIssues lists the issues across every project in in.Group — use
// this for group-wide issue listing instead of scoping to a single project.
// The returned *gitlab.Response carries pagination metadata.
func ListGroupIssues(client *gitlab.Client, in ListGroupIssuesInput) ([]*gitlab.Issue, *gitlab.Response, error) {
	opt := &gitlab.ListGroupIssuesOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
	if in.State != "" {
		opt.State = gitlab.Ptr(in.State)
	}
	if in.Milestone != "" {
		opt.Milestone = gitlab.Ptr(in.Milestone)
	}
	if in.Search != "" {
		opt.Search = gitlab.Ptr(in.Search)
	}
	if in.Author != "" {
		opt.AuthorUsername = gitlab.Ptr(in.Author)
	}
	if in.OrderBy != "" {
		opt.OrderBy = gitlab.Ptr(in.OrderBy)
	}
	if in.Sort != "" {
		opt.Sort = gitlab.Ptr(in.Sort)
	}
	if len(in.Labels) > 0 {
		labels := gitlab.LabelOptions(in.Labels)
		opt.Labels = &labels
	}
	if in.Assignee != "" {
		opt.AssigneeUsername = gitlab.Ptr(in.Assignee)
	}

	issues, resp, err := client.Issues.ListGroupIssues(in.Group, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("그룹 이슈 목록을 조회할 수 없습니다 (%s): %w", in.Group, err)
	}
	return issues, resp, nil
}

// GetIssue fetches a single issue by IID.
func GetIssue(client *gitlab.Client, projectPath string, iid int) (*gitlab.Issue, error) {
	issue, _, err := client.Issues.GetIssue(projectPath, iid)
	if err != nil {
		return nil, fmt.Errorf("이슈를 조회할 수 없습니다 (%s #%d): %w", projectPath, iid, err)
	}
	return issue, nil
}

// resolveUserIDs converts a list of usernames to their numeric IDs.
func resolveUserIDs(client *gitlab.Client, usernames []string) ([]int, error) {
	ids := make([]int, 0, len(usernames))
	for _, username := range usernames {
		id, err := ResolveUserID(client, username)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// CreateIssueInput describes an issue to create.
type CreateIssueInput struct {
	ProjectPath  string
	Title        string
	Description  string
	Assignees    []string
	Labels       []string
	MilestoneID  int
	Confidential bool
	DueDate      string // YYYY-MM-DD
}

// CreateIssue opens a new issue.
func CreateIssue(client *gitlab.Client, in CreateIssueInput) (*gitlab.Issue, error) {
	opt := &gitlab.CreateIssueOptions{
		Title: gitlab.Ptr(in.Title),
	}
	if in.Description != "" {
		opt.Description = gitlab.Ptr(in.Description)
	}
	if in.Confidential {
		opt.Confidential = gitlab.Ptr(in.Confidential)
	}
	if in.MilestoneID > 0 {
		opt.MilestoneID = gitlab.Ptr(in.MilestoneID)
	}
	if len(in.Labels) > 0 {
		labels := gitlab.LabelOptions(in.Labels)
		opt.Labels = &labels
	}
	if in.DueDate != "" {
		t, err := gitlab.ParseISOTime(in.DueDate)
		if err != nil {
			return nil, fmt.Errorf("잘못된 마감일입니다 (%s): %w", in.DueDate, err)
		}
		opt.DueDate = &t
	}
	if len(in.Assignees) > 0 {
		ids, err := resolveUserIDs(client, in.Assignees)
		if err != nil {
			return nil, err
		}
		opt.AssigneeIDs = &ids
	}

	issue, _, err := client.Issues.CreateIssue(in.ProjectPath, opt)
	if err != nil {
		return nil, fmt.Errorf("이슈를 생성할 수 없습니다 (%s): %w", in.ProjectPath, err)
	}
	return issue, nil
}

// UpdateIssueInput describes fields to change on an existing issue. Only
// non-nil fields are sent to GitLab; nil fields leave the existing value
// untouched.
type UpdateIssueInput struct {
	Title        *string
	Description  *string
	Assignees    *[]string
	AddLabels    []string
	RemoveLabels []string
	MilestoneID  *int
	Confidential *bool
	DueDate      *string // YYYY-MM-DD
}

// UpdateIssue updates the issue identified by iid.
func UpdateIssue(client *gitlab.Client, projectPath string, iid int, in UpdateIssueInput) (*gitlab.Issue, error) {
	opt := &gitlab.UpdateIssueOptions{}

	if in.Title != nil {
		opt.Title = gitlab.Ptr(*in.Title)
	}
	if in.Description != nil {
		opt.Description = gitlab.Ptr(*in.Description)
	}
	if in.Confidential != nil {
		opt.Confidential = gitlab.Ptr(*in.Confidential)
	}
	if in.MilestoneID != nil {
		opt.MilestoneID = gitlab.Ptr(*in.MilestoneID)
	}
	if len(in.AddLabels) > 0 {
		labels := gitlab.LabelOptions(in.AddLabels)
		opt.AddLabels = &labels
	}
	if len(in.RemoveLabels) > 0 {
		labels := gitlab.LabelOptions(in.RemoveLabels)
		opt.RemoveLabels = &labels
	}
	if in.DueDate != nil {
		t, err := gitlab.ParseISOTime(*in.DueDate)
		if err != nil {
			return nil, fmt.Errorf("잘못된 마감일입니다 (%s): %w", *in.DueDate, err)
		}
		opt.DueDate = &t
	}
	if in.Assignees != nil {
		ids, err := resolveUserIDs(client, *in.Assignees)
		if err != nil {
			return nil, err
		}
		opt.AssigneeIDs = &ids
	}

	issue, _, err := client.Issues.UpdateIssue(projectPath, iid, opt)
	if err != nil {
		return nil, fmt.Errorf("이슈를 수정할 수 없습니다 (%s #%d): %w", projectPath, iid, err)
	}
	return issue, nil
}

// CloseIssue transitions the issue to the closed state.
func CloseIssue(client *gitlab.Client, projectPath string, iid int) (*gitlab.Issue, error) {
	opt := &gitlab.UpdateIssueOptions{StateEvent: gitlab.Ptr("close")}

	issue, _, err := client.Issues.UpdateIssue(projectPath, iid, opt)
	if err != nil {
		return nil, fmt.Errorf("이슈를 닫을 수 없습니다 (%s #%d): %w", projectPath, iid, err)
	}
	return issue, nil
}

// ReopenIssue transitions the issue back to the opened state.
func ReopenIssue(client *gitlab.Client, projectPath string, iid int) (*gitlab.Issue, error) {
	opt := &gitlab.UpdateIssueOptions{StateEvent: gitlab.Ptr("reopen")}

	issue, _, err := client.Issues.UpdateIssue(projectPath, iid, opt)
	if err != nil {
		return nil, fmt.Errorf("이슈를 재오픈할 수 없습니다 (%s #%d): %w", projectPath, iid, err)
	}
	return issue, nil
}
