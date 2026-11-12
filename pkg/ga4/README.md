# pkg/ga4

**조회 전용** Google Analytics(GA4) 클라이언트. `google.golang.org/api`의 `analyticsdata/v1beta`·`analyticsadmin/v1beta` 생성 클라이언트를 감싸며, 생성 타입은 밖으로 내지 않는다. 스코프는 `analytics.readonly`.

```go
import "github.com/hive-ao/go-integrations-sdk/pkg/ga4"

c, err := ga4.NewClient(ctx, ga4.Options{CredentialsFile: "/path/key.json"}) // 비우면 ADC

sums, err := c.AccountSummaries(ctx)
prop, err := c.GetProperty(ctx, "123456789")
meta, err := c.GetMetadata(ctx, "123456789", ga4.MetadataOptions{Query: "session", Kind: ga4.KindMetric})
rep, err := c.RunReport(ctx, "123456789", ga4.ReportOptions{
    Metrics:    []string{"sessions"},
    Dimensions: []string{"country"},
    Filters:    []ga4.Filter{{Dimension: "country", Op: ga4.OpEquals, Value: "KR"}},
    OrderBy:    []ga4.OrderBy{{Field: "sessions", Desc: true}},
})
```

| 함수 | 설명 |
|---|---|
| `NewClient(ctx, Options)` | `CredentialsFile`(서비스 계정 JSON 키 경로), 비면 Application Default Credentials |
| `AccountSummaries(ctx)` | 계정·속성 목록(전 페이지) |
| `GetProperty(ctx, property)` | 시간대·통화·생성일 |
| `GetMetadata(ctx, property, MetadataOptions)` | 차원·측정항목 목록. 필터(`Query`·`Kind`)가 없으면 API 이름만 돌려준다 |
| `RunReport(ctx, property, ReportOptions)` | 코어 보고서. `Limit` 기본 100·최대 1000, 결과에 `RowCount`·`Truncated` |
| `RunRealtimeReport(ctx, property, RealtimeOptions)` | 실시간 보고서. `Minutes` 기본 30 |
| `CheckCompatibility(ctx, property, metrics, dimensions)` | 차원·측정항목 조합 가능 여부 |

- `property`는 `123456789` 또는 `properties/123456789`.
- 날짜는 GA 문법 그대로(`today`·`yesterday`·`7daysAgo`·`2026-10-01`), 기본 `7daysAgo`~`today`.
- 필터는 차원 문자열 필터(`equals`·`contains`·`begins_with`)이며 여러 개는 AND다. OR·NOT·숫자 필터는 지원하지 않는다.
- API 오류는 `*ga4.APIError`(`StatusCode`, `Message`)로 돌려준다.
- 서비스 계정은 GA4 속성(또는 계정)에 「뷰어」로 추가돼 있어야 하고, 프로젝트에서 Analytics Data API·Analytics Admin API가 켜져 있어야 한다.

## 범용 호출 경로

| 시그니처 | 설명 |
|---|---|
| `(*Client).Raw(ctx, api, method, path string, query url.Values, body []byte) (*RawResponse, error)` | 이 클라이언트의 인증으로 GA4 REST API를 그대로 호출 |

- `api`는 호스트를 고른다 — `ga4.DataAPI`(analyticsdata) · `ga4.AdminAPI`(analyticsadmin). `path`는 호스트 뒤 부분이다(예: `/v1beta/properties/123:runReport`).
- `path`는 `/` 하나로 시작해야 하고 `://`·`\`·`//` 시작은 요청 없이 거부한다 — 인증 정보가 다른 호스트로 새지 않게 한다.
- `DELETE`(대소문자 무시)는 요청 없이 `ErrDeleteNotSupported`. 그 밖의 메서드·경로는 거르지 않는다 — 위험 판정은 호출하는 쪽(CLI) 몫이다. 단 토큰 스코프는 계속 `analytics.readonly`라 쓰기는 서버가 거부한다.
- 본문이 있으면 `Content-Type: application/json`. 성공은 `RawResponse{StatusCode, Header, Body}`, 4xx·5xx는 `*APIError`.
