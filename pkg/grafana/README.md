# pkg/grafana

Grafana Alerting 웹훅(컨택트 포인트) 수신 페이로드 파싱 + **조회 전용** Grafana API 클라이언트(대시보드·폴더·데이터소스·Loki 로그·Prometheus 메트릭·Alerting 조회·Annotations·Tempo 트레이스). 외부 의존성 없음(표준 라이브러리만 사용).

## 웹훅 파싱

```go
import "github.com/hive-ao/go-integrations-sdk/pkg/grafana"

// HTTP 핸들러 내부
wh, err := grafana.ParseWebhook(body)
if err != nil {
    // 잘못된 JSON이거나 형식 불일치(status가 firing/resolved가 아니거나 alerts가 빈 경우)
    http.Error(w, "invalid grafana alert payload", http.StatusBadRequest)
    return
}
for _, alert := range wh.Alerts {
    // alert.Labels["alertname"], alert.Annotations["summary"], alert.Fingerprint, ...
}
```

| 함수 | 설명 |
|---|---|
| `ParseWebhook(payload []byte) (*GrafanaWebhook, error)` | 웹훅 페이로드를 파싱하고 형식을 검증한다. `status`가 `firing`/`resolved`가 아니거나 `alerts`가 비어있으면 에러 반환 |

`GrafanaWebhook`(Receiver/Status/OrgID/GroupKey/Alerts)과 `Alert`(Status/Labels/Annotations/StartsAt/EndsAt/Fingerprint)은 Grafana Alerting의 Prometheus Alertmanager 호환 웹훅 포맷을 그대로 따른다.

## 조회 전용 API 클라이언트

```go
client := grafana.NewClient("https://grafana.example.com", serviceAccountToken, 10)

dashboards, err := client.ListDashboards("production")
folders, err := client.ListFolders()
datasources, err := client.ListDatasources()

result, err := client.QueryLokiRange(datasourceUID, `{app="api"} |= "error"`, start, end, 100)
for _, stream := range result.Data.Result {
    // stream.Stream (라벨), stream.Values ([nanosecond timestamp, 로그 라인])
}
```

| 함수 | 설명 |
|---|---|
| `NewClient(host, token string, timeoutSeconds int) *Client` | 서비스 계정 토큰(Bearer 인증)으로 클라이언트 생성 |
| `ListDashboards(query string) ([]DashboardSearchResult, error)` | 대시보드 검색 (`GET /api/search`) |
| `GetDashboard(uid string) (*Dashboard, error)` | 대시보드 단건 조회, JSON 모델 포함 |
| `ListFolders() ([]Folder, error)` / `GetFolder(uid string) (*Folder, error)` | 폴더 목록/단건 조회 |
| `ListDatasources() ([]Datasource, error)` / `GetDatasource(uid string) (*Datasource, error)` | 데이터소스 목록/단건 조회. `secureJsonData`는 Grafana API 자체가 응답에서 제외한다 |
| `QueryLokiRange(datasourceUID, query string, start, end time.Time, limit int) (*LokiQueryResult, error)` | LogQL range 쿼리 |
| `QueryLoki(datasourceUID, query string, ts time.Time, limit int) (*LokiQueryResult, error)` | LogQL 순간 쿼리 |
| `ListLokiLabels(datasourceUID string) ([]string, error)` | Loki 라벨 이름 목록 |
| `ListLokiLabelValues(datasourceUID, label string) ([]string, error)` | 특정 라벨의 값 목록 |
| `QueryPrometheus(datasourceUID, query string, ts time.Time) (*PromQueryResult, error)` | PromQL 순간 쿼리. `Data.Result`는 `resultType`에 따라 모양이 달라 raw JSON으로 남긴다 |
| `QueryPrometheusRange(datasourceUID, query string, start, end time.Time, step time.Duration) (*PromQueryResult, error)` | PromQL range 쿼리 |
| `ListPrometheusMetrics(datasourceUID string) ([]string, error)` | 메트릭 이름 목록 |
| `ListPrometheusLabels(datasourceUID string) ([]string, error)` / `ListPrometheusLabelValues(datasourceUID, label string) ([]string, error)` | 라벨 이름/값 목록 |
| `ListPrometheusMetadata(datasourceUID, metric string) (map[string][]PromMetadata, error)` | 메트릭 타입·설명·단위. `metric` 생략 시 전체 |
| `ListPrometheusSeries(datasourceUID string, matches []string, start, end time.Time) ([]map[string]string, error)` | PromQL 시리즈 셀렉터로 라벨셋 열거 |
| `ListAlertRules() ([]AlertRule, error)` / `GetAlertRule(uid string) (*AlertRule, error)` | 알림 규칙 목록/단건 조회 |
| `ListContactPoints() ([]ContactPoint, error)` | 컨택트 포인트 목록. `Settings`의 URL·토큰류 키는 마스킹(`***`)해서 반환 |
| `GetNotificationPolicyTree() (json.RawMessage, error)` | 알림 라우팅 정책 트리(재귀 구조라 raw JSON) |
| `ListFiringAlerts() ([]FiringAlert, error)` | 현재 발화 중인 알림 목록 |
| `ListAnnotations(from, to time.Time, tags []string, limit int) ([]Annotation, error)` | 주석 조회 |
| `ListAnnotationTags() ([]AnnotationTag, error)` | 주석 태그 목록 |
| `SearchTraces(datasourceUID, traceQL string, start, end time.Time, limit int) ([]TraceSummary, error)` | TraceQL 트레이스 검색 |
| `GetTrace(datasourceUID, traceID string) (json.RawMessage, error)` | 트레이스 단건 조회(OpenTelemetry JSON, raw) |
| `ListTempoTagNames(datasourceUID string) ([]string, error)` | 태그 이름 목록(스코프별 결과를 평탄화) |
| `ListTempoTagValues(datasourceUID, tag string) ([]string, error)` | 특정 태그의 값 목록 |

## 범용 호출 경로 (raw.go)

| 시그니처 | 설명 |
|---|---|
| `(*Client).Raw(ctx, method, path string, query url.Values, body []byte) (*RawResponse, error)` | 이 클라이언트의 host·인증으로 Grafana API를 그대로 호출 |

- `path`는 호스트 뒤 부분이다(예: `/api/search`). 앞에 `/`가 없거나 `://`가 있으면 요청 없이 거부한다 — 인증 정보가 다른 호스트로 새지 않게 한다.
- `DELETE`(대소문자 무시)는 요청 없이 `ErrDeleteNotSupported`. 그 밖의 메서드·경로는 거르지 않는다 — 위험 판정은 호출하는 쪽(CLI) 몫이다.
- 본문이 있으면 `Content-Type: application/json`로 보낸다.
- 성공(상태 < 400)은 `RawResponse{StatusCode, Header, Body}`, 4xx·5xx는 `*APIError`.

## 범위

이 패키지가 의도적으로 제공하지 않는 것:

- 대시보드/폴더/데이터소스/알림 규칙/컨택트 포인트/annotation의 생성·수정·삭제, incident 생성 — 전부 제외. 쓰기·운영 영향 기능이 필요한 소비 프로젝트는 Grafana API를 직접 호출한다
- 범용 API 패스스루(`GET /api/*` 임의 경로 호출, `/api/ds/query` 포함) — 타입별로 구체적인 조회 엔드포인트만 함수로 노출해서, 호출자가 임의 경로로 쓰기 엔드포인트를 우회 호출할 수 있는 구조 자체를 없앤다. 이 클러스터에는 MySQL 데이터소스도 붙어 있어, 범용 실행기를 열면 그 경로로 임의 SQL을 실행할 수 있게 된다
- Loki/Prometheus/Tempo 쿼리는 각 타입 전용 프록시 경로만 호출한다. 각각의 쓰기 엔드포인트(`/loki/api/v1/push`, Prometheus remote_write, Tempo push)는 함수로 만들지 않았다
- Incidents, OnCall, Sift, Pyroscope — 대응 플러그인·데이터소스가 이 환경에 없어 범위에서 뺐다(2026-08-23 확인). 설치되면 별도 작업으로 추가한다
- HTTP 서버·엔드포인트 등록 (`pkg/dooray`와 동일하게 이 SDK는 HTTP 서버를 두지 않는다)
- Grafana 쪽 컨택트 포인트 등록 — Grafana UI 또는 provisioning으로 수동 설정하는 방식이라 등록 API 래퍼가 없다
- 얼럿 저장, dedup, 알림 전송, 로그 enrich 등 비즈니스 로직
