// @author Seok Kyun. Choi.
// @since 2026-07-09
package gitlab

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// ResolveUserID looks up a GitLab user by exact username and returns its
// numeric ID, which several APIs (assignee, reviewer) require instead of
// the username. This does not cache results — callers that resolve the
// same username repeatedly should cache it themselves.
func ResolveUserID(client *gitlab.Client, username string) (int, error) {
	users, _, err := client.Users.ListUsers(&gitlab.ListUsersOptions{Username: gitlab.Ptr(username)})
	if err != nil {
		return 0, fmt.Errorf("사용자를 조회할 수 없습니다 (%s): %w", username, err)
	}
	if len(users) == 0 {
		return 0, fmt.Errorf("사용자를 찾을 수 없습니다: %s", username)
	}
	return users[0].ID, nil
}

// FindUserByEmail searches GitLab users by email and returns the matching
// user. Returns nil if no match is found. GitLab may withhold the email
// field for privacy on some accounts — in that case, a single search result
// is returned as a best-effort match.
func FindUserByEmail(client *gitlab.Client, email string) (*gitlab.User, error) {
	users, _, err := client.Users.ListUsers(&gitlab.ListUsersOptions{Search: gitlab.Ptr(email)})
	if err != nil {
		return nil, fmt.Errorf("사용자를 조회할 수 없습니다 (%s): %w", email, err)
	}

	for _, u := range users {
		if u.Email == email {
			return u, nil
		}
	}
	if len(users) == 1 {
		return users[0], nil
	}
	return nil, nil
}
