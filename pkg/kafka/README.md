# pkg/kafka

**조회 전용** Apache Kafka 클라이언트(클러스터·토픽·컨슈머 그룹 메타데이터, 컨슈머 그룹 미가입 메시지 조회). [`twmb/franz-go`](https://github.com/twmb/franz-go)/[`kadm`](https://pkg.go.dev/github.com/twmb/franz-go/pkg/kadm) 기반.

이 패키지는 브로커 주소에 직접 접속한다 — 터널·프록시 코드는 없다. bastion 경유 등 접속 경로가 필요하면 호출자가 미리 뚫어 `Config.BootstrapServers`에 접속 가능한 주소를 넘긴다.

```go
import "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/kafka"

client, err := kafka.NewClient(kafka.Config{
    BootstrapServers: []string{"localhost:9092"},
})
defer client.Close()

info, err := client.ClusterInfo(ctx)
topics, err := client.ListTopics(ctx)
detail, err := client.DescribeTopic(ctx, "orders")
groups, err := client.ListGroups(ctx)
lag, err := client.DescribeGroup(ctx, "orders-consumer")

records, err := client.FetchRecords(ctx, kafka.FetchRequest{
    Topic: "orders",
    Mode:  "latest",
    Limit: 10,
})
```

| 함수 | 설명 |
|---|---|
| `NewClient(cfg Config) (*Client, error)` | `cfg.BootstrapServers`로 클라이언트 생성. `Close()`로 정리 |
| `ClusterInfo(ctx) (*ClusterInfo, error)` | 브로커 목록·컨트롤러·토픽 수 |
| `ListTopics(ctx) ([]TopicSummary, error)` | 전체 토픽 목록(파티션 수·복제 계수) |
| `DescribeTopic(ctx, name) (*TopicDetail, error)` | 파티션별 리더·ISR·복제본 |
| `TopicConfig(ctx, name) ([]ConfigEntry, error)` | 토픽 설정값. sensitive 값은 브로커가 응답에서 이미 제외 |
| `TopicOffsets(ctx, name) ([]PartitionOffsets, error)` | 파티션별 start/end(로그 시작/최신) 오프셋 |
| `ListGroups(ctx) ([]GroupSummary, error)` | 컨슈머 그룹 목록 |
| `DescribeGroup(ctx, id) (*GroupDetail, error)` | 멤버·상태·파티션별 lag |
| `FetchRecords(ctx, FetchRequest) ([]Record, error)` | 컨슈머 그룹 미가입 메시지 조회 — 아래 참고 |

## FetchRecords — 컨슈머 그룹에 절대 join하지 않는다

`FetchRequest{Topic, Partition, Mode, Offset, Limit}`로 파티션·시작 위치(`earliest`/`latest`/`offset`)를 직접 지정해 읽는다. 운영 컨슈머의 오프셋을 건드릴 방법이 이 패키지에 없다 — 오프셋 커밋 함수 자체가 없고, 매 호출마다 별도의 임시 연결을 열었다가 닫는다. `Limit`개를 다 읽거나 `Config.TimeoutSeconds`가 지나면 멈춘다 — 타임아웃으로 멈추는 것은 정상 종료이며 에러가 아니다.

## 범위

이 패키지가 의도적으로 제공하지 않는 것:

- produce, 토픽 생성·삭제·파티션 추가, 설정 변경, ACL — 전부 제외. 쓰기가 필요한 소비 프로젝트는 다른 방법을 쓴다
- 컨슈머 그룹 join, 오프셋 커밋, 그룹 삭제 — `FetchRecords`는 항상 그룹 밖에서 읽는다
- 터널·SOCKS 프록시·SSH 등 네트워크 접속 경로 — `Config.BootstrapServers`가 이미 접속 가능한 주소라고 가정한다
- SASL/TLS — 현재 로컬/평문 접속만 다룬다. 필요해지면 `Config`에 필드를 추가하는 별도 작업으로 확장한다
