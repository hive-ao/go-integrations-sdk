# pkg/grafana 확장 — Prometheus · Alerting · Annotations · Tempo 조회

`go-mcp-server`의 `grafana-mcp 확장` 기능 1단계. 기존 조회 전용 클라이언트에 함수 18개를 추가한다.

전체 기능 진행 상태는 `go-mcp-server`의 `docs/features/grafana-mcp.md`가 소유한다.

## 전제

- 🔴 **`/api/ds/query` 범용 실행기를 쓰지 않는다.** 데이터소스 타입별 프록시 경로만 쓴다. 이 원칙은 이미 코드에 있다 — `query.go:29`의 `lokiProxyBase` 주석. 이 Grafana에는 MySQL 데이터소스(`frf-dev-db`, `n8n-data`)가 붙어 있어 범용 실행기를 열면 임의 SQL 실행 경로가 생긴다.
- **조회 전용을 유지한다.** 쓰기 함수를 만들지 않는다. Loki 쓰기 엔드포인트(`/loki/api/v1/push`)를 감싸지 않은 것과 같은 방식으로, Prometheus·Tempo의 쓰기 경로도 감싸지 않는다.
- **환경에 없는 영역은 만들지 않는다** (2026-08-23 실측): Pyroscope 데이터소스 없음, `grafana-incident-app`·`grafana-oncall-app`·`grafana-ml-app` 모두 미설치.
- 기존 파일·함수는 건드리지 않는다. 파일을 추가하는 방식으로 확장한다.

## 범위 — 추가할 공개 심볼 18개

프록시 경로 접두어 `P` = `/api/datasources/proxy/uid/{dsUID}`

### Prometheus (7)

| 추가할 함수 | 시그니처 | 대응 엔드포인트 | 용도 |
|---|---|---|---|
| `QueryPrometheus` | `(dsUID, query string, ts time.Time) (*PromQueryResult, error)` | `P/api/v1/query` | 순간 쿼리 |
| `QueryPrometheusRange` | `(dsUID, query string, start, end time.Time, step time.Duration) (*PromQueryResult, error)` | `P/api/v1/query_range` | 구간 쿼리 |
| `ListPrometheusMetrics` | `(dsUID string) ([]string, error)` | `P/api/v1/label/__name__/values` | 메트릭 이름 목록 |
| `ListPrometheusLabels` | `(dsUID string) ([]string, error)` | `P/api/v1/labels` | 라벨 이름 목록 |
| `ListPrometheusLabelValues` | `(dsUID, label string) ([]string, error)` | `P/api/v1/label/{label}/values` | 라벨 값 목록 |
| `ListPrometheusMetadata` | `(dsUID, metric string) (map[string][]PromMetadata, error)` | `P/api/v1/metadata` | 메트릭 타입·단위·설명 |
| `ListPrometheusSeries` | `(dsUID string, matches []string, start, end time.Time) ([]map[string]string, error)` | `P/api/v1/series` | 시리즈 열거 |

### Alerting (5) — 코어 API, 데이터소스 무관

| 추가할 함수 | 시그니처 | 대응 엔드포인트 | 용도 |
|---|---|---|---|
| `ListAlertRules` | `() ([]AlertRule, error)` | `GET /api/v1/provisioning/alert-rules` | 규칙 목록 |
| `GetAlertRule` | `(uid string) (*AlertRule, error)` | `GET /api/v1/provisioning/alert-rules/{uid}` | 규칙 상세 |
| `ListContactPoints` | `() ([]ContactPoint, error)` | `GET /api/v1/provisioning/contact-points` | 알림 대상 목록 |
| `GetNotificationPolicyTree` | `() (*NotificationPolicy, error)` | `GET /api/v1/provisioning/policies` | 알림 라우팅 트리 |
| `ListFiringAlerts` | `() ([]FiringAlert, error)` | `GET /api/alertmanager/grafana/api/v2/alerts` | 현재 발화 중인 알림 |

### Annotations (2)

| 추가할 함수 | 시그니처 | 대응 엔드포인트 | 용도 |
|---|---|---|---|
| `ListAnnotations` | `(from, to time.Time, tags []string, limit int) ([]Annotation, error)` | `GET /api/annotations` | 주석 조회 |
| `ListAnnotationTags` | `() ([]AnnotationTag, error)` | `GET /api/annotations/tags` | 주석 태그 목록 |

### Tempo (4)

| 추가할 함수 | 시그니처 | 대응 엔드포인트 | 용도 |
|---|---|---|---|
| `SearchTraces` | `(dsUID, traceQL string, start, end time.Time, limit int) ([]TraceSummary, error)` | `P/api/search` | TraceQL 검색 |
| `GetTrace` | `(dsUID, traceID string) (*Trace, error)` | `P/api/traces/{traceID}` | 트레이스 상세 |
| `ListTempoTagNames` | `(dsUID string) ([]string, error)` | `P/api/v2/search/tags` | 태그 이름 |
| `ListTempoTagValues` | `(dsUID, tag string) ([]string, error)` | `P/api/v2/search/tag/{tag}/values` | 태그 값 |

**Tempo 엔드포인트 경로는 버전에 따라 `/api/search`와 `/api/v2/search/*`로 갈린다** — 구현 전 실제 인스턴스로 확인한다.

## 파일 구성

기존 파일은 건드리지 않고 추가한다.

```
pkg/grafana/
├── query.go        (기존 — Loki. 수정하지 않음)
├── prometheus.go   신규 — Prometheus 7함수 + promProxyBase
├── alerting.go     신규 — Alerting 5함수
├── annotation.go   신규 — Annotations 2함수
└── tempo.go        신규 — Tempo 4함수 + tempoProxyBase
```

`promProxyBase`/`tempoProxyBase`는 `lokiProxyBase`(`query.go:36`)와 같은 형태로 만들고, **같은 이유를 주석에 남긴다.**

## 작업 순서

- [x] `prometheus.go` — 프록시 헬퍼 + 7함수
- [x] `alerting.go` — 5함수
- [x] `annotation.go` — 2함수
- [x] Tempo 엔드포인트 경로·응답 형태를 공식 문서로 확인 후 `tempo.go` — 4함수 (실제 인스턴스 대신 그라파나 공식 문서로 검증)
- [x] `README.md` — 추가 기능 반영. **`/api/ds/query`를 쓰지 않는 이유를 명시**
- [x] `make build` / `make vet` / `make test` 통과
- [ ] 실제 Grafana로 조회 검증 (데이터소스 UID: prometheus `afj0wkvs4o4cgd`, tempo `dfm3frj5ux340b`) — `grafana-cli`가 로컬에 없어 미검증. `go-grafana-cli` 확장 단계 이후 진행

## 주의

- 🔴 **`ListContactPoints`는 민감값을 반환할 수 있다.** Grafana가 secure 필드는 가려주지만, Slack 웹훅 URL처럼 일반 필드에 담긴 값은 그대로 나온다. `GetDatasource`가 "자격증명 미포함"으로 처리하는 것과 같은 수준으로 **알려진 민감 키를 마스킹한 뒤 반환한다.**
- 저자 블록(`// @author Seok Kyun. Choi.` / `// @since 2026-08-23`)을 새 파일 전부에 넣는다.
- `PromQueryResult`는 Prometheus의 `resultType`(vector/matrix/scalar/string)에 따라 `result` 구조가 달라진다. Loki 결과 디코딩(`decodeLokiQueryResult`)과 같은 방식으로 타입별 분기를 한 곳에 둔다.
