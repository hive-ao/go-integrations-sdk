// @author Seok Kyun. Choi.
// @since 2026-07-26
package gitlab

import (
	"errors"
	"net/http"

	"github.com/xanzy/go-gitlab"
)

// ExplainAPIError returns actionable guidance for a GitLab API 401/403
// error — which token scope is needed and where to get one — or "" for
// any other error (including nil), so callers can append the result
// without a type check. Centralized here (rather than in each consumer)
// so every consumer of this SDK surfaces the same guidance without having
// to duplicate GitLab's scope semantics.
func ExplainAPIError(err error) string {
	var errResp *gitlab.ErrorResponse
	if !errors.As(err, &errResp) || errResp.Response == nil {
		return ""
	}

	switch errResp.Response.StatusCode {
	case http.StatusUnauthorized:
		return "토큰이 없거나 유효하지 않습니다. GitLab 웹 UI(프로필 > Access Tokens)에서 새로 발급하세요. 조회만 한다면 read_api, 생성·수정 등 쓰기 기능도 쓴다면 api 스코프가 필요합니다."
	case http.StatusForbidden:
		return "권한이 부족합니다. read_api 스코프로 쓰기 작업을 시도했거나 토큰의 프로젝트 내 역할이 부족할 수 있습니다. 쓰기 기능에는 api 스코프가 필요합니다."
	}
	return ""
}
