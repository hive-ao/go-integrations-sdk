# pkg/youtube

YouTube Data API v3 + YouTube Analytics API v2 클라이언트(`google.golang.org/api`, `pkg/ga4`와 같은 v0.250.0). 채널 소유자의 **OAuth 사용자 동의** 토큰으로 조회·업로드·수정·재생목록·댓글 답글·자막·통계를 다룬다. 삭제 호출은 없다. 생성 클라이언트 타입은 밖으로 내지 않는다.

```go
import "github.com/hive-ao/go-integrations-sdk/pkg/youtube"

cfg, err := youtube.OAuthConfig(clientSecretJSON, "http://127.0.0.1:52341") // 데스크톱 앱 OAuth 클라이언트의 client_secret.json
url := youtube.AuthURL(cfg, state)             // 브라우저로 열 동의 URL (offline + consent)
tok, err := youtube.Exchange(ctx, cfg, code)   // 루프백으로 받은 code → 토큰
store.Save(ctx, tok)                           // TokenStore 구현은 호출자(CLI)가 만든다

c, err := youtube.NewClient(ctx, youtube.Options{OAuth: cfg, Store: store}) // 토큰이 없으면 ErrNoToken
ch, err := c.GetChannel(ctx, "")               // 비면 내 채널
v, err := c.UploadVideo(ctx, youtube.UploadInput{Media: f, Title: "제목"}) // 기본 private
rep, err := c.RunReport(ctx, youtube.ReportOptions{Metrics: []string{"views", "estimatedMinutesWatched"}, Dimensions: []string{"day"}})
```

| 영역 | 함수 | 쿼터(Data API 기본 하루 10,000) |
|---|---|---|
| 채널 | `GetChannel(id)` | 1 |
| 영상 | `ListVideos(VideosOptions)` · `GetVideo(id)` | 1 / 페이지 |
| 검색 | `Search(SearchOptions)` | 100 / 페이지(최대 50건) |
| 업로드 | `UploadVideo(UploadInput)` | 약 1,600 |
| 수정 | `UpdateVideo(id, UpdateInput)` · `SetThumbnail(id, image)` | 50 + 1 · 50 |
| 재생목록 | `ListPlaylists` · `GetPlaylist` · `ListPlaylistItems` · `CreatePlaylist` · `UpdatePlaylist` · `AddPlaylistItem` | 1 · 50 |
| 댓글 | `ListComments(video)` · `ReplyToComment(parent, text)` | 1 · 50 |
| 자막 | `ListCaptions(video)` · `UploadCaption(UploadCaptionInput)` | 50 · 400 |
| 통계 | `RunReport(ReportOptions)` | Analytics API 별도 쿼터 |

- **인증**: 스코프는 `youtube.upload`·`youtube`·`youtube.force-ssl`·`yt-analytics.readonly`(`youtube.Scopes`). 서비스 계정은 YouTube 채널에 쓸 수 없어 쓰지 않는다. `TokenStore`(`Load`/`Save`)는 인터페이스이고 파일 구현은 소비자 몫이다. 액세스 토큰이 갱신되면 `Save`가 불린다.
- **업로드**: 기본 공개 상태는 `private`. `public`·`unlisted`는 호출자가 명시해야 한다. `PublishAt`을 주면 private으로 예약된다(public과 함께 주면 오류). 한 청크(`Options.ChunkSize`, 기본 8 MiB)보다 큰 파일은 재개 가능 업로드로 청크 전송하고 `Progress(sent, total)`을 부른다. 한 청크보다 작은 파일은 라이브러리가 요청 한 번(multipart)으로 보내며 `Progress`는 불리지 않는다.
- **수정**: `videos.update`/`playlists.update`는 snippet 전체를 덮어쓰므로 현재 값을 읽어 바뀐 필드만 합쳐 보낸다(`nil` 필드는 유지).
- **목록**: `Limit` 기본 25·최대 200(통계는 기본 100·최대 1000). 목록의 설명은 200자로 자르고 `GetVideo`만 전체를 준다. `ListVideos`는 `PlaylistID`가 비면 내 업로드 재생목록을 쓴다.
- **통계**: 지표·차원·필터·정렬 이름은 Analytics `reports.query` 그대로. `Video`를 주면 `video==ID` 필터가 붙고 다른 `Filters`와 `;`로 합쳐진다. 기간 기본은 오늘까지 28일, 형식은 `YYYY-MM-DD`.
- **오류**: `*youtube.APIError{StatusCode, Reason, Message}`. `youtube.KindOf(err)`가 `auth`(토큰 없음·만료·철회) · `quota` · `not_found` · `invalid_argument` · `forbidden` · `error`로 분류한다.
- 라이브러리 요청에서 `part`는 같은 이름의 쿼리 매개변수를 반복하는 형태(`part=snippet&part=status`)로 나간다.

## 범용 호출 경로

| 시그니처 | 설명 |
|---|---|
| `(*Client).Raw(ctx, api, method, path string, query url.Values, body []byte) (*RawResponse, error)` | 이 클라이언트의 OAuth 인증으로 YouTube REST API를 그대로 호출 |

- `api`는 호스트를 고른다 — `youtube.DataAPI`(경로 `/youtube/v3/…`) · `youtube.AnalyticsAPI`(경로 `/v2/…`). `path`는 호스트 뒤 부분이다(예: `/youtube/v3/channels`, 쿼리는 `query`로).
- `path`는 `/` 하나로 시작해야 하고 `://`·`\`·`//` 시작은 요청 없이 거부한다 — 토큰이 다른 호스트로 새지 않게 한다.
- `DELETE`(대소문자 무시)는 요청 없이 `ErrDeleteNotSupported`. 그 밖의 메서드·경로는 거르지 않는다 — 위험 판정은 호출하는 쪽(CLI) 몫이다. 쿼터를 쓰는 호출은 그대로 쿼터를 쓴다.
- 본문이 있으면 `Content-Type: application/json`. 성공은 `RawResponse{StatusCode, Header, Body}`, 4xx·5xx는 `*APIError`(`KindOf`로 분류).
