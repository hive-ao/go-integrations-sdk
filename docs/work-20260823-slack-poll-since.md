# 작업 계획 — pkg/slack에 폴링용 since 조회 추가 (2026-08-23)

## 배경

`go-mcp-server`에 `slack-poll-mcp`(신설 예정, `go-mcp-server`의
`docs/work-slack-poll-mcp-20260823.md` 참고)를 만들어 Slack 채널 메시지를
주기적으로 폴링한다. 로컬 실행 환경이라 웹훅을 받을 수 없고, Socket
Mode(navi가 이미 쓰는 방식)는 상시 WebSocket 연결이 필요해 `pkg/eventmcp`가
전제하는 "고정 interval로 List* 호출" 모양과 다르다 — 기존
`github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp`와 동일한 폴링 모양을
그대로 재사용하기로 했다(사용자 확인, 2026-08-23).

기반 라이브러리(`slack-go/slack@v0.29.0`) 확인 결과, `conversations.history`를
감싸는 `GetConversationHistoryParameters`에 이미 서버 사이드 시간 필터가
있다:

```go
// slack-go/slack@v0.29.0 conversation.go:951
type GetConversationHistoryParameters struct {
	ChannelID          string
	Cursor             string
	Inclusive          bool
	Latest             string
	Limit              int
	Oldest             string
	IncludeAllMetadata bool
}
```

`Oldest`는 `Inclusive`가 기본값(`false`)이면 **그 timestamp 이후(초과) 메시지만**
반환한다 — GitHub 이슈 목록의 `since`(경계값 포함)와 달리 Slack의 `ts`는
채널 내에서 유일하고 고정 자릿수 십진 문자열이라 사전식 비교가 곧 시간
비교와 같다. 즉 GitHub 폴링처럼 `(시각, 숫자 ID)` 복합 커서를 만들 필요 없이
**마지막으로 본 메시지의 `ts` 문자열 하나**만 커서로 저장하면 충분하다.

이 SDK 래퍼(`pkg/slack/message.go`)만 이 필터를 노출하지 않고 있었다 —
`work-poll-since-filters-20260719.md`(GitLab/GitHub에 동일한 이유로 `since`
필드를 추가한 선례)와 같은 패턴이다.

## 변경 대상

- `pkg/slack/message.go`: 새 함수 `ListMessagesSince(channelID, oldest string) ([]Message, error)` 추가.
  - `oldest`가 빈 문자열이면 채널 전체 히스토리를 처음부터 가져온다(최초
    폴링 시 전체 백필용 — `oldest`를 안 넘기면 `slack.GetConversationHistoryParameters.Oldest`도
    빈 문자열이 되어 Slack API가 자연히 전체 이력을 반환한다).
  - Slack이 최신순으로 반환하므로(`ListMessages`와 동일 정렬), 페이지를
    다 모은 뒤 오름차순으로 뒤집어 반환한다 — 호출자(폴링 서비스)가 마지막
    원소의 `Timestamp`를 다음 커서로 그대로 쓸 수 있게 하기 위해서다.
  - `Cursor`/`ResponseMetaData.NextCursor`로 완전 페이지네이션한다
    (`ListThreadReplies`가 이미 쓰는 패턴과 동일).
  - 기존 `ListMessages(channelID, limit)`는 그대로 둔다 — `go-slack-cli`의
    `message list`(사람이 최근 N개를 보는 용도)는 폴링과 요구사항이 달라
    시그니처를 합치지 않는다.
- `pkg/slack/README.md`: 함수 표에 `ListMessagesSince` 추가.
- `docs/design.md`: "컴포넌트 역할과 현재 상태" 표의 `pkg/slack` 설명에
  폴링용 조회 추가 사실 반영, "비자명한 결정"에 커서를 단일 `ts` 문자열로
  둔 이유 한 줄 추가.

## 검증

- [ ] `go build`/`go vet`/`go test` (pkg/slack)
- [ ] 새 태그 발행 여부는 `go-slack-cli`/`slack-poll-mcp` 구현이 끝나
      실제로 필요해지는 시점에 판단 — 이 작업만으로 태그를 앞당겨 찍지
      않는다(기존 `pkg/slack/v0.1.0` 소비자인 `go-slack-cli`에 영향 없는
      추가 전용 변경이라 급하지 않음)
