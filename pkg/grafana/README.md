# pkg/grafana

Grafana Alerting 웹훅(컨택트 포인트) 수신 페이로드 파싱 + **조회 전용** Grafana API 클라이언트(대시보드·폴더·데이터소스·Loki 로그). 외부 의존성 없음(표준 라이브러리만 사용).

## 웹훅 파싱

```go
import "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/grafana"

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

## 범위

이 패키지가 의도적으로 제공하지 않는 것:

- 대시보드/폴더/데이터소스 쓰기·삭제, alerting 규칙/라우팅 조회·변경, incident 생성, annotation 생성 — 전부 제외. 쓰기·운영 영향 기능이 필요한 소비 프로젝트는 Grafana API를 직접 호출한다
- 범용 API 패스스루(`GET /api/*` 임의 경로 호출) — 타입별로 구체적인 조회 엔드포인트만 함수로 노출해서, 호출자가 임의 경로로 쓰기 엔드포인트를 우회 호출할 수 있는 구조 자체를 없앤다
- Prometheus 쿼리 — 이번 범위는 Loki(로그)만
- Loki 쿼리는 Grafana의 범용 실행기(`/api/ds/query`)가 아니라 Loki 전용 프록시 경로(`/api/datasources/proxy/uid/:uid/loki/api/v1/...`)만 호출한다. Loki의 쓰기 엔드포인트(`/loki/api/v1/push`)는 함수로 만들지 않았다
- HTTP 서버·엔드포인트 등록 (`pkg/dooray`와 동일하게 이 SDK는 HTTP 서버를 두지 않는다)
- Grafana 쪽 컨택트 포인트 등록 — Grafana UI 또는 provisioning으로 수동 설정하는 방식이라 등록 API 래퍼가 없다
- 얼럿 저장, dedup, 알림 전송, 로그 enrich 등 비즈니스 로직
