// @author Seok Kyun. Choi.
// @since 2026-07-26
package gitlab

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// TimeTrackingEntity selects which resource a time-tracking call applies
// to — GitLab tracks time on issues and merge requests identically, but
// xanzy/go-gitlab exposes them as separate service methods.
type TimeTrackingEntity string

const (
	TimeTrackingIssue        TimeTrackingEntity = "issue"
	TimeTrackingMergeRequest TimeTrackingEntity = "merge_request"
)

// SetTimeEstimate sets the time estimate on an issue or merge request.
// duration is a GitLab human-readable duration (e.g. "3h30m").
func SetTimeEstimate(client *gitlab.Client, entity TimeTrackingEntity, projectPath string, iid int, duration string) (*gitlab.TimeStats, error) {
	opt := &gitlab.SetTimeEstimateOptions{Duration: gitlab.Ptr(duration)}

	var (
		stats *gitlab.TimeStats
		err   error
	)
	switch entity {
	case TimeTrackingIssue:
		stats, _, err = client.Issues.SetTimeEstimate(projectPath, iid, opt)
	case TimeTrackingMergeRequest:
		stats, _, err = client.MergeRequests.SetTimeEstimate(projectPath, iid, opt)
	default:
		return nil, fmt.Errorf("알 수 없는 시간 추적 대상입니다: %q", entity)
	}
	if err != nil {
		return nil, fmt.Errorf("시간 추정치를 설정할 수 없습니다 (%s %s #%d): %w", entity, projectPath, iid, err)
	}
	return stats, nil
}

// ResetTimeEstimate clears the time estimate on an issue or merge request.
func ResetTimeEstimate(client *gitlab.Client, entity TimeTrackingEntity, projectPath string, iid int) (*gitlab.TimeStats, error) {
	var (
		stats *gitlab.TimeStats
		err   error
	)
	switch entity {
	case TimeTrackingIssue:
		stats, _, err = client.Issues.ResetTimeEstimate(projectPath, iid)
	case TimeTrackingMergeRequest:
		stats, _, err = client.MergeRequests.ResetTimeEstimate(projectPath, iid)
	default:
		return nil, fmt.Errorf("알 수 없는 시간 추적 대상입니다: %q", entity)
	}
	if err != nil {
		return nil, fmt.Errorf("시간 추정치를 초기화할 수 없습니다 (%s %s #%d): %w", entity, projectPath, iid, err)
	}
	return stats, nil
}

// AddSpentTime logs spent time on an issue or merge request. duration is a
// GitLab human-readable duration (e.g. "1h30m"); summary is optional.
func AddSpentTime(client *gitlab.Client, entity TimeTrackingEntity, projectPath string, iid int, duration, summary string) (*gitlab.TimeStats, error) {
	opt := &gitlab.AddSpentTimeOptions{Duration: gitlab.Ptr(duration)}
	if summary != "" {
		opt.Summary = gitlab.Ptr(summary)
	}

	var (
		stats *gitlab.TimeStats
		err   error
	)
	switch entity {
	case TimeTrackingIssue:
		stats, _, err = client.Issues.AddSpentTime(projectPath, iid, opt)
	case TimeTrackingMergeRequest:
		stats, _, err = client.MergeRequests.AddSpentTime(projectPath, iid, opt)
	default:
		return nil, fmt.Errorf("알 수 없는 시간 추적 대상입니다: %q", entity)
	}
	if err != nil {
		return nil, fmt.Errorf("소요 시간을 기록할 수 없습니다 (%s %s #%d): %w", entity, projectPath, iid, err)
	}
	return stats, nil
}

// ResetSpentTime clears the logged spent time on an issue or merge request.
func ResetSpentTime(client *gitlab.Client, entity TimeTrackingEntity, projectPath string, iid int) (*gitlab.TimeStats, error) {
	var (
		stats *gitlab.TimeStats
		err   error
	)
	switch entity {
	case TimeTrackingIssue:
		stats, _, err = client.Issues.ResetSpentTime(projectPath, iid)
	case TimeTrackingMergeRequest:
		stats, _, err = client.MergeRequests.ResetSpentTime(projectPath, iid)
	default:
		return nil, fmt.Errorf("알 수 없는 시간 추적 대상입니다: %q", entity)
	}
	if err != nil {
		return nil, fmt.Errorf("소요 시간을 초기화할 수 없습니다 (%s %s #%d): %w", entity, projectPath, iid, err)
	}
	return stats, nil
}

// GetTimeSpent returns the current time estimate and total spent time for
// an issue or merge request.
func GetTimeSpent(client *gitlab.Client, entity TimeTrackingEntity, projectPath string, iid int) (*gitlab.TimeStats, error) {
	var (
		stats *gitlab.TimeStats
		err   error
	)
	switch entity {
	case TimeTrackingIssue:
		stats, _, err = client.Issues.GetTimeSpent(projectPath, iid)
	case TimeTrackingMergeRequest:
		stats, _, err = client.MergeRequests.GetTimeSpent(projectPath, iid)
	default:
		return nil, fmt.Errorf("알 수 없는 시간 추적 대상입니다: %q", entity)
	}
	if err != nil {
		return nil, fmt.Errorf("소요 시간을 조회할 수 없습니다 (%s %s #%d): %w", entity, projectPath, iid, err)
	}
	return stats, nil
}
