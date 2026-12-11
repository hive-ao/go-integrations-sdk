# pkg/dooray 메신저 채널 메시지 읽기

## 배경

요구(사람 2026-12-11, 결정 376d41ec 「한다」, 그대로): 「…첫 비서 앱은 사람 회사 비서(두레이 업무·두레이 메신저·지메일·구글 챗)로 만들며 빠진 두레이 메신저 읽기를 함께 만든다」

- 원문 `#88c89727`. 이 SDK의 새 태그를 go-mcp-server `#75bbf35e`(dooray-mcp 메신저 읽기 도구)가 받아 쓴다.
- 지금 `pkg/dooray/messenger.go`에는 채널 목록(`ListMessengerChannels`)·보내기(`SendChannelMessage`·`SendDirectMessage`)만 있다.
- 공식 문서 정리본(`docs/dooray-api/dooray-messenger-api-formatted.md`)에 메시지 **조회** 엔드포인트가 없다. 있는 것은 `POST/PUT/DELETE …/channels/{channel-id}/logs`(보내기·수정·삭제)뿐이다.
- 제3자 n8n 노드가 채널 메시지 조회(Message: Get Many)를 지원한다고 적었다 — 문서에 없는 경로일 수 있다: https://frontend-f26.pages.dev/package/n8n-nodes-dooray/dooray/Message:Get%20Many
- 사람에게 미리 말해 둔 것: API가 없다고 확인되면 이 일만 2안(두레이 메신저는 뒤로)으로 내려간다.

## 결정(계획자 판단)

1. **먼저 실측, 그다음 구현.** 문서에 없는 계약이므로 사람 토큰으로 실제 호출해 경로·인자·응답 칸을 확인한 뒤에 함수 모양을 정한다. 첫 후보는 `GET /messenger/v1/channels/{channel-id}/logs`(보내기와 같은 자원의 GET). 404·405면 n8n 노드 소스가 쓰는 경로를 찾아 한 번 더 시도한다.
2. **API가 없으면** 호출(경로·상태 코드·응답 본문 요지)을 할일 메모에 적고 할일을 abort한다. 코드는 커밋하지 않는다.
3. **키**: 하이브 키 `ME_DOORAY_TOKEN`을 `hivectl key run`으로 넣는다(예: `hivectl key run -- sh -c 'go run ./cmd/probe'` 꼴, 프로그램이 `$ME_DOORAY_TOKEN`을 읽는다). curl로 두레이를 직접 부르지 않는다. 확인용 프로그램은 커밋하지 않는다(스크래치패드에 둔다).
4. **함수 모양**(실측 뒤 확정, 이름은 기존 꼴을 따른다): `ListChannelMessages(channelID string, opts ListChannelMessagesOptions) ([]MessengerMessage, error)`. 옵션은 API가 주는 것만 — 시각 기준(이후)·개수·커서. `MessengerMessage`에는 id·보낸 사람 organizationMemberId·본문·보낸 시각, 응답에 있으면 멘션 대상·스레드 id를 담는다. 「나를 언급」·DM 구분은 응답 칸으로 가를 수 있을 때만 더한다 — DM 구분은 채널 `Type`(`direct`)으로 이미 된다.
5. id가 숫자로 오면 기존 `flexID`를 쓴다.
6. 삭제 계열은 만들지 않는다(저장소 지침).

## 실측 결과(계획자, 2026-12-11 — 실행기 작업자는 key run이 막혀 메인에서 쟀다)

- `GET /messenger/v1/channels/{channel-id}/logs` → 200, `header.resultCode` 0. direct 채널에서 잼.
- 응답: 최상위 `hasMore`(bool) · `result[]` — `id`(string) · `seq`(number, 채널 안 순번) · `sender.type`(string) · `sender.member.organizationMemberId`(string) · `sentAt`(string, `YYYY-MM-DDThh:mm:ss+hh:mm`) · `text`(string) · `type`(예 `NORMAL`) · `flags`(예 `NORMAL`).
- 순서: 최신부터(seq 내림차순). 인자 없으면 50건, `size`로 개수를 정한다(200까지 확인).
- 페이지 넘김 인자는 찾지 못했다 — `page`·`beforeSeq`·`before`·`lastSeq`·`fromSeq`·`seq`·`afterSeq`·`from`·`order`를 줘도 결과가 같았다(무시됨). 그래서 「어떤 시각·seq 이후」는 클라이언트가 최신 `size`건에서 거른다.
- 멘션 대상 칸은 응답에 없다 — 「나를 언급」은 만들지 않는다. DM 구분은 채널 `Type`(`direct`)으로 된다.

이 결과로 결정 4를 좁힌다: `ListChannelMessages(channelID string, size int) (messages []MessengerMessage, hasMore bool, err error)`(size ≤ 0이면 인자를 보내지 않아 기본 50) — 이름·반환 꼴은 기존 함수에 맞춰 작업자가 다듬어도 된다. 시각·seq 거르기는 호출자 몫이고 doc comment에 「최신 size건만, 이전 페이지 인자 없음」을 적는다.

## 소유 파일

`pkg/dooray/messenger.go` · `pkg/dooray/messenger_test.go`(새로) · `pkg/dooray/README.md` 메신저 절 · `CHANGELOG.md` · `changelog/20261211.md` · `docs/dooray-api/dooray-messenger-api-formatted.md`(실측한 조회 엔드포인트를 「문서 외, 실측」 표시로 한 절 더함)

## 브랜치

`feat/dooray-messenger-read` — `github/main` 위에 계획자가 만든다. 작업자는 이 브랜치에 커밋하고 push한다. PR·ff 머지·`pkg/dooray/v0.11.0` 태그는 계획자가 한다(사람이 끝 카드에서 「버전·릴리스 포함」을 허락했다).

## 완료 기준

- 실측 결과(경로·쿼리 인자 이름·응답 칸 이름, 값은 적지 않는다)가 할일 메모에 있다.
- `pkg/dooray`에서 `go build ./...`·`go vet ./...`·`go test ./...` 통과(CI가 꺼져 있어 로컬 기준), 실 두레이 호출 없는 `httptest` 시험(`member_test.go` 꼴): 요청 경로·쿼리 인자가 옵션대로 실리고, 응답 칸이 `MessengerMessage`에 채워진다. 기존 시험도 그대로 통과.
- README·CHANGELOG가 코드와 같은 커밋에 있다.

## 태그 전 보강 — `ListChannelMessagesSince` 잘림 표시

- 지금: `ListChannelMessagesSince(channelID, since, limit) ([]MessengerMessage, error)`는 `limit`에 닿아 잘려도 표시가 없다. 「정확히 limit건이면 잘렸을 수도 있다」는 doc comment뿐이라 호출자가 가를 수 없다(정확히 limit건이 전부인 경우와 같아 보인다).
- 태그(`pkg/dooray/v0.11.0`)를 낸 뒤 반환을 바꾸면 공개 API가 깨지므로 태그 전에 고친다(논의 세션 50534683 지적, 계획자 채택).
- 결정: 반환을 `(MessengerMessagePage, error)`로 바꾼다 — `Messages`는 지금처럼 오래된 것부터, `HasMore`는 「since 이후 메시지가 limit건 밖에 더 있다」. `ListChannelMessages`와 같은 타입이라 새 타입을 만들지 않는다. `HasMore`의 뜻이 두 함수에서 다르므로 doc comment에 각각 적는다.
- 완료 기준: since 이후가 정확히 limit건이면 `HasMore=false`, limit+1건 이상이면 `true`, 그보다 적으면 `false` — `httptest` 시험으로 가른다. 기존 시험 그대로 통과. README·changelog 갱신.

## 진행 상태

- [x] 사람: 로컬 `main` 정리(결정 답 「한다」 12-11) → 계획자가 브랜치를 자르고 이 문서를 커밋
- [x] 실측·구현·시험 커밋(작업자) — `#88c89727` 551d5bf. 페이지 인자는 작업자가 `BeforeID`·`AfterID`로 찾아 `ListChannelMessages(channelID, opts) (MessengerMessagePage, error)`로 냈다
- [ ] `ListChannelMessagesSince` 잘림 표시(작업자) — 아래 「태그 전 보강」
- [ ] PR → ff 머지 → `pkg/dooray/v0.11.0` 태그 → `#75bbf35e` 스레드에 태그 이름 전달(계획자)
