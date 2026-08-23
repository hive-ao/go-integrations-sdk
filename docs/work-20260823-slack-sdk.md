# pkg/slack — Slack 송신·조회 클라이언트 추가

`go-mcp-server`의 `slack-mcp` 기능 1단계. Slack API 클라이언트를 신설한다.

전체 기능 진행 상태는 `go-mcp-server`의 `docs/features/slack-mcp.md`가 소유한다.

## 배경

- `navi`(`github.com/syakuis/my-agent`)의 `services/messenger-relay/internal/messenger/slack.go`를 **기능·구조 참고용으로만** 본다. 어떤 기능이 필요한지만 참고하고 **코드도 라이브러리 버전도 그대로 물려받지 않는다.**
- navi는 수신(Socket Mode)까지 하는 relay다. 이 패키지는 **송신·조회만** 담당한다.
- Telegram은 구현하지 않는다 (2026-08-23 사용자 결정, 근거는 기능 문서 Notes).

## 전제

- **수신 기능은 만들지 않는다.** Socket Mode·이벤트 핸들러 관련 코드를 넣지 않는다. 수신은 daemon형 서비스의 일이다.
- **삭제 함수는 만들지 않는다** (이 저장소 고유 지침, `CLAUDE.md`). `chat.delete` 제외.
- **봇 토큰(`xoxb-`)만 받는다.** 앱 토큰(`xapp-`)은 Socket Mode 전용이라 받지 않는다.
- `pkg/*`는 각각 독립 `go.mod`이므로 slack-go 의존성이 다른 패키지로 새지 않는다.

## 라이브러리 선정

**`github.com/slack-go/slack` v0.29.0**을 쓴다. 직접 구현하지 않는다.

- Slack 공식 Go SDK는 존재하지 않는다. 이게 사실상 표준이고 활발히 유지된다(`nlopes/slack`은 이 저장소로 이관된 뒤 deprecated).
- `pkg/github`(go-github)·`pkg/gitlab`(go-gitlab)이 서드파티 래퍼를 쓰는 것과 같은 방식이다.

🔴 **버전 주의:** 메이저 버전이 아직 없다(v0.x). 마이너 릴리스에 하위 호환이 깨지는 변경이 들어올 수 있다고 저장소가 명시한다 → `go.mod`에 정확한 버전을 고정하고 올릴 때 변경 로그를 확인한다. **navi는 v0.15.0에 머물러 있어 현행과 14 마이너 차이가 난다 — navi 코드의 호출 시그니처를 그대로 믿지 않는다.**

## 범위 — 추가할 공개 심볼

| 추가할 함수/타입 | 시그니처 | 대응 Slack API | 용도 |
|---|---|---|---|
| `Client` / `NewClient` | `(botToken string, timeoutSeconds int) *Client` | `slack.New` | 봇 토큰만 받는다 |
| `(*Client) ListChannels` | `(types []string) ([]Channel, error)` | `conversations.list` | 채널 목록 |
| `(*Client) GetChannel` | `(id string) (*Channel, error)` | `conversations.info` | 채널 상세 |
| `(*Client) ListChannelMembers` | `(id string) ([]string, error)` | `conversations.members` | 멤버 ID 목록 |
| `(*Client) ListMessages` | `(channelID string, limit int) ([]Message, error)` | `conversations.history` | 채널 최근 메시지 |
| `(*Client) ListThreadReplies` | `(channelID, threadTS string) ([]Message, error)` | `conversations.replies` | 스레드 답글 |
| `(*Client) PostMessage` | `(channelID, text string, code bool) (string, error)` | `chat.postMessage` | 반환값은 메시지 `ts` |
| `(*Client) PostReply` | `(channelID, threadTS, text string, code bool) (string, error)` | `chat.postMessage` + `thread_ts` | 스레드 답글 |
| `(*Client) UpdateMessage` | `(channelID, ts, text string) error` | `chat.update` | 메시지 수정 |
| `(*Client) PostDM` | `(userID, text string, code bool) (string, error)` | `conversations.open` + `chat.postMessage` | DM 전송 |
| `(*Client) ListUsers` | `() ([]User, error)` | `users.list` | 사용자 목록 |
| `(*Client) GetUser` | `(id string) (*User, error)` | `users.info` | 사용자 상세 |
| `APIError` | `{Op string; Err error}` + `Error()` | — | `pkg/grafana`의 `APIError`와 같은 역할 |

반환 타입(`Channel`/`Message`/`User`)은 JSON 직렬화 가능한 평범한 구조체로 정의한다 — slack-go의 타입을 그대로 노출하지 않는다. **라이브러리 타입을 공개 API에 새게 하면 v0.x 마이너 업그레이드가 우리 소비자(CLI)까지 깨뜨린다.**

- 필요한 스코프: `chat:write`, `channels:read`, `groups:read`, `channels:history`, `groups:history`, `users:read`, `im:write`. README에 명시한다.
- `code bool`이 true면 텍스트를 ```` ``` ```` 블록으로 감싼다 (navi의 `SendCode` 동작).

## 파일 구성

`pkg/grafana` 구성을 따른다.

```
pkg/slack/
├── go.mod
├── doc.go        패키지 주석 (저자 블록 없음)
├── client.go     Client, NewClient
├── error.go      APIError
├── channel.go    ListChannels, GetChannel, ListChannelMembers
├── message.go    ListMessages, ListThreadReplies, PostMessage, PostReply, UpdateMessage, PostDM
├── user.go       ListUsers, GetUser
└── README.md
```

## 작업 순서

- [x] `pkg/slack` 모듈 생성 + `go.work`에 추가 + `slack-go/slack` v0.29.0 의존성(정확한 버전 고정)
- [x] `client.go` / `error.go` / `doc.go`
- [x] `channel.go` / `message.go` / `user.go`
- [x] `README.md` — 필요한 토큰·스코프, 수신 미지원 이유 명시
- [x] `README.md`(루트)·`docs/design.md`에 패키지 한 줄 추가
- [x] `make build` / `make vet` / `make test` 통과
- [ ] 실제 봇 토큰으로 송신·조회 검증 (봇 토큰이 없어 미검증 — `go-slack-cli` 단계 이후 진행)

## 주의

- 저자 블록(`// @author Seok Kyun. Choi.` / `// @since 2026-08-23`)은 `doc.go`를 제외한 모든 `.go` 파일에 넣는다.
- 토큰을 로그·에러 메시지에 넣지 않는다. slack-go 에러를 그대로 감쌀 때 요청 본문이 섞이지 않는지 확인한다.
- `ListChannels`·`ListUsers`는 커서 페이지네이션이다. 전체를 다 돌려 합칠지 첫 페이지만 낼지 정하고 README에 적는다 — 워크스페이스가 크면 응답이 폭증한다.
