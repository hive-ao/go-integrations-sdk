# pkg/slack

Slack 메시지 송신·조회 클라이언트(채널·스레드·사용자 조회 + 송신). [`slack-go/slack`](https://github.com/slack-go/slack) v0.29.0 기반. Socket Mode(수신)와 메시지 삭제는 이 패키지에 없다.

```go
import "github.com/hive-ao/go-integrations-sdk/pkg/slack"

client := slack.NewClient(botToken, 10) // xoxb-... 봇 토큰만 받는다

channels, err := client.ListChannels(nil) // public+private 전체
messages, err := client.ListMessages(channelID, 20)

ts, err := client.PostMessage(channelID, "배포 완료", false)
_, err = client.PostReply(channelID, ts, "세부 로그: ...", true) // 코드블록으로
```

| 함수 | 설명 |
|---|---|
| `NewClient(botToken string, timeoutSeconds int) *Client` | 봇 토큰(`xoxb-`)만 받는다. 앱 토큰(`xapp-`)은 Socket Mode 전용이라 받지 않는다 |
| `ListChannels(types []string) ([]Channel, error)` | 채널 목록. `types` 생략 시 `public_channel`+`private_channel`. 전체 페이지네이션 |
| `GetChannel(id string) (*Channel, error)` | 채널 상세 |
| `ListChannelMembers(id string) ([]string, error)` | 멤버 ID 목록. 전체 페이지네이션 |
| `ListMessages(channelID string, limit int) ([]Message, error)` | 채널 최근 메시지(최신순). `limit` 생략 시 20 |
| `ListMessagesSince(channelID, oldest string) ([]Message, error)` | `oldest`(ts) 이후 메시지 전부를 오름차순으로. `oldest`가 비어 있으면 전체 히스토리(최초 폴링용). 폴링 전용 — 전체 페이지네이션 |
| `ListThreadReplies(channelID, threadTS string) ([]Message, error)` | 스레드 답글. **첫 원소는 스레드의 부모 메시지다**(Slack API 자체의 동작) |
| `ListMessagesPage(channelID string, opts ListMessagesOptions) ([]Message, string, error)` | 한 페이지만, 최신순. `Oldest`·`Latest`(ts, 둘 다 배타)로 기간을 제한하고 `Cursor`로 다음 페이지. 반환 문자열은 다음 커서(마지막 페이지면 빈 값). `Message`의 `ReplyCount`·`LatestReply`로 스레드 부모를 구분한다 |
| `ListThreadRepliesLatest(channelID, threadTS string, opts ListThreadRepliesOptions) (Message, []Message, int, error)` | 부모 + 최근 `Limit`개 답글(0이면 전부, 오름차순) + 전체 답글 수. `Latest`보다 이전 답글만 읽어 거슬러 올라갈 수 있다 |
| `FindChannelByName(name string) (*Channel, error)` | 이름(`#` 허용)이 정확히 일치하는 채널. 없으면 `ErrChannelNotFound`를 감싼 오류. 전체 채널을 조회하므로 ID를 알면 쓰지 않는다 |
| `PostMessage(channelID, text string, code bool) (string, error)` | 메시지 전송. 반환값은 메시지 timestamp(ts). `code`가 true면 코드블록으로 감싼다 |
| `PostReply(channelID, threadTS, text string, code bool) (string, error)` | 스레드 답글 전송 |
| `UpdateMessage(channelID, timestamp, text string) error` | 메시지 수정 |
| `PostDM(userID, text string, code bool) (string, error)` | DM 전송(대화 열기 + 전송을 한 번에) |
| `ListUsers() ([]User, error)` / `GetUser(id string) (*User, error)` | 사용자 목록/단건 조회 |

## 범용 호출 경로

| 시그니처 | 설명 |
|---|---|
| `(*Client).Call(ctx, apiMethod string, params url.Values) (json.RawMessage, error)` | 봇 토큰으로 Slack Web API 메서드를 이름으로 그대로 호출 |

- `apiMethod`는 `conversations.list`처럼 메서드 이름이다. 영문·숫자·`_`·`.`만 허용하고 그 밖(`/`·`://`·`?`)은 요청 없이 거부한다 — 토큰이 다른 호스트로 새지 않게 한다.
- 마지막 마디가 `delete`로 시작하는 메서드(`chat.delete`·`files.delete`·`chat.deleteScheduledMessage` 등)는 요청 없이 `ErrDeleteNotSupported`. 그 밖은 거르지 않는다 — 위험 판정은 호출하는 쪽(CLI) 몫이다. 봇 스코프가 없으면 Slack이 `missing_scope`로 거부한다.
- `params`는 `application/x-www-form-urlencoded` 본문으로 간다. 성공하면 응답 JSON을 그대로 돌려준다.
- `{"ok":false,"error":"…"}`·비200·429는 `*APIError`(`Op`=메서드 이름, `Err`=Slack 오류 코드).

## 필요한 봇 스코프

`chat:write`, `channels:read`, `groups:read`, `channels:history`, `groups:history`, `users:read`, `im:write`

## 범위

이 패키지가 의도적으로 제공하지 않는 것:

- 메시지·채널 삭제, 채널 생성/설정 변경, 리액션, 파일 업로드, 핀 고정 — 전부 제외
- Socket Mode(이벤트 수신) — 앱 토큰이 필요한 상시 연결이라 이 패키지의 조회·송신 성격과 다르다. 수신이 필요해지면 daemon형 서비스로 별도 구현한다
- slack-go의 타입을 공개 API에 그대로 노출하지 않는다 — `Channel`/`Message`/`User`는 이 패키지 고유 타입이다. slack-go는 아직 v0.x라 마이너 업그레이드로 필드가 바뀔 수 있는데, 그 변화가 소비자(CLI)까지 전파되지 않게 한다
