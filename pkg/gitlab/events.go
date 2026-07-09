// @author Seok Kyun. Choi.
// @since 2026-07-09
package gitlab

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// FetchUserEvents returns one page of contribution events for a GitLab user
// filtered by date range. after and before are YYYY-MM-DD strings. page is
// 1-based. Returns an empty slice when there are no more events.
func FetchUserEvents(client *gitlab.Client, userID int64, after, before string, page, perPage int) ([]*gitlab.ContributionEvent, error) {
	opt := &gitlab.ListContributionEventsOptions{
		ListOptions: gitlab.ListOptions{Page: page, PerPage: perPage},
	}
	if after != "" {
		t, err := gitlab.ParseISOTime(after)
		if err != nil {
			return nil, fmt.Errorf("invalid after date %q: %w", after, err)
		}
		opt.After = &t
	}
	if before != "" {
		t, err := gitlab.ParseISOTime(before)
		if err != nil {
			return nil, fmt.Errorf("invalid before date %q: %w", before, err)
		}
		opt.Before = &t
	}

	events, _, err := client.Users.ListUserContributionEvents(int(userID), opt)
	if err != nil {
		return nil, fmt.Errorf("사용자 이벤트를 조회할 수 없습니다 (user %d): %w", userID, err)
	}
	return events, nil
}
