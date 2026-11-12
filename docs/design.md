# go-integrations-sdk 설계

## 배경 및 제약

- `go-dooray-cli`와 `go-dooray-hub`(agent)가 Dooray API 클라이언트(Client, task, messenger, admin)를 각자 독립적으로 구현하면서 상당 부분이 중복되었다. `go-gitlab-cli`와 agent도 마찬가지로 GitLab API 연동을 각자 구현했다 — 다만 방식이 달랐다: go-gitlab-cli는 공식 라이브러리 `github.com/xanzy/go-gitlab` 위에 얇은 헬퍼(`internal/api`, 1140줄)를 얹었고, agent는 `net/http`로 직접 손으로 구현했다(`internal/gitlabapi`). 세 프로젝트 모두 별도 저장소다(현재는 GitHub `hive-ao` 조직에서 운영하며, 원래 사내 GitLab에서 이관했다).
- 이 저장소는 GitHub `hive-ao` 조직의 비공개 저장소라 `proxy.golang.org` / `sum.golang.org` 같은 공개 Go module proxy·checksum DB로 받을 수 없다. 소비 프로젝트(cli, agent, go-mcp-server)에서 이 SDK를 받으려면 `GOPRIVATE=github.com/hive-ao/*` 설정과 git 인증(로컬은 `gh auth login`/HTTPS 자격증명, CI는 `SDK_GITHUB_TOKEN` 기반 `insteadOf`)이 필요하다.
- dooray 외에 gitlab, 향후 grafana/loki 등 통합 대상이 늘어날 가능성이 있어, 단일 모듈이 아닌 **멀티 모듈 모노레포**로 구성한다. `go-mcp-server`의 `pkg/<lib>`(독립 go.mod) 패턴을 그대로 준용한다.
- `go-mcp-server`는 services와 pkg가 한 저장소 안에 있어 committed relative `replace`가 가능했지만, 이 SDK의 소비자(cli, agent)는 **별도 저장소**이므로 그 방식을 쓸 수 없다. 대신:
  - committed go.mod: 원격 태그 버전을 `require`
  - 로컬 개발: 저장소 3개(sdk, cli, agent)를 형제 디렉터리로 두고 `go.work`(커밋하지 않음)로 로컬 경로를 오버레이
  이 두 가지를 병행한다.

## 저장소 구조

```
go-integrations-sdk/
├── go.work                  # 이 저장소 내부 경로(pkg/auth, pkg/aws, pkg/cloudflare, pkg/coverage, pkg/crypto, pkg/dooray, pkg/ga4, pkg/github, pkg/gitlab, pkg/grafana, pkg/kafka, pkg/slack, pkg/sonarqube, pkg/youtube)만 참조 — 커밋 대상
└── pkg/
    ├── auth/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/auth
    ├── aws/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/aws
    ├── cloudflare/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/cloudflare
    ├── coverage/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/coverage
    ├── crypto/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/crypto
    ├── dooray/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/dooray
    ├── ga4/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/ga4
    ├── github/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/github
    ├── gitlab/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/gitlab
    ├── grafana/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/grafana
    ├── kafka/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/kafka
    ├── slack/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/slack
    ├── sonarqube/
    │   └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/sonarqube
    └── youtube/
        └── go.mod           # module github.com/hive-ao/go-integrations-sdk/pkg/youtube
```

이 `go.work`는 저장소 자신의 하위 경로만 가리키므로 어느 클론에서도 유효하다 — `go-monorepo.md`의 기본 원칙대로 커밋한다. **커밋하지 않는 것은 이것과 별개로, 소비 프로젝트(cli/agent) 쪽에서 이 SDK를 형제 디렉터리로 오버레이할 때 쓰는 로컬 전용 `go.work`다** (아래 "설치·버전 전략" 참고) — 그건 저장소 밖 경로(`../go-integrations-sdk/...`)를 가리켜 클론마다 유효성이 달라지기 때문이다.

`services/` 디렉터리는 두지 않는다 — 이 저장소는 배포되는 바이너리가 없고 라이브러리만 제공한다.

## 컴포넌트 역할과 현재 상태

| 패키지 | 역할 | 상태 |
|---|---|---|
| pkg/auth | Google OIDC(frefins.com Workspace) 로그인 + 무상태 세션 쿠키(HS256 JWT, PKCE, `hd` 검증). gin 핸들러/미들웨어 제공. `coreos/go-oidc/v3` + `golang.org/x/oauth2` 사용 — 다른 pkg와 달리 discovery·JWKS 검증 때문에 외부 의존성이 있다 | 신규 작성 완료 (`go build`/`go vet`/`go test` 통과). 소비자: go-devopsman, go-dashboard — SSO 설계 배경은 ops-console `docs/tasks/20260812-google-oidc-sso.md` 참고 |
| pkg/aws | 공식 `aws-sdk-go-v2`(STS·EC2·ECS·CodeDeploy·ECR·CloudWatch Logs·S3·RDS·SSM·Secrets Manager) 기반 조회 전용 클라이언트(호출자 신원·EC2·ECS 서비스/태스크·CodeDeploy 배포·ECR 리포/이미지/리포 정책·로그 tail·S3 목록·RDS·SSM 파라미터 메타데이터·Secrets Manager 목록/값). 비밀 값은 `GetSecretValue`로 명시적으로 부를 때 그 시크릿 하나만 읽고(SSM 값·S3 본문은 읽지 않는다), 쓰기 호출이 없다. 서비스별 최소 인터페이스로 가짜를 끼워 테스트한다 | 신규 작성 완료 (`go build`/`go vet`/`go test` 통과, 실 AWS 호출 없음). 소비자: go-aws-cli(신규, 바이너리 `aws-ro-cli`) → go-mcp-server(aws-mcp) |
| pkg/cloudflare | 공식 `cloudflare-go/v4`(v4.6.0)의 클라이언트로 조회(존·DNS 레코드·Workers 스크립트·Pages 프로젝트·배포) + DNS 레코드 **추가**(같은 타입·이름이 있으면 거부). 수정·삭제 없음, 라이브러리 타입은 노출하지 않는다 | 신규 작성 완료 (`go build`/`go vet`/`go test` 통과, httptest 검증·실계정 실측 전). 소비자: go-cloudflare-cli(신규) → go-mcp-server(cloudflare-mcp) |
| pkg/coverage | 커버리지 보고서 파서 4종(JaCoCo XML·Cobertura XML·lcov·Go coverprofile, 내용으로 자동 판별)과 경로 정규화·병합·요약, `git diff --unified=0` 텍스트를 받아 바뀐 줄 중 실행 안 된 줄을 계산. 테스트 실행·git 호출은 하지 않는다(입력은 바이트와 diff 텍스트). 외부 의존성 없음 | 신규 작성 완료 (`go build`/`go vet`/`go test` 통과, `testdata/` 형식별 예시 검증). 소비자: go-quality-cli(신규) → go-mcp-server(quality-mcp) |
| pkg/crypto | Google Tink 기반 외부 연동 키(API 토큰·시크릿) 암복호화 — 결정적(AES-SIV)·무작위(AES-GCM), `v1:` 접두. keySource `local`(cleartext, 번들된 개발용 keyset)/`kms`(AWS KMS 봉투암호화 keyset을 `tink-go-awskms`로 직접 언랩) 분기. "우리 인프라" 컬럼 암호화(`go-frefins-sdk`의 `crypto`)와는 별개 — 두 패키지는 서로 의존하지 않는다 | 신규 작성 완료 (`go build`/`go vet`/`go test` 통과). 참고 구현: `frefins-spring-boot2-crypto`(Java). 실사용 소비자 미정 |
| pkg/dooray | Dooray 업무·메신저·멤버·조직·위키·드라이브·어드민 API 클라이언트 + 프로젝트 웹훅(등록·수신 페이로드 파싱). 외부 의존성 없음(순수 표준 라이브러리) | 이관 완료 + 드라이브 신규 작성(`go build`/`go vet`/`go test` 통과), `pkg/dooray/v0.7.0` 태그 발행 완료(2026-09-09). 읽기 전용 엔드포인트는 실 토큰 라이브 검증 완료(실행 중 `/downloads`·`/uploads` 경로 버그 발견·수정) — 쓰기 엔드포인트는 아직 미검증, `docs/tasks/20260908-dooray-drive-sdk.md` 참고 |
| pkg/ga4 | `google.golang.org/api`(`analyticsdata`·`analyticsadmin` v1beta 생성 클라이언트) 기반 조회 전용 Google Analytics(GA4) 클라이언트(계정 요약·속성·메타데이터·보고서·실시간 보고서·호환성 검사). 생성 클라이언트 타입을 공개 API에 노출하지 않는다. 인증은 서비스 계정 키 파일 또는 ADC, 스코프 `analytics.readonly` | 신규 작성 완료 (`go build`/`go vet`/`go test` 통과, httptest 검증·실계정 실측 전). 소비자: go-ga4-cli(신규) → go-mcp-server(ga4-mcp) |
| pkg/github | `google/go-github` 기반 GitHub API 헬퍼(저장소·저장소 수정·브랜치 보호·이슈·PR·PR 변경 파일·PR 댓글·PR 리뷰·라벨·파일 조회·웹훅·워크플로우/액션 조회) | 신규 작성 완료 (`go build`/`go vet` 통과, 테스트 파일 없음). 소비자 후보: go-github-cli(설계 문서 작성, 구현 진행 중) |
| pkg/gitlab | `xanzy/go-gitlab` 기반 GitLab API 헬퍼(프로젝트·그룹·MR·댓글·discussion·파일·브랜치 조회/보호·웹훅 등록·웹훅 파싱·사용자·이벤트·파이프라인/job 조회) | 이관 완료 (`go build`/`go vet` 통과). 소비자 후보: go-gitlab-cli, go-dooray-hub(agent), go-mcp-server(gitlab-webhook-mcp) |
| pkg/grafana | Grafana Alerting 웹훅(컨택트 포인트) 수신 페이로드 파싱(`ParseWebhook`) + 조회 전용 API 클라이언트(대시보드·폴더·데이터소스·Loki 로그 + Prometheus 메트릭·Alerting 조회·Annotations·Tempo 트레이스, 2026-08-23 확장). 외부 의존성 없음(순수 표준 라이브러리) | 이관·신규 작성·확장 완료 (`go build`/`go vet`/`go test` 통과). 소비자: go-grafana-cli, go-mcp-server(grafana-mcp) |
| pkg/kafka | `twmb/franz-go`/`kadm` 기반 조회 전용 Kafka 클라이언트(클러스터·토픽·컨슈머 그룹 메타데이터 + 컨슈머 그룹 미가입 메시지 조회). 터널·프록시는 다루지 않는다 — `Config.BootstrapServers`가 이미 접속 가능한 주소라고 가정한다 | 신규 작성 완료 (`go build`/`go vet`/`go test` 통과). 소비자: go-mcp-server(신규 kafka-mcp) |
| pkg/slack | `slack-go/slack` v0.29.0 기반 Slack 클라이언트(채널·스레드·사용자 조회 + 메시지 송신 + 폴링용 `ListMessagesSince`, 2026-08-23 추가). Socket Mode(수신)·메시지 삭제 없음. slack-go 타입을 공개 API에 노출하지 않는다(v0.x라 마이너 업그레이드가 소비자까지 깨뜨릴 수 있어서) | 신규 작성 완료 (`go build`/`go vet` 통과, 테스트 파일 없음). 소비자: go-mcp-server(신규 slack-mcp, slack-poll-mcp) |
| pkg/sonarqube | 조회 전용 SonarQube 클라이언트 — 자체 설치형(Server)과 Cloud(`sonarcloud.io`·`sonarqube.us`)를 `Type`(비면 URL 호스트로 판별)으로 구분하는 한 클라이언트. 프로젝트·품질 게이트·이슈·지표·파일별 커버리지·미커버 줄·규칙 조회. Cloud는 `Organization` 필수, 심각도는 `impacts`/옛 `severity`를 한 타입으로 정규화. 외부 의존성 없음 | 신규 작성 완료 (`go build`/`go vet`/`go test` 통과, httptest 검증·실인스턴스 실측 전). 소비자: go-sonar-cli(신규) → go-mcp-server(sonarqube-mcp) |
| pkg/youtube | `google.golang.org/api`(`youtube/v3`·`youtubeanalytics/v2`) 기반 YouTube 클라이언트 — 채널·영상·검색 조회, 재개 가능 업로드(기본 private)·영상 수정·썸네일, 재생목록, 댓글 답글, 자막, Analytics 보고서. 채널 소유자의 OAuth 사용자 동의 토큰을 쓰며 토큰 저장은 `TokenStore` 인터페이스(파일 구현은 CLI 몫). 삭제 호출 없음, 오류는 `KindOf`로 auth·quota·not_found·invalid_argument·forbidden 분류 | 신규 작성 완료 (`go build`/`go vet`/`go test` 통과, httptest 검증·실계정 실측 전 — 실제 업로드·수정·댓글은 하지 않았다). 소비자: go-youtube-cli(신규) → go-mcp-server(youtube-mcp) |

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

### pkg/dooray 웹훅 지원 추가

go-dooray-agent가 지금 처리하는 웹훅은 GitLab → agent 방향뿐이고, Dooray가 업무 변경을 외부로 알려주는 반대 방향(Dooray → agent)은 어느 소비 프로젝트에도 구현되어 있지 않았다. `pkg/gitlab`이 `xanzy/go-gitlab`의 `ParseWebhook`을 그대로 쓰는 것과 달리 Dooray는 웹훅 전용 공식 Go SDK가 없어, `hook.go`(훅 등록)·`webhook.go`(수신 페이로드 타입 + `ParseWebhook`)를 새로 작성했다(`docs/apis/Dooray API.md`의 "Project > Hooks" 절 기준, 사용자 확인 2026-07-09).

- `CreateProjectHook(projectID, CreateProjectHookInput)`: `POST /project/v1/projects/{id}/hooks` 래핑. `SendEvents`는 `[]string`으로 열어둬 페이로드 파싱을 아직 지원하지 않는 이벤트(`postParentChanged`/`postMoved`/`project` 타입 3종)도 등록만은 가능하게 했다.
- `ParseWebhook(payload []byte) (HookEventType, any, error)`: 페이로드의 `hookEventType` 필드를 먼저 읽어 9종(`postCreated`/`postTagChanged`/`postWorkflowChanged`/`postDueDateChanged`/`postSubjectChanged`/`postBodyChanged`/`postUserChanged`/`postMilestoneChanged`/`postCommentCreated`)의 구체 타입으로 언마샬링한다. 미지원 이벤트는 에러 반환.
- Dooray 공식 문서의 페이로드 예시에 필드명 대소문자가 불일치하는 지점이 있다(`users.from.member.organizationmemberid`, `postTagChanged.removedtags` — 둘 다 다른 곳은 camelCase). Go `encoding/json`이 태그 불일치 시 대소문자 무시 매칭으로 폴백하는 점을 이용해 정상 camelCase 태그(`organizationMemberId`/`removedTags`)로만 정의했고, 테스트(`webhook_test.go`)로 두 표기 모두 정상 디코딩됨을 확인했다.
- 이 SDK 자체는 HTTP 서버를 두지 않는다(`services/` 없음 원칙과 동일 맥락) — 실제로 엔드포인트를 열고 `ParseWebhook`을 호출하는 것은 소비 프로젝트(go-dooray-agent) 몫이다.

### pkg/gitlab

처음엔 agent의 손수-구현 GitLab 클라이언트(`internal/gitlabapi`, `net/http` 기반)만 이관했으나, go-gitlab-cli가 이미 `xanzy/go-gitlab` 위에 훨씬 넓은 기능(1140줄)을 구현해 프로덕션에서 검증받은 상태임을 확인하고 **`pkg/gitlab` 전체를 xanzy/go-gitlab 기반으로 다시 작성**했다(사용자 확인, 2026-07-09). agent의 손수-구현 버전(client.go, 웹훅 이벤트 타입 event.go)은 폐기했다.

| 파일 | 출처 | 병합 결과 |
|---|---|---|
| client.go | go-gitlab-cli `internal/api/client.go` | `NewClient(host, token, timeoutSeconds) (*gitlab.Client, error)` 그대로 이관 |
| group.go | go-gitlab-cli `internal/api/group.go`(`ListGroups`/`CreateGroup`/`UpdateGroup`) | 그대로 이관. `resolveGroupID`를 이 파일로 이동(project.go와 공유), **캐싱은 제거**(아래 참고). agent의 `FetchGroupMembers`(`/groups/:id/members/all`)를 `GroupsService.ListAllGroupMembers`로 재작성해 추가 |
| project.go | go-gitlab-cli `internal/api/project.go`(`ListProjects`/`GetProject`/`CreateProject`/`UpdateProject`/`MoveProject`) | `GetProject`의 `pid` 파라미터를 `any`로 일반화해 cli의 path 기반 조회와 agent의 숫자 ID 기반 조회(`FetchProject`)를 하나로 통합. agent의 `FetchProject`/`ProjectInfo`는 폐기 |
| user.go | go-gitlab-cli `internal/api/user.go`(`ResolveUserID`) | **캐싱 제거**(아래 참고). agent의 `FindUserByEmail`을 `UsersService.ListUsers(Search:)`로 재작성해 추가 |
| events.go (신규) | agent `internal/gitlabapi`의 `FetchUserEvents` | `UsersService.ListUserContributionEvents`로 재작성 — agent가 쓰던 `GET /users/:id/events`와 정확히 같은 엔드포인트를 xanzy가 감싸고 있어 그대로 대응됨. 반환 타입도 xanzy의 `*gitlab.ContributionEvent`를 그대로 씀 |
| mr.go / comment.go / discussion.go / file.go / protected_branch.go / webhook.go | go-gitlab-cli `internal/api/*.go` | 거의 그대로 이관. `DeleteComment`(comment.go), `DeleteDiscussion`(discussion.go)는 삭제 미제공 정책에 따라 제외. mr.go에 `ReopenMergeRequest`/`ApproveMergeRequest`/`MergeMergeRequest`(신규, 2026-07-13) 추가 — go-gitlab-cli가 원래부터 이 셋을 구현하지 않았던 것을 그대로 이관해 생긴 공백이었음을 사용자 확인 후 채웠다("비자명한 설계 결정" 참고) |
| variable.go (신규, 2026-07-13) | 없음 — xanzy `ProjectVariablesService` 신규 래핑 | `ApplyVariables` — 프로젝트 CI/CD 변수를 선언적으로 적용(webhook/protected_branch와 동일한 idempotent 패턴, 기존 값과 Value/Protected/Masked/VariableType이 모두 같으면 skip). `go-github-cli` 프로젝트를 GitLab에 처음 push했을 때 CI/CD 변수(`SDK_DEPLOY_TOKEN_*`) 누락으로 파이프라인이 실패한 것을 계기로 추가했다(사용자 확인, 2026-07-13) |
| issue.go / issue_comment.go (신규, 2026-07-11) | 없음 — xanzy `IssuesService`/`NotesService`(Issue Notes) 신규 래핑 | mr.go/comment.go 패턴을 그대로 미러링. `ListIssues`/`ListGroupIssues`/`GetIssue`/`CreateIssue`/`UpdateIssue`/`CloseIssue`/`ReopenIssue`(issue.go), `ListIssueComments`/`GetIssueComment`/`CreateIssueComment`/`UpdateIssueComment`(issue_comment.go). `CreateIssueInput`/`UpdateIssueInput`의 `Assignees []string`은 다중 담당자(`AssigneeIDs`)를 지원하도록 각 사용자명을 `ResolveUserID`로 변환한다(사용자 확인, 2026-07-11 — MR은 담당자가 단일이라 대칭이 아님). `ReopenIssue`는 MR에는 없는 기능이지만 이슈는 Close/Reopen 둘 다 필요하다고 확인해 추가했다(사용자 확인, 2026-07-11). 이슈는 diff/파일/라인 컨텍스트가 없어 `discussion.go`(MR 인라인 댓글, position 기반) 대응물을 만들지 않고 flat 댓글(Notes API)만 지원한다. `DeleteIssue`는 삭제 미제공 정책에 따라 제외. 이슈 웹훅은 기존 `webhook.go`의 `ApplyWebhooks`(`WorkItems`/`ConfidentialWorkItems` 필드)가 이미 지원하고 있어 추가 작업 없음, 페이로드 파싱도 mr.go와 동일 원칙(xanzy의 `gitlab.IssueEvent` 직접 사용)으로 SDK가 별도 타입을 두지 않는다 |
| label.go (신규, 2026-07-12) | 없음 — xanzy `LabelsService`(프로젝트)/`GroupLabelsService`(그룹) 신규 래핑 | 라벨 정의 자체(이름/색상/설명/priority) CRUD. `ListProjectLabels`/`ListGroupLabels`/`GetProjectLabel`/`GetGroupLabel`/`CreateProjectLabel`/`CreateGroupLabel`, `UpdateLabelInput`(project/group 공용)/`UpdateProjectLabel`/`UpdateGroupLabel`. go-gitlab-cli의 `internal/cli/label/` 커맨드 요구로 신설(사용자 확인). `DeleteLabel`/`DeleteGroupLabel`은 삭제 미제공 정책에 따라 제외 — xanzy 자체는 두 메서드를 제공하지만 의도적으로 감싸지 않았다 |
| pipeline.go (신규, 2026-07-13; 재시도·취소·로그 조회 추가 2026-07-22) | 없음 — xanzy `PipelinesService`/`JobsService` 신규 래핑 | 처음엔 파이프라인/job **조회 전용**으로 신설했다(`ListProjectPipelines`/`GetPipeline`/`ListPipelineJobs`/`GetJob`, 사용자 확인, 2026-07-13). 이후 사용자가 AI가 파이프라인 상태를 모니터링·복구하다 job 재시도·실패 로그 조회를 GitLab REST API에 curl로 직접 우회하고 있다고 확인해(2026-07-22) `RetryJob`/`GetJobTrace`/`RetryPipelineBuild`를 추가했다. 취소(`CancelJob`/`CancelPipelineBuild`)는 처음엔 위험성이 있다고 판단해 제외했으나, 사용자가 "취소는 재시도로 되돌릴 수 있어 위험하지 않다"고 정정해(2026-07-22) 함께 추가했다 |
| milestone.go / search.go / time_stats.go / commit.go / resource_events.go / release.go (신규, 2026-07-26) | 없음 — xanzy `MilestonesService`/`SearchService`/`timeStatsService`(Issues·MergeRequests 경유)/`CommitsService`/`RepositoriesService.Compare`·`ListTree`/`ResourceLabelEvents`·`ResourceStateEvents`·`ResourceMilestoneEvents`/`ReleasesService` 신규 래핑 | MR 리뷰어 지정 기능이 반복적으로 요청되는데도 매번 개별 이슈로 처리되는 게 비효율적이라는 문제 제기를 계기로, xanzy 전체 서비스(150개 파일)를 훑어 "라이브러리엔 있고 삭제/강제 히스토리 변경/소유권 이동이 아닌" 후보를 추려 사용자에게 일괄 승인받았다(2026-07-26). **mr.go**: `CreateMergeRequestInput`/`UpdateMergeRequestInput`의 단일 `Assignee string`을 `Assignees []string`(다중)으로 교체하고 `Reviewers []string`, `MilestoneID int`를 추가했다 — xanzy는 `AssigneeIDs`/`ReviewerIDs`를 이미 갖고 있었는데 SDK가 감싸지 않았던 공백이었다. 하위 호환 없이 breaking change로 처리했다(같은 작업에서 go-gitlab-cli도 함께 갱신하므로 이중 필드로 유지할 이유가 없음). **milestone.go**: List/Get/Create/Update, `DeleteMilestone`은 제외(닫기로 대체). **search.go**: `SearchInput{ProjectPath, Group}`으로 프로젝트/그룹/전역 스코프를 통일. **time_stats.go**: `TimeTrackingEntity`(issue/merge_request)로 이슈·MR의 시간 추적 API를 하나로 통일. **commit.go**: 목록/조회/비교(`Compare`)/댓글/상태(`CommitStatus`) — `SetCommitStatus`는 외부 CI가 커밋에 상태를 보고하는 용도. **resource_events.go**: 라벨/상태/마일스톤 변경 이력 조회 전용(감사용, 생성/수정 엔드포인트 자체가 없음). **release.go**: List/Get/Create/Update. `CreateRelease`가 존재하지 않는 태그를 자동 생성하는 부작용을 doc comment에 명시했다. `DeleteRelease`는 제외. **file.go 확장**: `ListRepositoryTree` 추가. 제외한 후보(Todo, Issue Links, Award Emoji, Draft Notes, MR Rebase, 이슈 이동)는 각각 우선순위 낮음(Todo/Links/Emoji), 강제 히스토리 변경(Rebase), 소유권 변경의 모호성(이슈 이동)을 이유로 사용자가 보류했다 |
| mr.go — `ListGroupMergeRequestsInput`에 `Scope`/`UpdatedAfter`/`UpdatedBefore` 추가, pipeline.go — `PlayJob` 추가 (2026-08-09) | 없음 — xanzy `MergeRequestsService`/`JobsService`의 기존 필드·메서드를 추가로 노출 | go-devopsman이 `internal/gitlab`(net/http 손수 구현, GitLab 그룹 파이프라인 모니터·MR 목록 기능)을 이 SDK로 전환하려다 발견한 공백. **mr.go**: 그룹 전체 MR 조회는 `scope=all`이 없으면 GitLab이 기본값(`created_by_me`)으로 응답을 좁혀버려 SDK 전환 시 조회 범위가 줄어드는 회귀가 생긴다 — `ListGroupMergeRequests`(project 스코프의 `ListMergeRequests`엔 이미 있던 `UpdatedAfter`와 대칭으로 `UpdatedBefore`도 함께) 추가. **pipeline.go**: `RetryJob`/`CancelJob`은 있는데 수동(`when: manual`) 잡 실행(`PlayJob`)만 빠져 있어 추가했다(사용자 확인, 2026-08-09) |

**웹훅 이벤트 파싱**: agent가 손수 만든 `Project`/`PushEvent`/`MergeRequestEvent` 등(구 `event.go`)은 전부 폐기했다 — `xanzy/go-gitlab`이 이미 `PushEvent`/`MergeEvent`/`PipelineEvent`/`IssueEvent`/`WikiPageEvent` 등과 `EventType` 상수, `gitlab.ParseWebhook`/`gitlab.ParseHook` 디스패처를 제공하므로 agent는 이 SDK 전환 시 xanzy의 타입을 직접 쓰면 된다. `webhook.go`에 `ParseHook(eventType, payload) (any, error)`도 추가했다(2026-07-12) — xanzy의 `gitlab.ParseHook`을 그대로 위임하는 pass-through로, go-mcp-server의 `gitlab-webhook-mcp`가 xanzy를 직접 import하지 않고 이 SDK를 거치도록 하기 위해서다("비자명한 설계 결정" 참고). 검증(`X-Gitlab-Token` 비교)은 여전히 감싸지 않는다.

**캐싱 제거**: go-gitlab-cli의 `ResolveUserID`/`resolveGroupID`는 원래 `internal/cache`(로컬 파일 캐시, go-gitlab-cli 전용 패키지)에 의존했다. SDK가 특정 소비 프로젝트의 캐시 구현에 의존할 수 없으므로, SDK 버전은 캐싱 없이 매번 API를 호출한다. go-gitlab-cli가 이 SDK로 전환할 때는 자신의 `internal/cache`로 SDK 호출을 감싸는 얇은 래퍼를 유지해야 한다(캐싱 자체를 잃으면 안 됨 — 조회 성능에 영향).

**의존성 경고**: `github.com/xanzy/go-gitlab`은 deprecated 상태이며 공식적으로 `gitlab.com/gitlab-org/api/client-go`로 이전을 권고한다. go-gitlab-cli가 이미 xanzy 버전(v0.108.0)에 고정되어 있어 이 SDK도 동일 버전으로 맞췄다 — 마이그레이션은 go-gitlab-cli와 SDK가 함께 진행해야 하는 별도 작업으로 남겨둔다.

### pkg/github 신설

향후 소비 프로젝트(go-github-cli, 아직 미생성)를 위해 신설했다. `pkg/gitlab`처럼 이관할 기존 코드가 없다 — 형제 저장소(go-dooray-agent, go-dooray-cli, go-gitlab-cli, go-git-multi-cli, go-devopsman, ops-console, go-dashboard, go-mcp-server, go-claude-cli) 전수 확인 결과 GitHub API 연동 코드가 전무해 전부 신규 작성했다(사용자 확인, 2026-07-11). 상세 계획은 `docs/work-20260711.md`(2번째 절) 참고.

- 기반 라이브러리는 `google/go-github/v69 v69.2.0`으로 고정했다 — 지식 컷오프에 너무 가깝지 않은 안정 버전(사용자 확인). `xanzy/go-gitlab`과 달리 deprecated 경고는 없다.
- **함수 인자 순서가 `pkg/gitlab`과 다르다**: `pkg/gitlab`은 `client *gitlab.Client`가 첫 인자지만, `pkg/github`은 모든 함수가 `ctx context.Context`를 첫 인자로, `client *github.Client`를 두 번째 인자로 받는다. go-github의 모든 API 호출이 `ctx`를 요구하는 관례를 그대로 따른 결과다(xanzy/go-gitlab은 `ctx`를 요구하지 않음).
- client.go: `NewClient(token string, timeoutSeconds int) (*github.Client, error)`. 공개 github.com 전용으로 단순화 — GitHub Enterprise(자체 호스팅) baseURL 파라미터는 넣지 않는다(사용자 확인, YAGNI — `pkg/gitlab`의 host 파라미터는 사내 GitLab 전용이라 필수였지만 GitHub는 다름). 빈 토큰만 에러로 취급한다.
- repo.go: `ListRepos`(조직/사용자/인증된 사용자 범위)/`GetRepo`/`CreateRepo`/`UpdateRepo`(신규, 2026-07-12 — `Repositories.Edit` 래핑, `UpdateIssueInput`과 동일하게 포인터 필드로 부분 수정 지원). GitHub REST API(`PATCH /repos/{owner}/{repo}`)에 실제로 존재하는 엔드포인트라 `pkg/gitlab`의 `UpdateProject`와 대칭이다 — 처음엔 범위에서 빠져 있었으나, go-github-cli 설계 중 "API가 없어서 못 만드는 것"과 "API는 있는데 안 만든 것"을 구분하는 과정에서 후자로 확인되어 뒤늦게 추가했다(사용자 확인, 2026-07-12).
- issue.go / issue_comment.go: `pkg/gitlab`의 동명 파일과 대칭 — `ListIssues`/`GetIssue`/`CreateIssue`/`UpdateIssue`/`CloseIssue`/`ReopenIssue`, `ListIssueComments`/`GetIssueComment`/`CreateIssueComment`/`UpdateIssueComment`. GitHub의 Issue Comments API는 시스템 이벤트(라벨 변경 등)를 별도 Timeline API로 분리해두어 `pkg/gitlab`의 `IncludeSystem` 필터에 대응하는 것이 없다. 담당자는 GitHub API가 사용자명을 그대로 받아(`Assignees []string`), `pkg/gitlab`처럼 `ResolveUserID`로 숫자 ID 변환하는 과정이 필요 없다.
- pr.go: `ListPullRequests`/`GetPullRequest`/`CreatePullRequest`/`UpdatePullRequest`/`ClosePullRequest` — `pkg/gitlab`의 mr.go와 대칭. `ReopenPullRequest`/`MergePullRequest`(신규, 2026-07-13) 추가 — mr.go와 동시에 채운 공백("비자명한 설계 결정" 참고). PR 승인은 별도 함수를 두지 않는다 — GitHub REST API가 승인을 "APPROVE 이벤트로 리뷰 제출"로 표현해 pr_review.go의 `CreateReview(Event: "APPROVE")`가 이미 담당한다.
- pr_diff.go (신규, 2026-07-12): `ListPullRequestFiles` — PR 변경 파일 목록 조회. `go-github`의 `CommitFile`이 `Patch`(파일별 unified diff)를 이미 포함해, `pkg/gitlab`의 discussion.go처럼 `diff_refs`를 별도로 조회할 필요가 없다. go-github-cli 설계(`go-github-cli/docs/design.md`) 과정에서 `mr diff`에 대응하는 기능이 없다는 갭이 확인되어 추가했다(사용자 확인).
- file.go (신규, 2026-07-12): `GetFileContent` — 저장소 파일의 디코딩된 내용 조회, `pkg/gitlab/file.go`와 대칭(`FileContent{Path,Ref,Content}` 동일 구조). 파일 쓰기는 감싸지 않는다. go-github-cli의 `file get`(`mr diff`+`file get` 조합의 AI 코드리뷰 워크플로우)에 대응하기 위해 추가했다.
- pr_comment.go: GitHub는 PR을 이슈로도 취급해 대화형 댓글이 Issues API를 공유한다 — `ListPullRequestComments`/`GetPullRequestComment`/`CreatePullRequestComment`/`UpdatePullRequestComment`는 issue_comment.go의 동명 함수를 그대로 위임 호출한다.
- pr_review.go: `pkg/gitlab`의 discussion.go(diff 위치 기반 인라인 댓글)와 대응 — `ListReviewComments`, `CreateReview`(라인 지정 인라인 댓글 포함). discussion.go와 달리 커스텀 결과 타입을 만들지 않고 go-github의 `*github.PullRequestComment`/`*github.PullRequestReview`를 그대로 반환한다 — go-github의 타입이 이미 Path/Line/Body를 평평하게 노출해 discussion.go처럼 xanzy의 중첩 discussion 구조를 감쌀 필요가 없었다.
- label.go (신규, 2026-07-12): 라벨 정의 자체(이름/색상/설명) 조회/생성/수정 — `ListLabels`/`GetLabel`/`CreateLabel`/`UpdateLabel`. go-github-cli의 라벨 커맨드 요구를 예상해 `pkg/gitlab/label.go`(같은 날 신설)와 짝을 맞춰 추가했다(사용자 확인). GitHub 라벨은 저장소 단위로만 존재해 `pkg/gitlab`의 그룹 라벨 개념이 없고, GitLab 라벨의 `priority`(이슈보드 정렬용) 필드에 대응하는 것도 없다 — 두 필드 모두 넣지 않았다. `UpdateLabelInput.NewName`으로 이름 변경까지 겸한다(GitHub `EditLabel`이 이름 변경도 같은 엔드포인트로 처리). `DeleteLabel`은 삭제 미제공 정책에 따라 제외.
- webhook.go: `ApplyWebhooks`(저장소 웹훅 선언적 등록, `pkg/gitlab`과 동일 패턴) + `ValidateAndParseWebhook(r *http.Request, secret string) (any, error)`. GitHub 웹훅은 HMAC 서명 검증(`X-Hub-Signature-256`)이 필수라 `go-github`의 `ValidatePayload`+`ParseWebHook`을 한 번에 묶는 실질적인 조합 가치가 있다(사용자 확인, 2026-07-11). `pkg/gitlab`도 2026-07-12부터 `ParseHook`으로 페이로드 파싱은 감싸지만, GitLab의 `X-Gitlab-Token`은 단순 문자열 비교라 검증까지 묶는 이득이 없어 검증은 호출자 몫으로 남겨뒀다 — 두 패키지의 차이는 "파싱을 감싸는지"가 아니라 "검증까지 함께 묶는지"다.
- protected_branch.go (신규, 2026-07-12): `ApplyProtectedBranches` — `pkg/gitlab/protected_branch.go`와 대응하지만 GitHub의 브랜치 보호 모델(`ProtectionRequest`)이 GitLab의 push/merge 접근 레벨과 구조가 달라 1:1로 이식하지 않았다. `ProtectedBranchInput`은 PR 필수 여부·필요 승인 수·관리자 강제 적용·강제 푸시/삭제 허용 중심으로 재설계했다. GitHub의 `UpdateBranchProtection`은 PUT로 전체 설정을 덮어써 GitLab처럼 해제 후 재설정할 필요가 없다. go-github-cli 설계 중 "브랜치 보호가 범위 밖인 이유가 API 부재인지 미구현인지" 사용자가 재확인을 요청해 `UpdateRepo`와 같은 패턴(API는 있는데 미구현)임이 드러나 추가했다(사용자 확인, 2026-07-12).
- workflow.go (신규, 2026-07-13; 재시도·취소·로그 URL 조회 추가 2026-07-22): 없음 — go-github `ActionsService` 신규 래핑. 처음엔 GitHub Actions **조회 전용**으로 신설했다(`ListWorkflows`/`ListWorkflowRuns`(레포 전체 실행 이력, `ActionsService.ListRepositoryWorkflowRuns` 사용 — 특정 워크플로우로 좁히는 `ListWorkflowRunsByID`/`ByFileName`은 범위에서 제외)/`GetWorkflowRun`/`ListWorkflowJobs`/`GetWorkflowJob`, 사용자 확인, 2026-07-13 — `pkg/gitlab`의 pipeline.go(같은 요청으로 동시 신설)와 대칭이지만, GitHub는 "워크플로우 정의(Workflow)"와 "실행(WorkflowRun)"이 분리되어 있어 GitLab의 파이프라인보다 한 단계 더 있다). 이후 `pkg/gitlab/pipeline.go`와 같은 이유로(2026-07-22) `RerunWorkflowJob`/`GetWorkflowJobLogsURL`/`RerunFailedWorkflowJobs`/`CancelWorkflowRun`을 추가했다. `GetWorkflowJobLogsURL`은 `go-github`의 `GetWorkflowJobLogs`가 로그 내용을 직접 안 주고 presigned URL로의 302 리다이렉트만 돌려주는 API 특성을 그대로 반영해, SDK도 URL만 반환하고 별도로 내용을 내려받지 않는다(사용자 확인, 2026-07-22) — `pkg/gitlab`의 `GetJobTrace`(문자열 내용 반환)와 반환 형태가 다른 이유다. `CancelWorkflowRun`은 GitHub Actions에 job 단위 취소 엔드포인트가 없어 항상 run 단위다 — `pkg/gitlab`의 `CancelJob`(job 단위)/`CancelPipelineBuild`(파이프라인 단위) 둘 다에 대응한다.
- 범위 밖: GitHub Actions **트리거**·아티팩트·전체 로그(zip) 다운로드(job 단위 재시도·취소·로그 URL 조회는 workflow.go가 지원), Release, Organization/Team 관리, `Delete*`류 전부(삭제 미제공 정책). go-github-cli 요구사항이 구체화되면 별도 작업으로 추가한다.
- secret.go (신규, 2026-07-13): 없음 — go-github `ActionsService`의 Secrets 엔드포인트 신규 래핑. `ApplySecrets` — 저장소 Actions Secret을 `GetRepoPublicKey`로 받은 공개키로 `golang.org/x/crypto/nacl/box.SealAnonymous` 암호화해 `CreateOrUpdateRepoSecret`(upsert)로 등록한다. `pkg/gitlab`의 `ApplyVariables`(같은 날 신설)와 동기 요구사항이지만, GitHub Secrets API는 값을 절대 평문으로 돌려주지 않아 기존 값과 비교할 방법이 없다 — `ApplyWebhooks`/`ApplyVariables`처럼 변경분만 갱신하지 못하고 매번 재암호화해 덮어쓴다(사용자가 Secrets/Variables 중 Secrets를 선택, 2026-07-13 — 민감한 토큰 값이 목적이라 평문 저장되는 Variables보다 적합).

### pkg/grafana 신설

go-dooray-agent가 이미 `internal/grafana`에 Grafana Alerting 웹훅 처리를 구현해 두고 있었다(수신 → dedup → DB 저장 → Dooray 알림 → Loki 로그 enrich). 이 중 `pkg/dooray`의 웹훅 지원과 같은 성격 — 페이로드 타입 + 파싱 함수 — 만 신규로 SDK에 이관했다(사용자 확인, 2026-07-10).

- `GrafanaWebhook`/`Alert`: agent의 `internal/grafana/webhook.go`에 있던 타입을 그대로 이관. Grafana Alerting의 Prometheus Alertmanager 호환 웹훅 포맷이다.
- `ParseWebhook(payload []byte) (*GrafanaWebhook, error)`: agent의 `internal/grafana/handler.go`가 `ServeHTTP` 안에서 인라인으로 하던 형식 검증(status가 firing/resolved인지, alerts가 비어있지 않은지)을 SDK 함수로 흡수했다. Grafana 웹훅 엔드포인트는 보통 무인증이라, 이 검증으로 무관한 요청을 파싱 단계에서 걸러낼 수 있다.
- `pkg/dooray/webhook.go`와 달리 이벤트 타입 분기가 없다 — Dooray는 `hookEventType`에 따라 9종의 서로 다른 페이로드 모양이 오지만, Grafana Alerting 웹훅은 단일 페이로드 모양(`alerts[]` 안에 상태별 alert들이 묶여 온다)이라 `ParseWebhook`이 곧바로 구조체 하나를 반환한다.
- agent의 `processor.go`/`enricher.go`/`explore.go`/`store/grafana.go`(dedup, DB 저장, 알림 큐, Loki 로그 enrich, Explore 딥링크 생성)는 이관하지 않았다 — agent 고유 비즈니스 로직이고, 이 SDK는 HTTP 서버·저장소를 두지 않는다는 기존 원칙(`services/` 없음)과 같은 맥락이다.
- Grafana 쪽에 컨택트 포인트(웹훅 URL)를 등록하는 API 호출은 이 SDK에 없다 — go-dooray-agent도 이를 API로 등록하지 않고 Grafana UI/provisioning으로 수동 설정하는 방식이라, `pkg/dooray/hook.go`의 `CreateProjectHook` 같은 등록 함수를 대응시킬 근거가 없었다.
- go-dooray-agent가 실제로 이 SDK의 `pkg/grafana`를 쓰도록 전환하는 작업(handler.go가 자체 파싱 대신 `grafana.ParseWebhook`을 호출하도록 변경)은 이번 범위에 포함하지 않았다(사용자 확인, 2026-07-10) — 이 저장소 안의 코드만 완성된 상태다.

### pkg/grafana 조회 전용 API 클라이언트 추가 (2026-07-19)

Grafana CLI/MCP를 그대로 붙여 쓸 때의 위험성(쓰기·삭제·alerting 관리·incident 생성 도구가 조회 도구와 한 서버에 묶여 있고, 범용 API 패스스루까지 있어 소비 서비스가 원하지 않아도 넓은 권한을 갖게 되는 문제)을 사용자와 논의한 결과, 호출 가능한 범위 자체를 좁힌 SDK 래퍼로 대응하기로 했다(사용자 확인, 2026-07-19). 상세 논의·결정 과정은 `docs/work-grafana-readonly-client-20260719.md` 참고.

- `client.go`/`error.go`: `NewClient(host, token string, timeoutSeconds int) *Client` (서비스 계정 토큰 Bearer 인증), `pkg/dooray/client.go`의 `doHTTP`/`APIError` 패턴을 그대로 재사용.
- `dashboard.go`: `ListDashboards(query string)`(`GET /api/search`), `GetDashboard(uid string)`(`GET /api/dashboards/uid/:uid`).
- `folder.go`: `ListFolders()`, `GetFolder(uid string)`.
- `datasource.go`: `ListDatasources()`, `GetDatasource(uid string)` — Grafana API가 `secureJsonData`를 응답에서 이미 제외하므로 시크릿 노출 위험이 없다.
- `query.go`: `QueryLokiRange`/`QueryLoki`/`ListLokiLabels`/`ListLokiLabelValues` — Grafana의 범용 쿼리 실행기(`/api/ds/query`, datasource UID + 임의 쿼리 바디를 받아 어떤 타입의 datasource든 실행 가능)가 아니라 **Loki 전용 프록시 경로**(`/api/datasources/proxy/uid/:uid/loki/api/v1/...`)만 호출한다. Loki 자체 HTTP API의 조회 엔드포인트 그대로이며, Loki의 쓰기 엔드포인트(`/loki/api/v1/push`)는 함수로 만들지 않아 로그를 쓰거나 지우는 경로 자체가 SDK 안에 없다. Prometheus는 이번 범위에서 제외 — 사용자가 "로키(로그)가 빠지면 안 된다"고 명시해 Loki만 우선 포함했다.
- alerting 규칙/라우팅, incident, annotation, datasource/dashboard 쓰기는 전부 제외했다 — 실제 온콜에 영향을 주거나 상태를 변경하는 도구는 이 SDK가 다루지 않는다는 원칙을 조회 전용 클라이언트에도 그대로 적용했다.

## 설치·버전 전략

- `pkg/dooray`, `pkg/github`, `pkg/gitlab`, `pkg/grafana`, `pkg/kafka`, `pkg/slack`는 각각 독립 go.mod → 독립 버전 태그(`pkg/dooray/vX.Y.Z`, `pkg/github/vX.Y.Z`, `pkg/gitlab/vX.Y.Z`, `pkg/grafana/vX.Y.Z`, `pkg/kafka/vX.Y.Z`, `pkg/slack/vX.Y.Z`)로 관리한다. 소비 프로젝트는 필요한 서브모듈만 받는다 (go-dooray-cli는 `pkg/dooray`만, go-dooray-hub(agent)는 dooray/gitlab/grafana 후보, go-gitlab-cli는 `pkg/gitlab`만, go-github-cli는 `pkg/github`만, go-kafka-cli는 `pkg/kafka`만, go-slack-cli는 `pkg/slack`만).
- 소비 프로젝트의 committed go.mod에는 원격 태그 버전을 `require`한다.
- 로컬 개발 중에는 `go-integrations-sdk`와 소비 프로젝트(go-dooray-cli, go-dooray-hub, go-gitlab-cli)가 같은 상위 디렉터리(`devtools/`)의 형제 폴더라는 점을 이용해 `go.work`로 로컬 경로를 오버레이한다. 이 오버레이용 `go.work`는 개인 개발 환경 전용이며 커밋하지 않는다(이 저장소 자신의 `go.work`와는 별개 — "저장소 구조" 참고).
- private GitHub 저장소이므로 `GOPRIVATE=github.com/hive-ao/*`가 로컬 env와 CI 양쪽에 필요하다. git 인증은 로컬은 `gh auth login`(또는 HTTPS 자격증명)을 그대로 쓰고, CI는 로컬 자격증명이 없으므로 hive-ao 저장소 read 권한 토큰(`SDK_GITHUB_TOKEN`)으로 `git config --global url."https://x-access-token:${SDK_GITHUB_TOKEN}@github.com/hive-ao/".insteadOf "https://github.com/hive-ao/"`를 설정한다. GitHub Actions의 기본 `GITHUB_TOKEN`은 다른 private 저장소를 읽지 못하므로 별도 토큰이 필요하다.
- 이 저장소 자신의 CI는 GitHub Actions(`.github/workflows/ci.yml`)이며 `push`/`pull_request`마다 `pkg/auth pkg/crypto pkg/dooray pkg/ga4 pkg/github pkg/gitlab pkg/grafana pkg/kafka pkg/slack` 전부에 `go vet`·`go test`·`go build`를 셸 `for` 루프로 돈다(`Makefile`의 `PKGS`와 같은 목록 — 모듈을 추가하면 두 곳을 함께 갱신한다). 이 저장소는 다른 hive-ao private 모듈을 참조하지 않으므로 `SDK_GITHUB_TOKEN`·`GOPRIVATE` 설정이 필요 없다.

## 현재 구현 한계

- `pkg/crypto`는 신규 작성 완료(`go build`/`go vet`/`go test` 통과), 버전 태그는 아직 찍지 않았다. 실사용 소비 프로젝트가 아직 없어 KMS 키 소스 경로(`KeySourceKMS`)는 단위 테스트로만 검증했고 실제 AWS KMS 호출로는 검증하지 않았다 — 첫 소비 프로젝트가 정해지면 그 배선에서 검증한다. 상세 계획·Java 참고 구현과의 대응관계는 `docs/work-20260823-crypto-external-keys.md` 참고.
- `pkg/dooray`, `pkg/gitlab` 코드 이관과 `go build`/`go vet`/`go test` 검증까지 완료했고, 각각 `pkg/<name>/vX.Y.Z` 태그로 발행되어 있다.
- `pkg/dooray`의 드라이브(Drive) API(2026-09-08 신규, `v0.7.0`)는 읽기 전용 엔드포인트를 실 Dooray 토큰(DEV 프로젝트)으로 라이브 검증했다 — 그 과정에서 `DownloadFile`/`UploadFile`/`UpdateFileContent`가 실제로는 항상 404였던 버그(파일-api 호스트의 실제 경로에 `/downloads`·`/uploads` 세그먼트가 있는데 빠져 있었음)를 발견해 수정했다. 멀티파트 업로드 폼 필드명(`file`로 가정)은 여전히 미검증 — 업로드·이름변경·이동·복사·폴더생성·공유링크 같은 쓰기 엔드포인트는 실 토큰 쓰기 테스트를 아직 하지 않았다(사용자가 지금은 보류하기로 결정, 재개 시점 미정). `docs/tasks/20260908-dooray-drive-sdk.md`의 "라이브 테스트 결과" 확인 전엔 CLI/MCP의 쓰기 경로를 신뢰하지 않는다. go-dooray-cli의 `go.mod`가 오래전부터 `v0.3.0`에 멈춰 있어(2026-08-22 이후 그 저장소 CI가 계속 실패 중이었음) `v0.7.0`으로 갱신하며 함께 복구했다.
- `pkg/grafana`는 웹훅 파싱 + 조회 전용 API 클라이언트(대시보드/폴더/데이터소스/Loki/Prometheus/Alerting/Annotations/Tempo) 작성 완료(`go build`/`go vet`/`go test` 통과), `pkg/grafana/v0.3.0` 태그 발행 완료(2026-08-23, Prometheus/Alerting/Annotations/Tempo 확장분 포함). go-dooray-agent가 웹훅 파싱 부분을 실제로 사용하도록 전환하는 작업은 아직 하지 않았다 — agent의 `internal/grafana/handler.go`는 여전히 자체 파싱 로직을 쓴다. 조회 전용 클라이언트의 실사용 소비 프로젝트는 go-mcp-server(grafana-mcp)다.
- `pkg/github`는 신규 작성 완료(`go build`/`go vet` 통과, 테스트 파일 없음), `pkg/github/v0.1.0` 태그 발행 완료(2026-07-12). 소비 프로젝트 go-github-cli가 설계 문서(`go-github-cli/docs/design.md`) 단계에서 구현으로 넘어가는 중이라 실사용 검증은 아직 진행 중이다 — 구현 과정에서 API 형태가 바뀔 수 있다.
- `pkg/kafka`(조회 전용 Kafka 클라이언트)와 `pkg/slack`(Slack 송신·조회 클라이언트)은 신규 작성 완료(`go build`/`go vet`/`go test` 통과, `pkg/slack`은 테스트 파일 없음), 각각 `pkg/kafka/v0.1.0`·`pkg/slack/v0.1.0` 태그 발행 완료(2026-08-23). 소비 프로젝트는 go-mcp-server의 신규 kafka-mcp/slack-mcp가 감싸는 go-kafka-cli/go-slack-cli이며, 둘 다 아직 실제 Kafka 브로커·Slack 봇 토큰으로 검증하지 않았다 — 지금까지는 연결 실패 경로만 확인했다.
- 소비 프로젝트(go-dooray-cli, go-dooray-hub, go-gitlab-cli) 쪽 go.mod 전환·기존 코드(`internal/dooray`, `internal/gitlabapi`, `internal/gitlab`, `internal/adminapi`, go-gitlab-cli의 `internal/api`) 제거는 아직 하지 않았다 — 각 프로젝트에서 별도로 진행한다.
- 그 전환 작업 때 반영해야 할 것:
  - go-dooray-agent: 폐기된 Dooray 메서드(`FetchProject`→`GetProject`, `FetchProjectTags`→`FetchAllProjectTags`, `CreateTask`→`CreatePost`, `PostComment`→`CreatePostComment`, `FetchChannels`→`ListMessengerChannels`, `SendDM`/구`SendChannelMessage`→`SendDirectMessage`/신`SendChannelMessage`)를 새 이름으로 변경. GitLab 쪽도 손수-구현 타입(`internal/gitlabapi.User` 등)을 xanzy 타입으로 교체하고, 웹훅 핸들러(`internal/webhook`)를 xanzy의 `ParseWebhook`/`PushEvent` 등으로 교체. Grafana 쪽은 `internal/grafana/webhook.go`(타입)를 제거하고 `handler.go`가 `pkg/grafana.ParseWebhook`을 호출하도록 변경.
  - go-gitlab-cli: `internal/api`를 `pkg/gitlab` 호출로 교체. `ResolveUserID`/`resolveGroupID`의 캐싱을 SDK 밖(자신의 `internal/cache`로 SDK 호출을 감싸는 방식)으로 유지. `DeleteComment`/`DeleteDiscussion`을 쓰던 `comment/delete.go`/`discussion/delete.go` 커맨드는 SDK가 제공하지 않으므로 별도 처리 필요(CLI 자체에서 xanzy를 직접 호출하도록 남기거나, 삭제 커맨드 자체를 재검토).

## 비자명한 설계 결정

- **MR/PR 병합(Merge) 실행을 뒤늦게 추가한 이유**(2026-07-13): 원래 `pkg/gitlab/mr.go`와 `pkg/github/pr.go` 둘 다 Merge/Squash/Rebase 실행 API를 감싸지 않았고, `docs/design.md`엔 "mr.go도 감싸지 않으므로 대칭을 유지했다"는 순환적인 이유만 적혀 있었다. 사용자가 "왜 의도적으로 제외됐는지, 삭제도 아닌데"라고 재확인을 요청해 근원을 추적한 결과, `pkg/gitlab/mr.go`가 그대로 이관해 온 go-gitlab-cli의 `internal/api`가 애초에 `mr merge`를 구현한 적이 없었고(이유 미기록 — `mr delete`를 막은 이유는 go-gitlab-cli의 design.md에 상세히 남아 있지만 merge 미구현 이유는 없다), 그 공백이 SDK 이관 때 그대로 유지된 뒤 pr.go 작성 시 "대칭 유지"라는 명분으로 재생산된 것임이 드러났다. 즉 삭제(Delete)처럼 `CLAUDE.md`에 명시된 의도적 정책이 아니라 근거 없이 답습된 공백이었다(사용자 확인). `pkg/gitlab/mr.go`에 `ReopenMergeRequest`/`ApproveMergeRequest`/`MergeMergeRequest`, `pkg/github/pr.go`에 `ReopenPullRequest`/`MergePullRequest`를 추가해 채웠다. GitHub 쪽 승인은 REST API 자체가 "APPROVE 이벤트로 리뷰 제출"로 표현하므로 pr_review.go의 `CreateReview`가 이미 담당하고 있어 별도 함수를 만들지 않았다.
- `doHTTP`를 공유 헬퍼로 유지하는 이유: `AdminClient`가 일반 `Client`와 다른 host/token을 쓰지만 응답 처리(>=400 응답을 `APIError`로 변환)는 동일해야 하기 때문이다 (cli `client.go` 기존 주석 근거).
- pacing은 opt-in이어야 한다: cli는 대화형 단발 명령 실행이라 페이싱이 불필요하고, agent는 메신저 대량 발송 시에만 필요하다. 기본값 off, `WithSendPacing` 류의 옵션으로만 활성화한다.
- `pkg/gitlab`은 xanzy/go-gitlab 기반으로 만들기로 했다: go-gitlab-cli가 이미 이 라이브러리로 1140줄의 검증된 기능을 갖고 있어서, agent 방식(손수 구현)으로 통일하려면 go-gitlab-cli를 통째로 재작성해야 하는 반면, xanzy 기반으로 통일하면 go-gitlab-cli는 거의 그대로 옮기고 agent의 4개 메서드만 재작성하면 되기 때문이다(사용자 확인, 2026-07-09).
- **삭제(Delete) 기능은 제공하지 않는다** — 이 저장소 고유의 지침(`CLAUDE.md` 참고). cli에서 이관했던 `DeletePostComment`/`DeleteWikiPage`/`DeleteWikiComment`와 그 기반이던 `client.go`의 `delete` 헬퍼를 제거했다. 삭제가 필요한 소비 프로젝트는 자체적으로 처리한다.
- **`go-dooray-cli`를 이 저장소의 `services/`로 편입하지 않는다**: 이 SDK는 `go-dooray-cli` 외에 `go-dooray-hub`(agent)도 함께 소비하는 공용 라이브러리다. CLI를 SDK 저장소 안으로 옮기면 두 소비자의 서로 다른 릴리스 주기(라이브러리 버전 태그 vs 애플리케이션 배포)가 한 저장소에 묶이고, hub는 SDK만 필요한데 CLI 코드까지 딸려오게 된다. "저장소 구조"에서 이미 밝힌 "`services/` 디렉터리는 두지 않는다"는 결정과 같은 맥락이다(사용자 확인, 2026-07-09).
- **`go-dooray-cli`와 `go-gitlab-cli`도 서로 모노레포로 묶지 않는다**: 두 CLI는 구조가 거의 동일하지만(Cobra + 에이전트 모드 + config 우선순위 패턴 공유) 서로 코드를 공유하지 않고 각자 이 SDK만 독립적으로 참조한다. 설치 경로·바이너리명·설정 파일 위치도 다른 완전히 독립된 배포물이라, 합쳤을 때 이득(저장소 하나로 관리)보다 잃는 것(독립 릴리스 태그, 저장소별 CI, 한쪽만 쓰는 사용자의 클린한 clone)이 크다고 판단했다. 컨벤션을 공유하고 싶다면 저장소 통합 대신 공통 CLI 골격을 이 SDK처럼 별도 패키지로 뽑는 방향이 낫다(사용자 확인, 2026-07-09).
- **`pkg/gitlab`에 `ParseHook`을 뒤늦게 추가한 이유**(2026-07-12): 처음엔 "웹훅 페이로드 파싱은 이 패키지가 담당하지 않는다"고 못박아뒀다(위 "웹훅 이벤트 파싱" 참고, xanzy가 이미 잘 제공하므로 얇은 pass-through는 실익이 없다는 판단). 그런데 go-mcp-server의 `gitlab-webhook-mcp`가 `xanzy/go-gitlab`을 직접 import하고 있는 걸 두고, 사용자가 "외부 라이브러리 파싱 로직이 여러 소비 서비스에 흩어지지 않고 SDK 한 곳에서만 검증·통제되게 하고 싶다"(보안 경계 목적)는 이유로 재검토를 요청했다. 다만 `pkg/github`의 `ValidateAndParseWebhook`처럼 검증까지 함께 묶지는 않기로 했다 — GitHub는 HMAC 서명 검증이라 묶는 데 실질적 가치가 있지만, GitLab의 `X-Gitlab-Token`은 단순 문자열 비교라 묶어도 얻는 게 없기 때문이다(사용자가 두 옵션 중 "ParseHook만 얇은 래퍼"를 선택, 2026-07-12). 즉 이 결정의 핵심은 "코드 재사용"이 아니라 "어느 저장소가 xanzy를 직접 depend하느냐"라는 경계를 SDK로 옮기는 것이다.
- **`pkg/dooray`에 `workflow.go`(`ListWorkflows`)를 뒤늦게 추가한 이유**(2026-07-16): `dooray-mcp`의 `post_workflow` 툴이 필요로 하는 `workflow_id`를 조회할 방법이 SDK 어디에도 없다는 게 드러났다 — `task.go`는 업무 하나의 현재 워크플로 이름만 반환하고, 프로젝트에 정의된 워크플로 전체 목록(ID 포함)을 조회하는 함수는 애초에 만든 적이 없었다. `tag.go`의 `ListTags` 패턴(`c.projectBase(projectID)` + `c.get()`)을 그대로 미러링했다 — 다만 워크플로는 프로젝트당 개수가 적어(보통 10개 미만) Dooray API 자체가 페이지네이션을 지원하지 않아 `page`/`size` 파라미터가 없다. 응답 파싱은 `result` 필드만 선언하고 나머지(예: `header`)는 무시한다 — `ListTags`도 같은 방식으로 실 API에 대해 이미 검증되어 있다.

- **`pkg/gitlab`/`pkg/github`의 이슈·MR·워크플로우 목록 조회에 시간 필터를 뒤늦게 추가한 이유**(2026-07-19): `go-mcp-server`가 GitLab/GitHub를 웹훅 없이 폴링으로 감시하는 서비스(`gitlab-poll-mcp`/`github-poll-mcp`)를 계획하면서, 매 폴링마다 "커서 이후 항목만" 가져오려 했으나 `ListIssuesInput`/`ListMergeRequestsInput`/`ListWorkflowRunsInput`이 정렬(`Sort`/`OrderBy`)만 노출하고 시간 필터를 노출하지 않는다는 게 드러났다. 확인해보니 기반 라이브러리(`xanzy/go-gitlab`, `google/go-github`)는 이미 `updated_after`/`since`/`created`(qualifier 문법) 쿼리를 지원하고 있어 SDK 래퍼만 못 채운 상태였다 — 사용자가 "폴링처럼 SDK를 쓰는 소비 프로젝트가 매번 클라이언트 사이드로 전체 스캔하게 두지 말고 SDK부터 채우라"고 확인해(2026-07-19, `go-mcp-server` 세션) `pkg/gitlab`에 `UpdatedAfter`, `pkg/github`에 `Since`(이슈)/`Created`(워크플로우 실행)를 추가했다. GitHub PR 목록만 예외로 남았다 — REST API 자체에 시간 필터가 없어 SDK로도 채울 수 없기 때문에, 그 소비 쪽은 여전히 정렬+클라이언트 사이드 스캔을 써야 한다(`pkg/github/README.md`의 PR 절 참고). 상세 결정 과정은 `docs/work-poll-since-filters-20260719.md` 참고.
- **`pkg/grafana` 조회 전용 클라이언트를 `grafana-openapi-client-go`(Grafana 공식 OpenAPI 생성 클라이언트) 대신 표준 라이브러리로 직접 구현한 이유**(2026-07-19): 처음엔 "외부 라이브러리를 그대로 래핑하면 위험하다"고 설명했으나 부정확했다. `pkg/gitlab/client.go`의 `NewClient`가 xanzy 원본 `*gitlab.Client`를 그대로 반환하고 있어, 이 저장소의 "삭제 미제공" 정책은 이미 편의 함수를 안 만드는 것뿐이지 구조적 차단이 아님을 확인했다(소비자가 원본 클라이언트를 쥐고 있으면 xanzy의 삭제 메서드를 직접 호출할 수 있다). Go의 실제 보안 경계는 "우리 패키지가 export하는 것"이므로, 원본 클라이언트를 비공개 필드로 감추고 접근자를 두지 않으면 큰 생성 클라이언트를 써도 안전할 수 있다 — 사용자에게 이 오류를 정정한 뒤에도 stdlib을 최종 선택했다. 이유: (1) exported 여부와 무관하게 의존성 코드 자체가 매 호출마다 실행되는 공급망 위험은 여전히 남고, (2) 필요한 엔드포인트가 6~7개 GET뿐이라 encapsulation을 새로 설계하는 비용이 `pkg/dooray`의 기존 `doHTTP`/`APIError` 패턴을 재사용하는 것보다 크다(사용자 확인, 2026-07-19).
- **`pkg/slack`에 폴링용 `ListMessagesSince`를 추가하며 커서를 `ts` 문자열 하나로만 둔 이유**(2026-08-23): `go-mcp-server`가 계획 중인 `slack-poll-mcp`는 `gitlab-poll-mcp`/`github-poll-mcp`와 동일하게 "커서 이후 항목만" 가져와야 한다. GitHub/GitLab 폴링은 `(시각, 숫자 ID)` 복합 커서가 필요했지만(동일 시각에 여러 항목이 걸릴 수 있어서), Slack의 메시지 `ts`는 채널 내에서 이미 유일하고 고정 자릿수 십진 문자열이라 사전식 비교가 시간 비교와 일치한다 — 복합 인코딩 없이 마지막 메시지의 `ts` 하나만 저장하면 충분하다. 기반 라이브러리 `GetConversationHistoryParameters.Oldest`가 `Inclusive` 미지정 시 그 값을 초과하는 메시지만 반환한다는 점(경계값 자체는 재조회되지 않음)도 확인해 GitHub `since`(경계값 포함, 그래서 숫자 ID로 tie-break해야 했던 것)와의 차이를 근거로 삼았다.

- **`pkg/gitlab/pipeline.go`/`pkg/github/workflow.go`의 "조회 전용" 원칙을 뒤늦게 완화한 이유**(2026-07-22): 두 파일 모두 처음엔 트리거·재시도·취소를 전부 의도적으로 제외했다(mr.go/pr.go가 병합 실행을 감싸지 않는 것과 같은 원칙이라는 논리). 그런데 실제 파이프라인 장애 대응 중 GitLab job 재시도(`POST /jobs/:id/retry`)와 실패 로그(trace) 조회를 MCP 도구(`pipeline_job`/`pipeline_jobs`, 내부적으로 SDK 기반)로는 할 수 없어 GitLab REST API를 curl로 직접 호출해 우회하고 있다는 게 드러났다. AI가 파이프라인을 모니터링하다 실패를 감지하면 원인(로그)을 읽고 재시도까지 스스로 처리할 수 있어야 한다는 요구가 확인되어(사용자 확인, 2026-07-22), 두 패키지에 job 단위 재시도(`RetryJob`/`RerunWorkflowJob`)·로그 조회(`GetJobTrace`/`GetWorkflowJobLogsURL`)·파이프라인·run 전체 재시도(`RetryPipelineBuild`/`RerunFailedWorkflowJobs`, 실패한 job만 재시도)를 추가했다. 처음엔 취소(Cancel)류를 실행 중인 작업을 강제로 중단시키는 위험성 있는 변경으로 판단해 제외했으나, 사용자가 "취소는 위험성이 없다"고 정정을 요청했다 — 재검토한 결과 취소는 삭제와 달리 `RetryJob`/`RetryPipelineBuild`(GitHub는 `RerunFailedWorkflowJobs`)로 언제든 되돌릴 수 있고 데이터를 잃지 않으므로, 이 SDK가 진짜로 경계해야 할 "비가역적 변경"(삭제 미제공 정책의 근거)에 해당하지 않는다는 데 동의해 `CancelJob`/`CancelPipelineBuild`/`CancelWorkflowRun`도 추가했다(사용자 확인, 2026-07-22). 즉 "조회 전용" 원칙을 폐기한 게 아니라 판단 기준을 "실행 중 상태 변경이냐"에서 "되돌릴 수 없는 변경이냐"로 재정의한 것이고, 삭제(Delete)처럼 실제로 되돌릴 수 없는 변경은 여전히 `CLAUDE.md` 정책대로 제외한다.
- **액세스 토큰 발급(Create) 기능을 검토했으나 추가하지 않기로 함**(2026-07-26): MR 리뷰어 기능 확장 작업 중 "AI가 읽기 전용 액세스 토큰을 만들어줄 수 있냐"는 질문에서 시작해 `ProjectAccessTokensService.CreateProjectAccessToken`/`GroupAccessTokensService.CreateGroupAccessToken`을 스코프 화이트리스트(`read_api`/`read_repository`/`read_registry`/`read_observability`)·AccessLevel 상한(Reporter)·만료일 상한(90일)으로 제한해 구현까지 했었다(`access_token.go`, 커밋 전). 그런데 이후 "발급한 토큰으로 이슈/MR 등록·수정도 되어야 한다"는 요구가 나오면서, GitLab 토큰 스코프 체계 자체에 "쓰기는 되는데 삭제·설정변경은 안 되는" 세분화된 옵션이 없다는 근본 제약이 드러났다 — 쓰기 권한이 하나라도 필요하면 삭제·다른 토큰 회수까지 포함된 `api` 스코프를 줘야 한다. 즉 이 기능은 `pipeline_retry`/`pipeline_cancel`처럼 "되돌릴 수 있어 안전한 확장"이 아니라, 발급 시점에 SDK가 아무리 제한해도 GitLab 쪽 스코프 단위가 조악해 실질적인 위험 분리가 불가능한 케이스였다. 사용자가 이 설명을 듣고 기능 자체를 제외하기로 결정했다(사용자 확인, 2026-07-26) — `Rotate*`/`Revoke*`(삭제와 동급이라 애초에 제외 대상이었음)뿐 아니라 `Create*`까지 전부 감싸지 않는다. 토큰은 GitLab 웹 UI에서 사람이 직접 발급하도록 안내한다(`README.md`의 "필요한 GitLab 토큰 스코프", `go-gitlab-cli/README.md`의 발급 절차 참고). 다음에 이 기능이 다시 제안되면 이 결정을 먼저 참고한다 — 근거가 코드가 아니라 GitLab API 자체의 구조적 한계이므로 GitLab이 스코프를 세분화하지 않는 한 결론이 바뀌지 않는다.
- **`ExplainAPIError`를 SDK에 두는 이유(2026-07-26)**: 처음엔 401/403 안내 문구를 `go-gitlab-cli`의 `cliutil.FormatError`에만 넣었다. 사용자가 "SDK에서 나오게 하면 CLI·MCP 모두에 자동으로 나오는 것 아니냐"고 되물어, 필요한 스코프가 뭔지는 GitLab API 자체의 지식(이 SDK가 이미 소유)이지 CLI 고유 지식이 아니라는 점을 확인하고 옮겼다. `pkg/gitlab/error.go`의 `ExplainAPIError(err) string`이 `errors.As`로 `*gitlab.ErrorResponse`를 찾아 401/403에 대한 스코프 안내를 반환하고("" 이면 해당 없음), `go-gitlab-cli`는 여기에 "토큰을 어디(`~/.gitlab-cli/config.yaml`)에 넣는지"라는 자기 고유의 마지막 한 줄만 얹는다. `gitlab-mcp`는 CLI의 `--agent` JSON 에러 메시지를 그대로 전달하는 구조라 코드 변경이 필요 없다 — SDK 한 곳만 고치면 CLI·MCP 둘 다 자동으로 갱신되는 게 이 분리의 핵심 이점이다.
- **`pkg/dooray`에 드라이브(Drive) API를 신설하며 파일 업로드/다운로드/버전갱신만 별도 호스트(`fileHost`)로 분리한 이유(2026-09-08)**: Dooray API 문서가 이 3개 엔드포인트만 `file-api.dooray.com`에서 처리해야 하고, 일반 호스트로 부르면 307이 온다고 명시한다. 처음엔 Go `http.Client`의 기본 리다이렉트 자동 팔로우에 맡기는 안도 검토했으나, Go는 리다이렉트 대상 호스트가 원 요청과 다르면 보안상 `Authorization` 헤더를 자동으로 제거한다는 점을 확인해 기각했다 — 그대로 두면 307을 따라간 뒤 인증 없이 요청해 401로 조용히 실패한다. 대신 `Client.fileHost`(New 시점에 `https://api.` → `https://file-api.` 문자열 치환으로 기본값 유도, `SetFileHost`로 오버라이드)를 신설해 이 3개 메서드만 명시적으로 다른 호스트를 호출한다. 같은 이유로 `DownloadFile`은 기존 `doHTTP`(전체 버퍼링)를 안 쓰고 스트리밍 전용 `getRaw`를, 업로드 2개는 `mime/multipart` + `io.Pipe` 스트리밍을 새로 추가했다(표준 라이브러리만 쓰는 `pkg/dooray`의 "외부 의존성 없음" 원칙 유지).
- **`file-api.dooray.com`의 실제 경로에 `/downloads`·`/uploads` 세그먼트가 있다는 것을 라이브 테스트로 발견해 수정함(2026-09-08)**: 위 항목에서 `fileHost`만 바꾸면 된다고 판단해 URL을 `c.fileHost + "/drive/v1/drives/..."`로 그대로 만들었는데, 실 Dooray 토큰으로 다운로드를 실행하니 404가 났다. `api.dooray.com`이 실제로 보내는 307 `Location` 헤더를 직접 확인한 결과 다운로드는 `.../downloads/drive/v1/...`, 업로드·버전갱신은 `.../uploads/drive/v1/...`로 API 문서에 없던 경로 세그먼트가 붙어 있었다(버전갱신은 추가로 `?media=raw` 쿼리도 리다이렉트에서 빠짐). API 문서는 "파일 관련 API는 다른 API와 동작과정이 다르다"며 외부 가이드 링크만 걸어뒀을 뿐 이 경로 차이를 명시하지 않았다 — 문서만으로는 발견할 수 없었고 실제 응답을 봐야만 알 수 있는 종류의 문제였다. 세 메서드를 수정한 뒤 실제 파일(2.2MB PDF) 다운로드를 end-to-end로 재현해 확정했다. 상세는 `docs/tasks/20260908-dooray-drive-sdk.md`의 "라이브 테스트 결과" 참고 — 같은 절에 멤버 필드 철자(문서의 `organiationMemberId`는 문서 자체 오탈자로 확인됨), `revision`/`totalCount` 유무 등 나머지 오픈 이슈의 확정 결과도 있다. 멀티파트 업로드 필드명 등 쓰기 엔드포인트는 아직 실 토큰으로 검증하지 않았다.

## 바이패스 원칙 — 라이브러리는 넘기고, 위험은 CLI가 거른다

요구(사람, 2026-11-12, 그대로): 「다른 cli 도 의존되는 라이브러리를 사용할거고 그것들도 모두 바이패스하는 데 위험한것만 cli 에서 필터하는 방향으로 하자.」

- **SDK는 기능을 고르지 않는다.** 패키지마다 그 서비스 API를 그대로 부르는 범용 호출 경로(아래 표)를 둔다. 인증·호스트·오류 변환은 기존 클라이언트를 그대로 쓴다. 조회 하나를 더하려고 SDK에 메서드를 더하고 태그를 올리지 않는다 — CLI가 범용 경로로 바로 부른다.
- **위험 판정은 CLI가 소유한다.** 무엇이 상태 변경·되돌릴 수 없는 변경·자격증명 노출인지는 CLI가 거른다(go-platform-cli `pkg/guard`의 allow 목록 방식). SDK는 메서드·경로로 거르지 않는다.
- **예외 하나 — HTTP `DELETE`는 SDK 범용 경로에서도 거부한다.** 이 저장소의 「삭제 미제공」 원칙(`CLAUDE.md`)을 범용 경로가 뒤로 여는 것을 막는다. 삭제가 필요한 CLI는 지금처럼 자체 처리한다. POST로 지우는 API까지 SDK가 알아보지는 않는다 — 그것은 CLI의 위험 표 몫이다.
- **타입 있는 헬퍼는 남긴다.** 이미 있는 함수는 구조화된 출력·여러 호출 조합(페이지 순회 등)에 쓰므로 지우지 않는다. 범용 경로는 새 조회의 기본 길이다.

| 패키지 | 범용 경로 |
|---|---|
| pkg/dooray · pkg/grafana · pkg/sonarqube | `(*Client).Raw(ctx, method, path string, query url.Values, body []byte) (*RawResponse, error)` — 기존 `doHTTP`·`APIError` 재사용, 경로는 호스트 뒤 부분 |
| pkg/gitlab · pkg/github | 라이브러리 클라이언트(`*gitlab.Client`·`*github.Client`)를 이미 돌려주므로 라이브러리 기능은 그대로 넘어간다. 라이브러리에 없는 엔드포인트용으로 `Raw(ctx, client, method, path, query, body)` 함수(라이브러리의 `NewRequest`/`Do`) |
| pkg/cloudflare | `(*Client).Raw(…)` — 같은 모양, `cloudflare-go/v4`의 범용 요청 |
| pkg/ga4 · pkg/youtube | `(*Client).Raw(ctx, api API, method, path, query, body)` — 호스트가 둘이라 `api`로 고른다(ga4 `DataAPI`·`AdminAPI`, youtube `DataAPI`·`AnalyticsAPI`). 인증된 `http.Client`로 googleapis REST 호출 |
| pkg/slack | `(*Client).Call(ctx, apiMethod string, params url.Values) (json.RawMessage, error)` — Slack Web API는 메서드 이름 호출이라 모양이 다르다 |
| pkg/aws | 범용 경로를 두지 않는다 — Go SDK는 서비스마다 클라이언트가 달라 일반 호출이 없다. aws CLI는 공식 aws CLI 바이너리를 넘겨 쓴다(go-platform-cli `cli/aws` 몫) |
| pkg/kafka · pkg/auth · pkg/crypto · pkg/coverage | 해당 없음 — HTTP API 클라이언트가 아니다 |

`RawResponse`는 상태 코드·헤더·본문 바이트를 담는다. 4xx·5xx는 각 패키지의 기존 오류 타입으로 돌려준다(gitlab·github·cloudflare는 라이브러리 오류 그대로).

경로는 요청 전에 거른다 — 인증 헤더가 다른 호스트로 새지 않게 하려는 것이다. `/`로 시작하지 않거나 `://`·`\`를 품거나 `//`로 시작하는 경로는 요청 없이 거부하고, 조립된 최종 URL의 스킴·호스트가 기반 URL과 다르거나 userinfo가 있으면 요청 없이 오류다. `//host/x`는 라이브러리가 기반 URL에 풀 때 스킴 상대 URL로 읽혀 호스트가 바뀌기 때문이다.

첫 발행 태그: `pkg/dooray/v0.10.0`·`pkg/grafana/v0.4.0`·`pkg/sonarqube/v0.2.0`·`pkg/gitlab/v0.14.0`·`pkg/github/v0.11.0`·`pkg/cloudflare/v0.2.0`·`pkg/ga4/v0.2.0`·`pkg/youtube/v0.2.0`·`pkg/slack/v0.4.0`. 작업 계획은 `docs/tasks/20261112-raw-passthrough.md`.

## 공유 표준

- 각 `pkg/<name>`은 독립 go.mod, module path는 `github.com/hive-ao/go-integrations-sdk/pkg/<name>`.
- go 지시어는 소비 프로젝트 중 낮은 버전(go-dooray-cli의 1.25.0)에 맞춰 하위 호환을 유지한다.
- 저자 블록 관례를 유지한다 (`// @author Seok Kyun. Choi.` / `// @since ...`).
- `pkg/dooray`/`pkg/grafana`는 외부 의존성 없음(표준 라이브러리만), `pkg/gitlab`은 `xanzy/go-gitlab`, `pkg/github`는 `google/go-github`에 의존 — 도메인마다 적절한 기반이 다르므로 이 저장소 전체에 "외부 의존성 금지" 같은 획일적 규칙을 두지 않는다.
- 삭제(Delete) 기능은 제공하지 않는다 (`CLAUDE.md` 참고). `pkg/gitlab`은 `DeleteComment`/`DeleteDiscussion`/`DeleteIssue`, `pkg/github`는 `DeleteIssue`/`DeleteComment`/`DeleteRepo`/`DeleteHook` 등을 동일하게 제외했다.
