# pkg/kafka — Kafka 조회 전용 클라이언트 추가

`go-mcp-server`의 `kafka-mcp` 기능 1단계. Kafka 클러스터를 조회하는 SDK 패키지를 신설한다.

전체 기능 진행 상태는 `go-mcp-server`의 `docs/features/kafka-mcp.md`가 소유한다.

## 배경

- Kafka는 HTTP API가 아니라 와이어 프로토콜이라 기존 패키지(`dooray`/`gitlab`/`github`/`grafana`)와 성격이 다르지만, 계층 규약(SDK → CLI → MCP)은 동일하게 적용된다.
- `pkg/*`는 각각 독립 `go.mod`이므로 franz-go 의존성이 다른 패키지로 새지 않는다.

## 전제

- **`localhost:9092` 기준으로 구현한다.** 터널·bastion·프록시 관련 코드나 설정은 넣지 않는다. `Config.BootstrapServers`를 받는 것으로 끝이고, 접속 경로는 이 패키지의 관심사가 아니다.
- **쓰기·삭제 함수는 만들지 않는다.** 이 저장소의 고유 지침(삭제 미제공, `CLAUDE.md`)이자 `pkg/grafana`와 동일한 조회 전용 방침이다. produce·토픽 생성·오프셋 리셋 전부 제외.
- 의존성: `github.com/twmb/franz-go` v1.21.6, `github.com/twmb/franz-go/pkg/kadm` v1.18.0 (2026-08-23 확인).

## 범위 — 추가할 공개 심볼

| 추가할 함수/타입 | 시그니처 | 대응 kadm/kgo | 용도 |
|---|---|---|---|
| `Config` | `{BootstrapServers []string; ClientID string; TimeoutSeconds int}` | — | 클라이언트 설정 |
| `NewClient` | `(cfg Config) (*Client, error)` | `kgo.NewClient` + `kadm.NewClient` | 클라이언트 생성 |
| `(*Client) Close` | `()` | `kgo.Client.Close` | 커넥션 정리 |
| `(*Client) ClusterInfo` | `(ctx) (*ClusterInfo, error)` | `adm.Metadata` | 브로커 목록·컨트롤러·토픽 수 |
| `(*Client) ListTopics` | `(ctx) ([]TopicSummary, error)` | `adm.Metadata` | 토픽 목록(파티션 수·복제 계수) |
| `(*Client) DescribeTopic` | `(ctx, name string) (*TopicDetail, error)` | `adm.Metadata` + `adm.ListStartOffsets`/`ListEndOffsets` | 파티션별 리더·ISR·오프셋 |
| `(*Client) TopicConfig` | `(ctx, name string) ([]ConfigEntry, error)` | `adm.DescribeTopicConfigs` | 토픽 설정값 |
| `(*Client) TopicOffsets` | `(ctx, name string) ([]PartitionOffsets, error)` | `adm.ListStartOffsets`/`ListEndOffsets` | 파티션별 start/end 오프셋 |
| `(*Client) ListGroups` | `(ctx) ([]GroupSummary, error)` | `adm.ListGroups` | 컨슈머 그룹 목록 |
| `(*Client) DescribeGroup` | `(ctx, id string) (*GroupDetail, error)` | `adm.DescribeGroups` + `adm.Lag` | 멤버·상태·파티션별 lag |
| `(*Client) FetchRecords` | `(ctx, req FetchRequest) ([]Record, error)` | `kgo.ConsumePartitions` | 그룹 join 없이 메시지 조회 |
| `FetchRequest` | `{Topic string; Partition *int32; Mode string; Offset int64; Limit int}` | — | `Mode`: `earliest`/`latest`/`offset` |
| `Record` | `{Topic; Partition; Offset; Key; Value; Timestamp; Headers}` | — | 조회된 메시지 |
| `APIError` | `{Op string; Err error}` + `Error()` | — | `pkg/grafana`의 `APIError`와 같은 역할 |

반환 타입(`ClusterInfo`/`Broker`/`TopicSummary`/`TopicDetail`/`PartitionDetail`/`ConfigEntry`/`PartitionOffsets`/`GroupSummary`/`GroupDetail`/`GroupMember`/`PartitionLag`)은 모두 JSON 직렬화 가능한 평범한 구조체로 정의한다 — CLI가 `--json`으로 그대로 내보낸다.

## 파일 구성

`pkg/grafana`의 구성을 따른다.

```
pkg/kafka/
├── go.mod
├── doc.go        패키지 주석 (저자 블록 없음)
├── client.go     Config, Client, NewClient, Close
├── error.go      APIError
├── cluster.go    ClusterInfo
├── topic.go      ListTopics, DescribeTopic, TopicConfig, TopicOffsets
├── group.go      ListGroups, DescribeGroup
├── message.go    FetchRecords
└── README.md
```

## 작업 순서

- [x] `pkg/kafka` 모듈 생성 + `go.work`에 `./pkg/kafka` 추가
- [x] kadm 타입 필드명 검증 — `go doc github.com/twmb/franz-go/pkg/kadm <Symbol>` (인자 사이 공백. 패키지 경로에 `.Symbol`을 붙이면 실패한다)
- [x] `client.go`/`error.go`/`doc.go`
- [x] `cluster.go`, `topic.go`, `group.go`
- [x] `message.go` — 그룹 join·오프셋 커밋 경로를 만들지 않는다
- [x] `README.md` + `docs/design.md`에 패키지 한 줄 추가
- [x] `make build` / `make vet` / `make test` 통과
- [ ] 로컬 Docker Kafka로 실제 조회 검증 (사용자가 로컬 접속 경로를 붙인 뒤 진행)

## 주의

- **`FetchRecords`는 컨슈머 그룹에 join하지 않는다.** `kgo.ConsumePartitions`로 파티션·오프셋을 직접 지정하고, 오프셋 커밋 API를 노출하지 않는다 — 운영 컨슈머의 오프셋 오염을 구조적으로 막는 것이 목적이다.
- `Limit` 도달 또는 컨텍스트 타임아웃 중 먼저 오는 쪽으로 종료해야 한다. 빈 파티션에서 무한 대기하지 않도록 종료 조건을 반드시 둔다.
- 저자 블록(`// @author Seok Kyun. Choi.` / `// @since 2026-08-23`)은 `doc.go`를 제외한 모든 `.go` 파일에 넣는다.
