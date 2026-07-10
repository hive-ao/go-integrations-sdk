# pkg/grafana

Grafana Alerting 웹훅(컨택트 포인트) 수신 페이로드 파싱. 외부 의존성 없음(표준 라이브러리만 사용).

## 사용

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

## API

| 함수 | 설명 |
|---|---|
| `ParseWebhook(payload []byte) (*GrafanaWebhook, error)` | 웹훅 페이로드를 파싱하고 형식을 검증한다. `status`가 `firing`/`resolved`가 아니거나 `alerts`가 비어있으면 에러 반환 |

`GrafanaWebhook`(Receiver/Status/OrgID/GroupKey/Alerts)과 `Alert`(Status/Labels/Annotations/StartsAt/EndsAt/Fingerprint)은 Grafana Alerting의 Prometheus Alertmanager 호환 웹훅 포맷을 그대로 따른다.

## 범위

이 패키지는 페이로드 파싱까지만 제공한다. 다음은 SDK 밖(소비 프로젝트)의 몫이다.

- HTTP 서버·엔드포인트 등록 (`pkg/dooray`와 동일하게 이 SDK는 HTTP 서버를 두지 않는다)
- Grafana 쪽 컨택트 포인트 등록 — Grafana UI 또는 provisioning으로 수동 설정하는 방식이라 등록 API 래퍼가 없다
- 얼럿 저장, dedup, 알림 전송, 로그 enrich 등 비즈니스 로직
