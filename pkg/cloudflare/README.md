# pkg/cloudflare

Cloudflare 조회 클라이언트 + 위험하지 않은 생성 하나(DNS 레코드 **추가**). 공식 `github.com/cloudflare/cloudflare-go/v4`(v4.6.0)의 클라이언트·인증·재시도를 쓰고, 라이브러리 타입은 밖으로 내지 않는다. 수정·삭제 호출은 없다.

```go
import "github.com/hive-ao/go-integrations-sdk/pkg/cloudflare"

c, err := cloudflare.New(cloudflare.Options{APIToken: token, AccountID: "선택"})

zones, err := c.ListZones(ctx, cloudflare.ZonesOptions{Name: "example.com"})
zone, err := c.GetZone(ctx, "example.com") // 존 ID(32자 hex) 또는 도메인 이름
recs, err := c.ListDNSRecords(ctx, "example.com", cloudflare.DNSRecordsOptions{Type: "A", Name: "www"})
rec, err := c.CreateDNSRecord(ctx, "example.com", cloudflare.CreateDNSRecordInput{Type: "CNAME", Name: "app", Content: "target.example.net"})
workers, err := c.ListWorkers(ctx)
projects, err := c.ListPagesProjects(ctx)
deploys, err := c.ListPagesDeployments(ctx, "my-site", 10)
```

| 함수 | API | 설명 |
|---|---|---|
| `New(Options)` | — | `APIToken` 필수. `AccountID`는 선택 — 비면 토큰이 보는 계정이 정확히 하나일 때 그 계정을 쓰고, 아니면 오류 |
| `ListZones` | `GET zones` | `Name` 필터. `Limit` 기본 50·최대 500 |
| `GetZone` | `GET zones/{id}` | 상태·네임서버·플랜. ID 또는 도메인 이름 |
| `ListDNSRecords` | `GET zones/{id}/dns_records` | `Type`·`Name` 필터. `Name`은 `www`·`@`·전체 이름 모두 받는다 |
| `CreateDNSRecord` | `POST zones/{id}/dns_records` | 같은 타입·이름이 있으면 만들지 않고 `ErrDNSRecordExists`. TTL 0은 자동(1) |
| `ListWorkers` | `GET accounts/{id}/workers/scripts` | 스크립트 이름·생성/수정 시각 |
| `ListPagesProjects` | `GET accounts/{id}/pages/projects` | 이름·도메인·프로덕션 브랜치·최근 배포 상태 |
| `ListPagesDeployments` | `GET accounts/{id}/pages/projects/{name}/deployments` | 최근 배포 상태·브랜치·커밋. 최신순 |

- 토큰 권한(최소): Zone › Zone Read, Zone › DNS Read(추가하려면 DNS Edit), Workers Scripts Read, Cloudflare Pages Read.
- API 오류는 `*cloudflare.APIError`(`StatusCode`, `Message`, `IsAuth()`)로 돌려준다.
- 요청·응답은 응답 래퍼(`result`·`result_info`)를 직접 파싱한다 — 생성 클라이언트의 Pages 목록 타입이 맞지 않아 `client.Get/Post`만 쓴다.

## 범용 호출 경로 (raw.go)

| 시그니처 | 설명 |
|---|---|
| `(*Client).Raw(ctx, method, path string, query url.Values, body []byte) (*RawResponse, error)` | 클라이언트의 host·인증으로 REST 엔드포인트를 그대로 호출 |

- `path`는 API 루트(`/client/v4`) 뒤 부분이다(예: `/zones/<id>/settings`). 앞에 `/`가 없거나 `://`가 있으면 요청 없이 거부한다 — 인증 정보가 다른 호스트로 새지 않게 한다.
- `DELETE`(대소문자 무시)는 요청 없이 `ErrDeleteNotSupported`. 그 밖의 메서드·경로는 거르지 않는다 — 위험 판정은 호출하는 쪽(CLI) 몫이다.
- 경로의 `?query`는 `query`와 합쳐진다.
- 본문은 `application/json`으로 보낸다. `Body`는 Cloudflare의 `result` 봉투를 포함한 응답 전체다. 4xx·5xx는 `*APIError`.
- 성공은 `RawResponse{StatusCode, Header, Body}`.
