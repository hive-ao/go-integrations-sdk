# pkg/sonarqube

**조회 전용** SonarQube 클라이언트. 자체 설치형(**Server**)과 **Cloud**(`sonarcloud.io`·`sonarqube.us`)를 한 클라이언트로 지원한다. 외부 의존성 없음(표준 라이브러리만 사용). 이슈 상태 변경·프로젝트 생성 같은 쓰기 호출은 없다.

```go
import "github.com/hive-ao/go-integrations-sdk/pkg/sonarqube"

// Server
c, err := sonarqube.New(sonarqube.Options{URL: "http://localhost:9000", Token: token})
// Cloud — 조직 키 필수
c, err := sonarqube.New(sonarqube.Options{URL: "https://sonarcloud.io", Token: token, Organization: "my-org"})

gate, err := c.GetQualityGateStatus(ctx, "my-project", sonarqube.Scope{PullRequest: "42"})
list, err := c.ListIssues(ctx, sonarqube.IssuesOptions{Project: "my-project", NewCode: true, Severities: []string{"HIGH"}})
files, err := c.ListCoverageFiles(ctx, sonarqube.CoverageFilesOptions{Project: "my-project", NewCode: true})
lines, err := c.UncoveredLines(ctx, files[0].Key, sonarqube.LinesOptions{})
rule, err := c.GetRule(ctx, list.Issues[0].Rule)
```

| 함수 | Web API | 설명 |
|---|---|---|
| `New(Options)` | — | `URL`·`Token`·`Type`·`Organization`·`Timeout`. `Type`이 비면 URL 호스트가 `sonarcloud.io`·`sonarqube.us`이면 cloud, 아니면 server. cloud인데 `Organization`이 비면 `ErrOrganizationRequired` |
| `ListProjects` | `api/components/search` | 프로젝트 검색. `Limit` 기본 50·최대 500 |
| `GetQualityGateStatus` | `api/qualitygates/project_status` | 전체 상태 + 실패한(ERROR·WARN) 조건의 지표·기준값·실제값 |
| `ListIssues` | `api/issues/search` | 미해결 이슈. `Limit` 기본 50·최대 500, `Total`·`Truncated` 포함 |
| `GetMeasures` | `api/measures/component` | 지표 값. 지표를 안 주면 `DefaultMetrics`. 새 코드 지표(`new_*`)는 `period.value`에서 읽어 `Value`로 정규화 |
| `ListCoverageFiles` | `api/measures/component_tree` | 미커버 줄 많은 파일 순. `Limit` 기본 20 |
| `UncoveredLines` | `api/sources/lines` | `lineHits == 0`인 줄 번호와 `IsNew`. 소스 본문은 돌려주지 않는다 |
| `GetRule` | `api/rules/show` | 이름·설명(HTML→텍스트)·심각도·고치는 법 |

- 인증은 `Authorization: Bearer <token>` (Server 10.x 이상, Cloud). 토큰 발급: SonarQube 우상단 사용자 › My Account › Security.
- `Organization`은 Cloud에서만 프로젝트 검색·이슈 검색·규칙 조회에 붙는다. Server에서는 무시한다.
- 모든 프로젝트 단위 호출이 `Scope{Branch, PullRequest}`를 받는다. 둘 다 비면 기본 브랜치.
- 심각도 정규화: `Issue.Severity`·`Rule.Severity`는 `impacts[].severity` 중 가장 높은 값(`HIGH`·`MEDIUM`·`LOW`)을 우선하고, 없으면 옛 `severity`(`BLOCKER`·`CRITICAL`·`MAJOR`·`MINOR`·`INFO`)를 그대로 쓴다. 필터 `Severities`는 두 형식을 모두 받아 각각 `impactSeverities`·`severities`로 보낸다.
- 새 코드 기간(`NewCode`)은 `inNewCodePeriod=true`로 요청한다.
- API 오류는 `*sonarqube.APIError`(`StatusCode`, `Message`, `IsAuth()`)로 돌려준다.

## 범용 호출 경로 (raw.go)

| 시그니처 | 설명 |
|---|---|
| `(*Client).Raw(ctx, method, path string, query url.Values, body []byte) (*RawResponse, error)` | 이 클라이언트의 host·인증으로 SonarQube API를 그대로 호출 |

- `path`는 호스트 뒤 부분이다(예: `/api/system/status`). 앞에 `/`가 없거나 `://`가 있으면 요청 없이 거부한다 — 인증 정보가 다른 호스트로 새지 않게 한다.
- `DELETE`(대소문자 무시)는 요청 없이 `ErrDeleteNotSupported`. 그 밖의 메서드·경로는 거르지 않는다 — 위험 판정은 호출하는 쪽(CLI) 몫이다.
- 본문이 있으면 `Content-Type: application/x-www-form-urlencoded`로 보낸다. `Accept: application/json`을 붙인다. Cloud의 `organization` 파라미터는 자동으로 붙지 않는다 — `query`에 직접 넣는다.
- 성공(상태 < 400)은 `RawResponse{StatusCode, Header, Body}`, 4xx·5xx는 `*APIError`.
