# pkg/dooray

Dooray API 클라이언트. 업무(post/task)·메신저·멤버·프로젝트·태그·위키·어드민(조직/멤버) API를 감싼다.

## 사용

```go
import "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray"

client := dooray.New(host, token)
posts, total, err := client.ListPosts(projectID, dooray.ListPostsOptions{})
```

- `Client`: 일반 API 토큰으로 인증하는 기본 클라이언트.
- `AdminClient` (`NewAdmin`): Admin API 전용 토큰으로 인증하는 별도 클라이언트 (조직 전체 멤버·조직 목록 조회).
- `Client.SetSendPacing(batchSize, delay)`: 메신저 채널 대량 발송 시 속도 제한. 기본은 비활성화.

같은 엔드포인트를 CLI용 경량 타입(`Post`/`PostSummary`/`PostDetail`)과 수집기용 구조화 타입(`Task`)으로 각각 파싱하는 메서드 쌍이 있다 (`GetPost`/`FetchTaskDetail`, `ListPosts`/`FetchTasks` 등) — 용도에 맞는 쪽을 쓰면 된다.
