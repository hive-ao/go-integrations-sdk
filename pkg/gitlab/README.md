# pkg/gitlab

GitLab API 클라이언트(멤버·이벤트·프로젝트 조회) + 웹훅 이벤트 타입(Push/MR/Pipeline/Note/Issue).

## 사용

```go
import "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/gitlab"

client := gitlab.New(host, token)
events, err := client.FetchUserEvents(userID, "2026-07-01", "2026-07-09", 1)
```

웹훅 수신·서명 검증 로직은 이 패키지에 포함하지 않는다 — `Project`/`PushEvent`/`MergeRequestEvent` 등 페이로드 타입만 제공하며, 수신 핸들러는 각 서비스에서 구현한다.
