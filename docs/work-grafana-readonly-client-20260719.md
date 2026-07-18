# 작업 계획 — pkg/grafana 조회 전용 API 클라이언트 추가 (2026-07-19)

## 배경

Grafana CLI/MCP를 그대로 붙여 쓸 경우의 위험성(대시보드/알림/데이터소스 쓰기·삭제 도구가 조회 도구와 한 서버에 묶여 있음, `grafana_api_request` 같은 범용 API 패스스루, incident 생성 등 실제 온콜에 영향 주는 도구 혼재)을 사용자와 논의한 결과, 호출 가능한 범위 자체를 좁힌 SDK 래퍼로 대응하기로 했다(사용자 확인, 2026-07-19).

`pkg/grafana`는 현재 Alerting 웹훅 수신 파싱(`ParseWebhook`)만 제공하고, Grafana API를 호출하는 아웃바운드 클라이언트는 없다. 이번 작업으로 조회 전용 클라이언트를 신설한다.

**기반 라이브러리 결정**: `github.com/grafana/grafana-openapi-client-go` 같은 공식 생성 클라이언트 대신 표준 라이브러리(`net/http`)로 직접 구현한다.
- 처음엔 "래핑 자체가 위험하다"고 잘못 설명했으나, `pkg/gitlab/client.go`를 확인한 결과 `NewClient`가 xanzy 원본 `*gitlab.Client`를 그대로 반환하고 있어 소비자가 이미 삭제 메서드까지 직접 호출 가능한 상태임을 확인했다 — 이 저장소의 "삭제 미제공" 정책은 편의 함수를 안 만드는 것뿐, 구조적 차단이 아니다. Go의 실제 보안 경계는 "우리 패키지가 export하는 것"이므로, 원본 클라이언트를 감춘 채(비공개 필드, 접근자 없음) 감싸면 큰 생성 클라이언트를 써도 안전할 수 있다는 점을 사용자에게 정정 설명했다.
- 그럼에도 stdlib을 선택한 이유: (1) 공급망 위험(exported 여부와 무관하게 의존성 코드 자체가 실행됨)은 여전히 남고, (2) 필요한 엔드포인트가 6~7개 GET뿐이라 encapsulation을 새로 설계하는 것보다 `pkg/dooray`의 기존 `doHTTP`/`APIError` 패턴을 그대로 재사용하는 쪽이 코드량도 적고 이미 검증된 패턴이다. (사용자 확인, 2026-07-19)

## 변경 대상 (신규 파일)

| 파일 | 함수 | 대응 Grafana API |
|---|---|---|
| `client.go` | `NewClient(host, token string, timeoutSeconds int) *Client` | Bearer 토큰(서비스 계정) 인증. `doHTTP`/`get` 헬퍼는 `pkg/dooray/client.go` 패턴 재사용 |
| `error.go` | `APIError` | `pkg/dooray/error.go`와 동일 패턴 |
| `dashboard.go` | `ListDashboards(query string)`, `GetDashboard(uid string)` | `GET /api/search?type=dash-db`, `GET /api/dashboards/uid/:uid` |
| `folder.go` | `ListFolders()`, `GetFolder(uid string)` | `GET /api/folders`, `GET /api/folders/:uid` |
| `datasource.go` | `ListDatasources()`, `GetDatasource(uid string)` | `GET /api/datasources`, `GET /api/datasources/uid/:uid` (Grafana가 `secureJsonData`를 응답에서 이미 제외) |
| `query.go` | `QueryLokiRange(datasourceUID, query string, start, end time.Time, limit int)`, `QueryLoki(datasourceUID, query string, ts time.Time, limit int)`, `ListLokiLabels(datasourceUID string)`, `ListLokiLabelValues(datasourceUID, label string)` | `GET /api/datasources/proxy/uid/:uid/loki/api/v1/{query_range,query,labels,label/:name/values}` — Loki 전용 프록시 경로만 호출(범용 `/api/ds/query` 미사용), Loki의 쓰기 엔드포인트(`/loki/api/v1/push`)는 함수로 만들지 않음 |

## 의도적으로 제외한 것 (사용자 확인, 2026-07-19)

- alerting 규칙/라우팅 조회·변경, incident 생성, annotation 생성, datasource/dashboard 쓰기, `grafana_api_request` 같은 범용 패스스루 — 전부 제외
- Prometheus 쿼리 — 이번 범위는 Loki(로그)만. 필요해지면 별도 작업으로 추가
- Grafana 컨택트 포인트(웹훅 URL) 등록 API — 기존 `pkg/grafana` 원칙과 동일하게 UI/provisioning 수동 설정 전제, 등록 함수 없음

## 변경 내용

- `pkg/grafana/client.go`, `error.go`, `dashboard.go`, `folder.go`, `datasource.go`, `query.go` 신규 작성
- `pkg/grafana/README.md`에 신규 함수 표 추가, "범위" 절에 이번 조회 전용 확장 반영
- `docs/design.md`
  - "컴포넌트 역할과 현재 상태" 표의 `pkg/grafana` 설명 갱신(웹훅 파싱 전용 → 웹훅 파싱 + 조회 전용 API 클라이언트)
  - "pkg/grafana 신설" 절 아래에 이번 작업 요약 추가
  - "비자명한 설계 결정"에 기반 라이브러리 선택 근거(stdlib vs grafana-openapi-client-go) 추가
- `go build`/`go vet`/`go test` (`pkg/grafana`)

## 진행 상태

- [x] 작업 계획 수립 (이 문서 — 사용자 지시로 별도 커밋 없이 구현과 함께 커밋)
- [x] `client.go`/`error.go` 작성
- [x] `dashboard.go`/`folder.go`/`datasource.go` 작성
- [x] `query.go`(Loki) 작성
- [x] `go build`/`go vet`/`go test` 통과
- [x] `pkg/grafana/README.md` 갱신
- [x] `docs/design.md` 갱신
- [x] 버전 태그 — `pkg/grafana/v0.2.0` 발행 및 push 완료
