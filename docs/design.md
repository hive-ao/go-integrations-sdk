# go-integrations-sdk 설계

## 배경 및 제약

- `go-dooray-cli`와 `go-dooray-hub`(agent)가 Dooray API 클라이언트(Client, task, messenger, admin)를 각자 독립적으로 구현하면서 상당 부분이 중복되었다. 두 프로젝트 모두 사내 GitLab(`gitlab.frefins.link`)에서 운영되는 별도 저장소다.
- 사내 GitLab은 `proxy.golang.org` / `sum.golang.org` 같은 공개 Go module proxy·checksum DB를 사용할 수 없다. 소비 프로젝트(cli, agent)에서 이 SDK를 받으려면 `GOPRIVATE=gitlab.frefins.link/*` 설정과 git 인증(SSH `insteadOf` 재작성 또는 CI 토큰)이 필요하다.
- dooray 외에 gitlab, 향후 grafana/loki 등 통합 대상이 늘어날 가능성이 있어, 단일 모듈이 아닌 **멀티 모듈 모노레포**로 구성한다. `go-mcp-server`의 `pkg/<lib>`(독립 go.mod) 패턴을 그대로 준용한다.
- `go-mcp-server`는 services와 pkg가 한 저장소 안에 있어 committed relative `replace`가 가능했지만, 이 SDK의 소비자(cli, agent)는 **별도 저장소**이므로 그 방식을 쓸 수 없다. 대신:
  - committed go.mod: 원격 태그 버전을 `require`
  - 로컬 개발: 저장소 3개(sdk, cli, agent)를 형제 디렉터리로 두고 `go.work`(커밋하지 않음)로 로컬 경로를 오버레이
  이 두 가지를 병행한다.

## 저장소 구조

```
go-integrations-sdk/
├── go.work                  # 로컬 개발 전용, 커밋하지 않음
└── pkg/
    ├── dooray/
    │   └── go.mod           # module gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray
    └── gitlab/
        └── go.mod           # module gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/gitlab
```

`services/` 디렉터리는 두지 않는다 — 이 저장소는 배포되는 바이너리가 없고 라이브러리만 제공한다.

## 컴포넌트 역할과 현재 상태

| 패키지 | 역할 | 상태 |
|---|---|---|
| pkg/dooray | Dooray 업무·메신저·멤버·조직·위키·어드민 API 클라이언트 | 설계 완료, 코드 이관 전 |
| pkg/gitlab | GitLab API 클라이언트(멤버·이벤트·프로젝트 조회) + 웹훅 이벤트 타입 | 설계 완료, 코드 이관 전 (현재 2번째 소비자 없음 — 향후 재사용 대비) |

## 이관 대상 매핑

### pkg/dooray

| 파일 | cli | agent | 비고 |
|---|---|---|---|
| client.go | 108줄, `APIError`, get/postJSON/post/delete/sendJSON, `doHTTP` 공유 헬퍼 | 110줄, pacing(`SetSendPacing`) 추가, `APIError` 없음 | 병합 시 `doHTTP` + `APIError` + pacing 옵션 모두 포함 |
| error.go | 있음 (`APIError`) | 없음 | cli 버전 채택 |
| task.go | 353줄 | 470줄 | 두 세트 메서드 합집합으로 병합 필요 |
| messenger.go | 108줄 | 78줄 (pacing 사용) | 병합 |
| member.go / project.go / wiki.go / wiki_comment.go / post_comment.go / tag.go | 있음 | 없음 | 그대로 이관 |
| admin.go (cli, `dooray` 패키지 내부 `AdminClient`) | `ListMembers`(페이징), `GetMember`, `ListOrganizations` | agent는 별도 패키지 `internal/adminapi`에 `FetchOrganizations`만 존재 | cli 버전이 상위 집합 → cli 버전 채택, agent의 `adminapi` 패키지는 폐기 |

### pkg/gitlab

| 파일 | 출처 | 비고 |
|---|---|---|
| client.go | agent `internal/gitlabapi/client.go` (206줄) — 멤버 조회, 이벤트 조회, 프로젝트 조회 | 그대로 이관 |
| event.go | agent `internal/gitlab/event.go` (128줄) — 웹훅 이벤트 타입(Push/MR/Pipeline/Note/Issue) | 그대로 이관. 웹훅 수신·검증 로직(`internal/webhook`)은 agent 고유 기능이므로 SDK에 포함하지 않고 이벤트 타입만 가져온다 |

cli는 GitLab 연동이 없어 이 패키지의 현재 소비자는 agent뿐이다. 향후 다른 사내 도구가 GitLab 연동을 필요로 할 때를 대비해 미리 분리한다.

## 설치·버전 전략

- `pkg/dooray`, `pkg/gitlab`은 각각 독립 go.mod → 독립 버전 태그(`pkg/dooray/vX.Y.Z`, `pkg/gitlab/vX.Y.Z`)로 관리한다. 소비 프로젝트는 필요한 서브모듈만 받는다 (cli는 `pkg/dooray`만, agent는 둘 다).
- 소비 프로젝트의 committed go.mod에는 원격 태그 버전을 `require`한다.
- 로컬 개발 중에는 `go-integrations-sdk`, `go-dooray-cli`, `go-dooray-agent`가 같은 상위 디렉터리(`devtools/`)의 형제 폴더라는 점을 이용해 `go.work`로 로컬 경로를 오버레이한다. `go.work`는 개인 개발 환경 전용이며 커밋하지 않는다.
- private GitLab이므로 `GOPRIVATE=gitlab.frefins.link/*`가 로컬 env와 CI 변수 양쪽에 필요하다. git 인증은 로컬은 SSH `insteadOf` 재작성, CI는 deploy token 기반 `insteadOf`를 사용한다.

## 현재 구현 한계

- 아직 코드 이관 전 — 디렉터리만 생성된 빈 저장소 상태다.
- cli의 `APIError`/`AdminClient`(멤버 조회 포함 버전)와 agent의 pacing 옵션을 병합하는 작업이 남아 있다.
- 소비 프로젝트(cli, agent) 쪽 go.mod 전환·`internal/dooray` 등 기존 코드 제거는 이 저장소 작업 범위 밖이며, 각 프로젝트에서 별도로 진행한다.

## 비자명한 설계 결정

- `doHTTP`를 공유 헬퍼로 유지하는 이유: `AdminClient`가 일반 `Client`와 다른 host/token을 쓰지만 응답 처리(>=400 응답을 `APIError`로 변환)는 동일해야 하기 때문이다 (cli `client.go` 기존 주석 근거).
- pacing은 opt-in이어야 한다: cli는 대화형 단발 명령 실행이라 페이싱이 불필요하고, agent는 메신저 대량 발송 시에만 필요하다. 기본값 off, `WithSendPacing` 류의 옵션으로만 활성화한다.
- `pkg/gitlab`은 지금 당장 2번째 소비자가 없지만, 사용자 판단으로 향후 재사용을 대비해 미리 분리해두기로 했다.

## 공유 표준

- 각 `pkg/<name>`은 독립 go.mod, module path는 `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/<name>`.
- go 지시어는 소비 프로젝트 중 낮은 버전(go-dooray-cli의 1.25.0)에 맞춰 하위 호환을 유지한다.
- 저자 블록 관례를 유지한다 (`// @author Seok Kyun. Choi.` / `// @since ...`).
