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
├── go.work                  # 이 저장소 내부 경로(pkg/dooray, pkg/gitlab)만 참조 — 커밋 대상
└── pkg/
    ├── dooray/
    │   └── go.mod           # module gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray
    └── gitlab/
        └── go.mod           # module gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/gitlab
```

이 `go.work`는 저장소 자신의 하위 경로만 가리키므로 어느 클론에서도 유효하다 — `go-monorepo.md`의 기본 원칙대로 커밋한다. **커밋하지 않는 것은 이것과 별개로, 소비 프로젝트(cli/agent) 쪽에서 이 SDK를 형제 디렉터리로 오버레이할 때 쓰는 로컬 전용 `go.work`다** (아래 "설치·버전 전략" 참고) — 그건 저장소 밖 경로(`../go-integrations-sdk/...`)를 가리켜 클론마다 유효성이 달라지기 때문이다.

`services/` 디렉터리는 두지 않는다 — 이 저장소는 배포되는 바이너리가 없고 라이브러리만 제공한다.

## 컴포넌트 역할과 현재 상태

| 패키지 | 역할 | 상태 |
|---|---|---|
| pkg/dooray | Dooray 업무·메신저·멤버·조직·위키·어드민 API 클라이언트 | 이관 완료 (`go build`/`go vet` 통과) |
| pkg/gitlab | GitLab API 클라이언트(멤버·이벤트·프로젝트 조회) + 웹훅 이벤트 타입 | 이관 완료 (현재 2번째 소비자 없음 — 향후 재사용 대비) |

cli/agent 쪽 go.mod 전환(이 SDK를 실제로 import하도록 바꾸는 작업)은 아직 하지 않았다 — 이 저장소 안의 코드만 완성된 상태다.

## 이관 대상 매핑

### pkg/dooray

| 파일 | cli | agent | 병합 결과 |
|---|---|---|---|
| client.go | `APIError`, get/postJSON/post/sendJSON, `doHTTP` 공유 헬퍼 | pacing(`SetSendPacing`) | 둘 다 포함. pacing은 opt-in(기본 비활성화). `delete` 헬퍼는 삭제 미제공 정책에 따라 제거 |
| error.go | `APIError` | 없음 | cli 버전 그대로 |
| admin.go (`AdminClient`) | `ListMembers`(페이징), `GetMember`, `ListOrganizations` | 별도 패키지 `internal/adminapi`에 `FetchOrganizations`만 존재 | cli 버전(상위 집합) 채택, agent의 `adminapi` 패키지는 폐기 |
| member.go | `Member`(self, `GetMe`) | `Member`(project member + gitlab 연동 필드, `FetchMembers`) | 이름 충돌 회피: cli의 self 타입을 `Me`로 개명, agent의 project member 타입이 `Member`를 그대로 사용 |
| project.go | `ListProjects`/`GetProject`(`ProjectDetail`, 상위집합)/`CreateProject` | `FetchProject`(`Project{ID,Code}`, 동일 엔드포인트의 부분집합) | agent의 `FetchProject`/`Project`는 폐기 — `GetProject`가 완전히 대체 |
| tag.go | `Tag`(Color/TagGroup 포함)/`ListTags`/`GetTag`/`CreateTag`/`UpdateTagGroup` | `FetchProjectTags`(전체 페이지 순회, `TagDef{ID,Name,Color}`) | `TagDef` 폐기. 전체 순회 편의 함수를 `FetchAllProjectTags`로 재구현(`Tag` 반환) |
| task.go | `Post`/`ProjectInfo`/Create·Update·SetWorkflow·SetDone·FetchPostByNumber·ResolvePost·ListPosts·GetPost | `Task`/`TaskUser`/`Tag{ID}`/`CreateTask`/`FetchTaskByNumber`/`FetchTasks`/`FetchTaskDetail` | 둘 다 유지(용도가 다름: CLI 표시용 vs 수집기 저장용). `taskNumberSuffix` 중복 제거, agent의 `Tag{ID}`는 `TaskTag`로 개명(cli `Tag`와 충돌 회피), `CreateTask`는 `CreatePost`와 동일 엔드포인트라 폐기. **`FetchTaskByNumber`는 버그(`postNumberFrom/To` 무시됨)를 cli와 동일한 `postNumber` 정확매치로 수정** |
| post_comment.go | `CreatePostComment` 등 CRUD (Delete 제외) | task.go 안의 `PostComment` 메서드가 동일 엔드포인트를 호출 | agent의 `PostComment`는 폐기, `CreatePostComment`로 대체. `DeletePostComment`는 삭제 미제공 정책에 따라 제거 |
| messenger.go | `MessengerChannel`(Title/Status 포함)/`ListMessengerChannels`/`SendChannelMessage`(id 반환)/`SendDirectMessage`(id 반환) | `MessengerChannel`(축소판)/`FetchChannels`/`SendChannelMessage`(무반환, pacing)/`SendDM`(무반환) | cli 버전(상위집합)을 채택하고 pacing만 흡수. agent의 `FetchChannels`/`SendDM`/agent판 `SendChannelMessage`는 폐기 |
| wiki.go / wiki_comment.go | 있음 (Delete 제외) | 없음 | 그대로 이관. `DeleteWikiPage`/`DeleteWikiComment`는 삭제 미제공 정책에 따라 제거 |

### 발견된 버그: `FetchTaskByNumber`의 `postNumberFrom`/`postNumberTo`

agent의 `internal/dooray/task.go`가 쓰던 `postNumberFrom`/`postNumberTo` 쿼리 파라미터는 Dooray가 조용히 무시한다(cli 쪽에 이미 이 사실이 문서화되어 있었고 `postNumber` 정확매치로 수정되어 있었음). 실제 호출처는 `internal/processor/task_comment.go`(GitLab 커밋 메시지의 업무 번호 참조 → Dooray 업무에 댓글 등록)이며, 필터가 무시되면서 Dooray 기본(최근순) 페이지만 클라이언트에서 재필터링하므로 **오래된 업무를 참조하는 커밋은 "찾을 수 없음"으로 조용히 실패할 수 있는 상태였다.** SDK의 `FetchTaskByNumber`는 `postNumber` 정확매치로 수정해서 이관했다. go-dooray-agent 운영 코드 자체의 핫픽스는 하지 않고, agent가 이 SDK로 전환하는 시점에 함께 반영하기로 결정했다(사용자 확인, 2026-07-09).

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

- `pkg/dooray`, `pkg/gitlab` 코드 이관과 `go build`/`go vet` 검증까지 완료했다. 버전 태그는 아직 찍지 않았다.
- 소비 프로젝트(cli, agent) 쪽 go.mod 전환·`internal/dooray`/`internal/gitlabapi`/`internal/gitlab`/`internal/adminapi` 등 기존 코드 제거는 아직 하지 않았다 — 각 프로젝트에서 별도로 진행한다.
- 그 전환 작업 때, agent 쪽 호출부가 폐기된 메서드(`FetchProject`→`GetProject`, `FetchProjectTags`→`FetchAllProjectTags`, `CreateTask`→`CreatePost`, `PostComment`→`CreatePostComment`, `FetchChannels`→`ListMessengerChannels`, `SendDM`/구`SendChannelMessage`→`SendDirectMessage`/신`SendChannelMessage`)를 새 이름으로 바꿔야 한다(위 "이관 대상 매핑" 표 참고).

## 비자명한 설계 결정

- `doHTTP`를 공유 헬퍼로 유지하는 이유: `AdminClient`가 일반 `Client`와 다른 host/token을 쓰지만 응답 처리(>=400 응답을 `APIError`로 변환)는 동일해야 하기 때문이다 (cli `client.go` 기존 주석 근거).
- pacing은 opt-in이어야 한다: cli는 대화형 단발 명령 실행이라 페이싱이 불필요하고, agent는 메신저 대량 발송 시에만 필요하다. 기본값 off, `WithSendPacing` 류의 옵션으로만 활성화한다.
- `pkg/gitlab`은 지금 당장 2번째 소비자가 없지만, 사용자 판단으로 향후 재사용을 대비해 미리 분리해두기로 했다.
- **삭제(Delete) 기능은 제공하지 않는다** — 이 저장소 고유의 지침(`CLAUDE.md` 참고). cli에서 이관했던 `DeletePostComment`/`DeleteWikiPage`/`DeleteWikiComment`와 그 기반이던 `client.go`의 `delete` 헬퍼를 제거했다. 삭제가 필요한 소비 프로젝트는 자체적으로 처리한다.

## 공유 표준

- 각 `pkg/<name>`은 독립 go.mod, module path는 `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/<name>`.
- go 지시어는 소비 프로젝트 중 낮은 버전(go-dooray-cli의 1.25.0)에 맞춰 하위 호환을 유지한다.
- 저자 블록 관례를 유지한다 (`// @author Seok Kyun. Choi.` / `// @since ...`).
