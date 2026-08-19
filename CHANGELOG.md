# Changelog

## 2026-08-19

`pkg/auth`의 `AuthURL()`에 `prompt=select_account` 추가(non-breaking) — go-devopsman 운영에서
사파리·엣지로 로그인하면 콜백 이후에도 계속 `/login`으로 튕겨나오는 문제가 있었다. 이미
frefins.com 계정으로 로그인돼 있으면 구글이 계정 선택 화면 없이 `/auth/callback`으로 곧바로
(사용자 상호작용 없이) 리다이렉트하는데, 사파리 ITP·엣지 추적 방지가 이 왕복을 bounce
tracking으로 분류해 콜백이 막 심어준 `ops_session` 쿠키를 지워버렸다(크롬은 이 방지 기능이
없어 재현되지 않음). 구글 쪽에서 최소 한 번 클릭하도록 강제해 bounce 분류를 피한다. 상세 내용은
`changelog/20260819.md` 참고.

## 2026-08-12

`pkg/gitlab`의 `ListGroupsInput`에 `TopLevelOnly` 필드 추가(non-breaking) — xanzy/go-gitlab의
`ListGroupsOptions.TopLevelOnly`는 이미 있었는데 SDK 래퍼가 감싸지 않아 최상위 그룹만 골라
조회할 방법이 없었다. go-devopsman의 GitLab 그룹 전체 개방 작업(`gitlab.groups: []` = 전체
그룹 자동 탐색)에 필요해 추가했다. 상세 내용은 `changelog/20260812.md` 참고.

`pkg/auth` 신설 — Google OIDC(frefins.com Workspace) 로그인 + 무상태 세션 쿠키(HS256 JWT,
PKCE, `hd` 검증) 공통 모듈. go-devopsman·go-dashboard가 공유해 SSO를 구성한다(ops-console
`docs/tasks/20260812-google-oidc-sso.md` 1단계). 상세 내용은 `changelog/20260812.md` 참고.

`pkg/auth`에 `login_hint` 파라미터 전달 추가(non-breaking) — 프론트 `/login` 화면의 "사내 계정"
입력값을 Google 계정 선택 화면에 힌트로 넘겨, 브라우저에 여러 Google 세션이 있을 때 선택 화면을
건너뛸 수 있게 한다. 3단계(프론트) 착수 전 발견해 먼저 추가했다.

## 2026-08-11

`pkg/gitlab`의 `ApplyProtectedBranches`/`ApplyWebhooks`에 `ApplyMode`(스킵/덮어쓰기) 파라미터 추가(breaking change) — 지금까지 브랜치 보호는 "다르면 무조건 덮어쓰기", webhook은 "있으면 무조건 스킵"만 하드코딩돼 있어 선택지가 없었다. go-devopsman의 GitLab 설정 표준 프로필 일괄 적용 기능에 모드 선택을 추가하려는 과정에서 발견해, go-gitlab-cli와 함께 쓰는 SDK 자체를 고쳤다. `go-gitlab-cli`는 기존 동작을 유지하도록 호출부를 갱신했다. 상세 내용은 `changelog/20260811.md` 참고.

## 2026-08-09

`pkg/gitlab/mr.go`의 `ListGroupMergeRequestsInput`에 `Scope`/`UpdatedAfter`/`UpdatedBefore` 추가, `pkg/gitlab/pipeline.go`에 수동 잡 실행(`PlayJob`) 추가. go-devopsman이 손수 구현한 GitLab 클라이언트를 이 SDK로 전환하려다 발견한 공백을 메웠다. 상세 내용은 `changelog/20260809.md` 참고.

## 2026-07-26

`pkg/dooray` 업무 API에 담당자·참조자·만기일·단계·태그·우선순위를 지원하는 구조화 생성·수정 입력, 전체 업무 목록 필터, 상·하위 조회 필드와 단계 생성·목록·상세·수정 API를 추가했다. 첨부파일·템플릿·프로젝트 이동·상하위 관계 변경은 제외했다. 상세 내용은 `changelog/20260726.md` 참고.

`pkg/gitlab`에 MR 담당자·리뷰어 다중 지정(`mr.go`, breaking change), 마일스톤(`milestone.go`), 전역 검색(`search.go`), 시간 추적(`time_stats.go`), 커밋 목록/비교/댓글/상태(`commit.go`), 라벨·상태·마일스톤 변경 이력(`resource_events.go`), Releases(`release.go`), 저장소 트리 조회(`file.go`)를 추가했다. xanzy/go-gitlab에는 있지만 SDK가 감싸지 않았던 기능을 위험성(삭제/강제 히스토리 변경) 기준으로 골라 사용자 승인 후 일괄 반영했다. 상세 내용은 `changelog/20260726.md` 참고.

## 2026-07-24

`pkg/dooray/admin.go`에 부서(Department) Admin API 추가 — `ListDepartments`(`GET /admin/v1/departments`, 트리 순회용 `TopLevelOnly`/`ParentDepartmentID` 필터), `ListDepartmentMembers`(`GET /admin/v1/department-members`, 멤버-부서 매핑 전수 조회). `pkg/dooray/member.go`의 `Member`에도 `DepartmentID`/`DepartmentName`/`DepartmentPath`, `GroupID`/`GroupName`(모두 caller-enriched) 필드 추가. go-dooray-agent의 조직도(부서 계층) 동기화·그룹 단위 조회 기능에 필요해 신설. 상세 내용은 `changelog/20260724.md` 참고.

## 2026-07-22

`pkg/gitlab/pipeline.go`에 job 재시도(`RetryJob`)·취소(`CancelJob`)·로그 조회(`GetJobTrace`)·파이프라인 전체 재시도(`RetryPipelineBuild`)/취소(`CancelPipelineBuild`) 추가. `pkg/github/workflow.go`에 job 재시도(`RerunWorkflowJob`)·로그 URL 조회(`GetWorkflowJobLogsURL`)·run 전체 재시도(`RerunFailedWorkflowJobs`)/취소(`CancelWorkflowRun`) 추가. 파이프라인 장애 대응 중 GitLab job 재시도·로그 조회를 REST API로 직접 curl 우회하고 있던 공백을 메웠다 — AI가 파이프라인 실패를 모니터링·복구할 수 있게 하려는 목적. 취소는 재시도로 되돌릴 수 있어 삭제처럼 비가역적이지 않다고 판단해 함께 포함했다. 상세 내용은 `changelog/20260722.md` 참고.

## 2026-07-19

`pkg/grafana`에 조회 전용 API 클라이언트 신규 추가(`client.go`/`error.go`/`dashboard.go`/`folder.go`/`datasource.go`/`query.go`) — Grafana CLI/MCP를 그대로 쓸 때의 쓰기·삭제·alerting 관리·범용 API 패스스루 위험을 피하기 위해, 호출 가능한 범위를 대시보드/폴더/데이터소스 조회와 Loki 로그 조회로만 좁혔다. Loki 쿼리는 범용 `/api/ds/query` 대신 Loki 전용 프록시 경로만 호출해 쓰기 엔드포인트에 닿을 방법 자체를 없앴다. 외부 의존성 없이 `pkg/dooray`의 `doHTTP`/`APIError` 패턴을 재사용했다. 상세 내용은 `changelog/20260719.md` 참고.

## 2026-07-16

`pkg/dooray`에 워크플로 목록 조회 기능 추가(`workflow.go`, `ListWorkflows`) — `dooray-mcp`의 `post_workflow` 툴이 필요로 하는 `workflow_id`를 조회할 방법이 SDK에 없었던 공백을 메웠다. `tag.go`의 `ListTags` 패턴을 그대로 미러링했다. `pkg/dooray/v0.3.0` 태그 발행.

## 2026-07-13

`pkg/gitlab`에 파이프라인/job 조회 추가(`pipeline.go`) — `ListProjectPipelines`/`GetPipeline`/`ListPipelineJobs`/`GetJob`을 xanzy `PipelinesService`/`JobsService` 위에 구현. `pkg/github`에 GitHub Actions 워크플로우 조회 추가(`workflow.go`) — `ListWorkflows`/`ListWorkflowRuns`/`GetWorkflowRun`/`ListWorkflowJobs`/`GetWorkflowJob`을 go-github `ActionsService` 위에 구현. 둘 다 조회 전용이며 트리거·재시도·취소는 제외했다. 사용자 확인 요청("파이프라인/액션 조회 기능이 있나?")으로 신설. `pkg/gitlab/mr.go`에 `ReopenMergeRequest`/`ApproveMergeRequest`/`MergeMergeRequest`, `pkg/github/pr.go`에 `ReopenPullRequest`/`MergePullRequest` 추가 — Merge 실행 제외가 삭제 정책과 무관하게 근거 없이 답습된 공백이었음을 확인하고 채웠다. `pkg/gitlab`에 CI/CD 변수 선언적 적용 추가(`variable.go`, `ApplyVariables`), `pkg/github`에 Actions Secrets 선언적 적용 추가(`secret.go`, `ApplySecrets`, `golang.org/x/crypto/nacl/box` 의존성 신규) — go-github-cli 프로젝트를 GitLab에 처음 push했을 때 CI/CD 변수 누락으로 파이프라인이 실패한 것을 계기로 신설. 상세 내용은 `changelog/20260713.md` 참고.

## 2026-07-12

`pkg/gitlab`에 라벨(Label) 관리 추가(`label.go`) — 프로젝트/그룹 라벨의 조회/생성/수정 API를 xanzy `LabelsService`/`GroupLabelsService` 위에 구현(delete는 삭제 미제공 정책에 따라 제외). go-gitlab-cli의 `internal/cli/label/` 커맨드 요구로 신설. `pkg/github`에도 라벨 관리 추가(`label.go`) — 조회/생성/수정 API를 go-github `IssuesService`의 Label 엔드포인트 위에 구현(그룹 라벨·priority는 GitHub에 대응 개념이 없어 제외). go-github-cli 설계 과정에서 확인된 갭을 메우기 위해 `pkg/github`에 PR 변경 파일 조회(`pr_diff.go`)와 저장소 파일 조회(`file.go`)도 추가 — `pkg/gitlab`의 `mr diff`+`file get` 조합에 대응한다. `pkg/github`에 `UpdateRepo`도 추가 — GitHub API에 실제로 존재하는데 구현만 안 되어 있던 갭이었음을 확인 후 `pkg/gitlab`의 `UpdateProject`와 대칭으로 채웠다. 같은 맥락으로 `pkg/github`에 `protected_branch.go`(`ApplyProtectedBranches`)도 추가 — `pkg/gitlab`의 브랜치 보호와 대응하되 GitHub의 다른 보호 모델(PR 필수·승인 수·관리자 강제 적용 중심)에 맞게 재설계했다. `pkg/gitlab`에 웹훅 파싱(`ParseHook`)도 추가 — go-mcp-server의 `gitlab-webhook-mcp`가 xanzy를 직접 import하지 않고 SDK를 거치도록 하기 위한 보안 경계 목적(검증은 여전히 호출자 몫). 상세 내용은 `changelog/20260712.md` 참고.

