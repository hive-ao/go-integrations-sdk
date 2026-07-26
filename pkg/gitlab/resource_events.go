// @author Seok Kyun. Choi.
// @since 2026-07-26
package gitlab

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// ListIssueLabelEvents lists the label add/remove history of an issue.
func ListIssueLabelEvents(client *gitlab.Client, projectPath string, issueIID, page, perPage int) ([]*gitlab.LabelEvent, error) {
	opt := &gitlab.ListLabelEventsOptions{ListOptions: gitlab.ListOptions{Page: page, PerPage: perPage}}

	events, _, err := client.ResourceLabelEvents.ListIssueLabelEvents(projectPath, issueIID, opt)
	if err != nil {
		return nil, fmt.Errorf("이슈 라벨 변경 이력을 조회할 수 없습니다 (%s #%d): %w", projectPath, issueIID, err)
	}
	return events, nil
}

// ListMergeRequestLabelEvents lists the label add/remove history of a
// merge request.
func ListMergeRequestLabelEvents(client *gitlab.Client, projectPath string, mrIID, page, perPage int) ([]*gitlab.LabelEvent, error) {
	opt := &gitlab.ListLabelEventsOptions{ListOptions: gitlab.ListOptions{Page: page, PerPage: perPage}}

	events, _, err := client.ResourceLabelEvents.ListMergeRequestsLabelEvents(projectPath, mrIID, opt)
	if err != nil {
		return nil, fmt.Errorf("MR 라벨 변경 이력을 조회할 수 없습니다 (%s !%d): %w", projectPath, mrIID, err)
	}
	return events, nil
}

// ListIssueStateEvents lists the open/close history of an issue.
func ListIssueStateEvents(client *gitlab.Client, projectPath string, issueIID, page, perPage int) ([]*gitlab.StateEvent, error) {
	opt := &gitlab.ListStateEventsOptions{ListOptions: gitlab.ListOptions{Page: page, PerPage: perPage}}

	events, _, err := client.ResourceStateEvents.ListIssueStateEvents(projectPath, issueIID, opt)
	if err != nil {
		return nil, fmt.Errorf("이슈 상태 변경 이력을 조회할 수 없습니다 (%s #%d): %w", projectPath, issueIID, err)
	}
	return events, nil
}

// ListMergeRequestStateEvents lists the open/close/merge history of a
// merge request.
func ListMergeRequestStateEvents(client *gitlab.Client, projectPath string, mrIID, page, perPage int) ([]*gitlab.StateEvent, error) {
	opt := &gitlab.ListStateEventsOptions{ListOptions: gitlab.ListOptions{Page: page, PerPage: perPage}}

	events, _, err := client.ResourceStateEvents.ListMergeStateEvents(projectPath, mrIID, opt)
	if err != nil {
		return nil, fmt.Errorf("MR 상태 변경 이력을 조회할 수 없습니다 (%s !%d): %w", projectPath, mrIID, err)
	}
	return events, nil
}

// ListIssueMilestoneEvents lists the milestone assignment history of an
// issue.
func ListIssueMilestoneEvents(client *gitlab.Client, projectPath string, issueIID, page, perPage int) ([]*gitlab.MilestoneEvent, error) {
	opt := &gitlab.ListMilestoneEventsOptions{ListOptions: gitlab.ListOptions{Page: page, PerPage: perPage}}

	events, _, err := client.ResourceMilestoneEvents.ListIssueMilestoneEvents(projectPath, issueIID, opt)
	if err != nil {
		return nil, fmt.Errorf("이슈 마일스톤 변경 이력을 조회할 수 없습니다 (%s #%d): %w", projectPath, issueIID, err)
	}
	return events, nil
}

// ListMergeRequestMilestoneEvents lists the milestone assignment history
// of a merge request.
func ListMergeRequestMilestoneEvents(client *gitlab.Client, projectPath string, mrIID, page, perPage int) ([]*gitlab.MilestoneEvent, error) {
	opt := &gitlab.ListMilestoneEventsOptions{ListOptions: gitlab.ListOptions{Page: page, PerPage: perPage}}

	events, _, err := client.ResourceMilestoneEvents.ListMergeMilestoneEvents(projectPath, mrIID, opt)
	if err != nil {
		return nil, fmt.Errorf("MR 마일스톤 변경 이력을 조회할 수 없습니다 (%s !%d): %w", projectPath, mrIID, err)
	}
	return events, nil
}
