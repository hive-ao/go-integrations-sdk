// @author Seok Kyun. Choi.
// @since 2026-07-11
package gitlab

import (
	"fmt"
	"net/http"

	"github.com/xanzy/go-gitlab"
)

// BranchExists reports whether branch exists in the project identified by
// projectID. A 404 response is treated as "does not exist" (false, nil),
// not an error.
func BranchExists(client *gitlab.Client, projectID int, branch string) (bool, error) {
	_, resp, err := client.Branches.GetBranch(projectID, branch)
	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("브랜치를 조회할 수 없습니다 (project %d, branch %s): %w", projectID, branch, err)
	}
	return true, nil
}
