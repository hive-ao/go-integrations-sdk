# pkg/gitlab

`github.com/xanzy/go-gitlab`(공식 GitLab API 클라이언트) 위에 얇게 얹은 헬퍼 모음. go-gitlab-cli, go-dooray-hub(agent)가 공통으로 쓰는 프로젝트·그룹·MR·댓글·discussion·파일·브랜치 보호·웹훅·사용자 이벤트 조회를 제공한다.

## 사용

```go
import "github.com/xanzy/go-gitlab"
import sdkgitlab "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/gitlab"

client, err := sdkgitlab.NewClient(host, token, 30)
mrs, resp, err := sdkgitlab.ListMergeRequests(client, sdkgitlab.ListMergeRequestsInput{ProjectPath: "group/project"})
```

- 대부분의 함수는 xanzy/go-gitlab의 타입(`*gitlab.Project`, `*gitlab.MergeRequest`, `*gitlab.Note` 등)을 그대로 반환한다 — 별도 래핑 타입을 만들지 않는다.
- 웹훅 페이로드 파싱은 이 패키지가 아니라 xanzy/go-gitlab이 이미 제공하는 `gitlab.ParseWebhook`/`gitlab.PushEvent`/`gitlab.MergeEvent` 등을 그대로 쓴다.
- `ResolveUserID`/`resolveGroupID`는 캐싱하지 않는다 — 반복 조회가 필요한 소비 프로젝트는 자체적으로 캐시한다.
- 삭제(Delete) 기능은 제공하지 않는다 (`CLAUDE.md` 참고).
