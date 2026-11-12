# pkg/gitlab

`github.com/xanzy/go-gitlab`(공식 GitLab API 클라이언트) 위에 얇게 얹은 헬퍼 모음. go-gitlab-cli, go-dooray-hub(agent)가 공통으로 쓰는 프로젝트·그룹·MR·댓글·discussion·파일·브랜치 보호·웹훅·사용자·이벤트 API를 제공한다. 별도 래핑 타입을 만들지 않고 대부분 xanzy/go-gitlab의 타입(`*gitlab.Project`, `*gitlab.MergeRequest`, `*gitlab.Note` 등)을 그대로 반환한다.

## 사용

```go
import "github.com/xanzy/go-gitlab"
import sdkgitlab "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"

client, err := sdkgitlab.NewClient(host, token, 30) // *gitlab.Client
mrs, resp, err := sdkgitlab.ListMergeRequests(client, sdkgitlab.ListMergeRequestsInput{ProjectPath: "group/project"})
```

모든 함수는 `client *gitlab.Client`를 첫 인자로 받는 자유 함수(패키지 함수)다 — xanzy의 `*gitlab.Client`를 감싸는 별도 struct가 없다.

## API

### 클라이언트 (client.go)

| 함수 | 설명 |
|---|---|
| `NewClient(host, token string, timeoutSeconds int) (*gitlab.Client, error)` | xanzy `*gitlab.Client` 생성 |

### 프로젝트 (project.go)

| 함수 | 설명 |
|---|---|
| `GetProject(client, pid any) (*gitlab.Project, error)` | 프로젝트 조회. `pid`는 경로 문자열(`"group/project"`)과 숫자 ID를 모두 받는다 |
| `ListProjects(client, in ListProjectsInput) ([]*gitlab.Project, *gitlab.Response, error)` | 프로젝트 목록 조회 |
| `CreateProject(client, in CreateProjectInput) (*gitlab.Project, error)` | 프로젝트 생성. `ProjectSettingsInput`으로 protected_branches/webhooks 함께 적용 |
| `UpdateProject(client, projectPath string, in UpdateProjectInput) (*gitlab.Project, error)` | 프로젝트 설정 변경(지정한 필드만 반영) |
| `MoveProject(client, projectPath, targetGroup string) (*gitlab.Project, error)` | 다른 그룹으로 이동 |

### 그룹 (group.go)

| 함수 | 설명 |
|---|---|
| `ListGroups(client, in ListGroupsInput) ([]*gitlab.Group, *gitlab.Response, error)` | 그룹 목록 조회 |
| `CreateGroup(client, in CreateGroupInput) (*gitlab.Group, error)` | 그룹 생성(`--parent`로 하위 그룹) |
| `UpdateGroup(client, groupPath string, in UpdateGroupInput) (*gitlab.Group, error)` | 그룹명/경로/visibility/설명 변경 |
| `FetchGroupMembers(client, group string, page, perPage int) ([]*gitlab.GroupMember, error)` | 그룹(하위 그룹 포함) 멤버 전체 목록 조회 (`/groups/:id/members/all`) |

### Merge Request (mr.go)

| 함수 | 설명 |
|---|---|
| `ListMergeRequests(client, in ListMergeRequestsInput) ([]*gitlab.MergeRequest, *gitlab.Response, error)` | 프로젝트 단위 MR 목록 조회. `in.UpdatedAfter`로 특정 시각 이후 갱신된 MR만 좁혀 조회 가능(폴링용) |
| `ListGroupMergeRequests(client, in ListGroupMergeRequestsInput) ([]*gitlab.MergeRequest, *gitlab.Response, error)` | 그룹 전체(하위 프로젝트 포함) MR 목록 조회 |
| `GetMergeRequest(client, projectPath string, iid int) (*gitlab.MergeRequest, error)` | MR 상세 조회 |
| `CreateMergeRequest(client, in CreateMergeRequestInput) (*gitlab.MergeRequest, error)` | MR 생성. `Assignees`/`Reviewers []string`로 다중 담당자·리뷰어 지정 가능(2026-07-26) |
| `UpdateMergeRequest(client, projectPath string, iid int, in UpdateMergeRequestInput) (*gitlab.MergeRequest, error)` | 제목/설명/대상 브랜치/담당자·리뷰어(다중)/라벨/마일스톤 등 수정 |
| `CloseMergeRequest(client, projectPath string, iid int) (*gitlab.MergeRequest, error)` | MR 닫기(삭제 아님) |
| `ReopenMergeRequest(client, projectPath string, iid int) (*gitlab.MergeRequest, error)` | 닫힌 MR을 다시 열기 |
| `ApproveMergeRequest(client, projectPath string, iid int, sha string) (*gitlab.MergeRequestApprovals, error)` | MR 승인. `sha`는 승인 대상 커밋 고정용(선택, 빈 문자열이면 생략) |
| `MergeMergeRequest(client, projectPath string, iid int, in MergeMergeRequestInput) (*gitlab.MergeRequest, error)` | MR 병합 실행. `Squash`/`RemoveSourceBranch`/`MergeCommitMessage`/`SquashCommitMessage`/`SHA`/`MergeWhenPipelineSucceeds` 지정 가능 |
| `GetMergeRequestDiffs(client, projectPath string, iid int) (*MRDiff, error)` | 변경 코드(diff) 조회 — `diff_refs` 포함, AI 코드리뷰용 |

MR 삭제 엔드포인트는 감싸지 않는다 — 대부분 `CloseMergeRequest`(닫기, 다시 열 수 있음)로 충분하고, 정말 삭제가 필요하면 GitLab 웹 UI를 쓴다.

### 마일스톤 (milestone.go)

| 함수 | 설명 |
|---|---|
| `ListMilestones(client, in ListMilestonesInput) ([]*gitlab.Milestone, *gitlab.Response, error)` | 프로젝트 마일스톤 목록 조회 |
| `GetMilestone(client, projectPath string, milestoneID int) (*gitlab.Milestone, error)` | 마일스톤 상세 조회 |
| `CreateMilestone(client, in CreateMilestoneInput) (*gitlab.Milestone, error)` | 마일스톤 생성 |
| `UpdateMilestone(client, projectPath string, milestoneID int, in UpdateMilestoneInput) (*gitlab.Milestone, error)` | 제목/설명/기간 수정, `State`("close"/"activate")로 닫기·재오픈 |

`DeleteMilestone`은 감싸지 않는다 — 삭제 대신 `UpdateMilestone(State: "close")`로 닫는다. 이슈/MR에 마일스톤을 연결하려면 각각 `CreateIssueInput`/`UpdateIssueInput`의 `MilestoneID`, `CreateMergeRequestInput`/`UpdateMergeRequestInput`의 `MilestoneID`를 쓴다.

### 전역 검색 (search.go)

| 함수 | 설명 |
|---|---|
| `SearchIssues(client, in SearchInput) ([]*gitlab.Issue, *gitlab.Response, error)` | 이슈 검색 |
| `SearchMergeRequests(client, in SearchInput) ([]*gitlab.MergeRequest, *gitlab.Response, error)` | MR 검색 |
| `SearchCommits(client, in SearchInput) ([]*gitlab.Commit, *gitlab.Response, error)` | 커밋 검색 (프로젝트/그룹 범위 필수, 전역 검색 미지원) |
| `SearchProjects(client, in SearchInput) ([]*gitlab.Project, *gitlab.Response, error)` | 프로젝트 검색 |

`SearchInput.ProjectPath`/`Group`로 검색 범위를 좁힌다. 둘 다 비어 있으면 전역 검색(`SearchCommits` 제외).

### 시간 추적 (time_stats.go)

| 함수 | 설명 |
|---|---|
| `SetTimeEstimate(client, entity TimeTrackingEntity, projectPath string, iid int, duration string) (*gitlab.TimeStats, error)` | 시간 추정치 설정(`duration`은 `"3h30m"` 같은 GitLab 형식) |
| `ResetTimeEstimate(client, entity, projectPath, iid) (*gitlab.TimeStats, error)` | 시간 추정치 초기화 |
| `AddSpentTime(client, entity, projectPath, iid int, duration, summary string) (*gitlab.TimeStats, error)` | 소요 시간 기록 |
| `ResetSpentTime(client, entity, projectPath, iid) (*gitlab.TimeStats, error)` | 소요 시간 초기화 |
| `GetTimeSpent(client, entity, projectPath, iid) (*gitlab.TimeStats, error)` | 현재 추정치/누적 소요 시간 조회 |

`entity`는 `TimeTrackingIssue`/`TimeTrackingMergeRequest` — 이슈와 MR이 같은 API 형태를 쓰지만 xanzy가 서비스별로 나눠 감싸고 있어 SDK에서 하나로 통일했다.

### 커밋 (commit.go)

| 함수 | 설명 |
|---|---|
| `ListCommits(client, in ListCommitsInput) ([]*gitlab.Commit, *gitlab.Response, error)` | 커밋 목록 조회 (`RefName`/`Path`/`Author` 필터) |
| `GetCommit(client, projectPath, sha string) (*gitlab.Commit, error)` | 커밋 상세 조회 |
| `CompareBranches(client, projectPath, from, to string) (*gitlab.Compare, error)` | 두 ref(브랜치/태그/SHA) 비교 — 커밋·diff 목록 반환 |
| `GetCommitComments(client, projectPath, sha string) ([]*gitlab.CommitComment, error)` | 커밋 댓글 목록 조회 |
| `PostCommitComment(client, projectPath, sha, body, path string, line int, lineType string) (*gitlab.CommitComment, error)` | 커밋 댓글 작성. `path`가 비어있으면 일반 댓글, 지정하면 특정 라인에 인라인 댓글 |
| `GetCommitStatuses(client, projectPath, sha string) ([]*gitlab.CommitStatus, error)` | 커밋에 보고된 CI/외부 상태 목록 조회 |
| `SetCommitStatus(client, projectPath, sha string, in SetCommitStatusInput) (*gitlab.CommitStatus, error)` | 커밋에 상태 보고(외부 CI/봇 연동용) |

### 리소스 변경 이력 (resource_events.go, read-only)

| 함수 | 설명 |
|---|---|
| `ListIssueLabelEvents`/`ListMergeRequestLabelEvents` | 라벨 추가/제거 이력 |
| `ListIssueStateEvents`/`ListMergeRequestStateEvents` | 열림/닫힘(병합) 상태 변경 이력 |
| `ListIssueMilestoneEvents`/`ListMergeRequestMilestoneEvents` | 마일스톤 지정/해제 이력 |

감사(audit) 목적의 조회 전용 API — 생성/수정 엔드포인트는 없다.

### Releases (release.go)

| 함수 | 설명 |
|---|---|
| `ListReleases(client, in ListReleasesInput) ([]*gitlab.Release, *gitlab.Response, error)` | 릴리스 목록 조회 |
| `GetRelease(client, projectPath, tagName string) (*gitlab.Release, error)` | 릴리스 상세 조회 |
| `CreateRelease(client, in CreateReleaseInput) (*gitlab.Release, error)` | 릴리스 생성 |
| `UpdateRelease(client, projectPath, tagName string, in UpdateReleaseInput) (*gitlab.Release, error)` | 이름/설명 수정 |

**주의:** `CreateRelease`는 `TagName`이 저장소에 없으면 `Ref`(또는 기본 브랜치)를 기준으로 **태그를 자동 생성하는 부작용**이 있다(GitLab API 자체 동작). 이미 존재하는 태그를 지정해 호출하면 이 부작용이 없다. `DeleteRelease`는 감싸지 않는다.

### 댓글 (comment.go)

| 함수 | 설명 |
|---|---|
| `ListComments(client, in ListCommentsInput) ([]*gitlab.Note, *gitlab.Response, error)` | MR 댓글 목록 조회 |
| `GetComment(client, projectPath string, iid, noteID int) (*gitlab.Note, error)` | 댓글 상세 조회 |
| `CreateComment(client, projectPath string, iid int, body string) (*gitlab.Note, error)` | 댓글 작성 |
| `UpdateComment(client, projectPath string, iid, noteID int, body string) (*gitlab.Note, error)` | 댓글 수정 |

### 이슈 (issue.go)

| 함수 | 설명 |
|---|---|
| `ListIssues(client, in ListIssuesInput) ([]*gitlab.Issue, *gitlab.Response, error)` | 프로젝트 단위 이슈 목록 조회. `in.UpdatedAfter`로 특정 시각 이후 갱신된 이슈만 좁혀 조회 가능(폴링용) |
| `ListGroupIssues(client, in ListGroupIssuesInput) ([]*gitlab.Issue, *gitlab.Response, error)` | 그룹 전체(하위 프로젝트 포함) 이슈 목록 조회 |
| `GetIssue(client, projectPath string, iid int) (*gitlab.Issue, error)` | 이슈 상세 조회 |
| `CreateIssue(client, in CreateIssueInput) (*gitlab.Issue, error)` | 이슈 생성. `Assignees []string`으로 다중 담당자 지정 가능 |
| `UpdateIssue(client, projectPath string, iid int, in UpdateIssueInput) (*gitlab.Issue, error)` | 제목/설명/담당자/라벨/마일스톤/confidential/마감일 수정 |
| `CloseIssue(client, projectPath string, iid int) (*gitlab.Issue, error)` | 이슈 닫기 |
| `ReopenIssue(client, projectPath string, iid int) (*gitlab.Issue, error)` | 이슈 재오픈 |

이슈 삭제(`DeleteIssue`) 엔드포인트는 감싸지 않는다 — 삭제 미제공 정책(아래 참고) 때문이다.

### 이슈 댓글 (issue_comment.go)

| 함수 | 설명 |
|---|---|
| `ListIssueComments(client, in ListIssueCommentsInput) ([]*gitlab.Note, *gitlab.Response, error)` | 이슈 댓글 목록 조회 |
| `GetIssueComment(client, projectPath string, iid, noteID int) (*gitlab.Note, error)` | 댓글 상세 조회 |
| `CreateIssueComment(client, projectPath string, iid int, body string) (*gitlab.Note, error)` | 댓글 작성 |
| `UpdateIssueComment(client, projectPath string, iid, noteID int, body string) (*gitlab.Note, error)` | 댓글 수정 |

이슈는 diff/파일/라인 컨텍스트가 없어 `discussion.go`(MR 인라인 댓글) 같은 position 기반 API를 두지 않는다 — flat 댓글(Notes API)만 지원한다.

### Discussion — 인라인 코드리뷰 댓글 (discussion.go)

| 함수 | 설명 |
|---|---|
| `ListDiscussions(client, projectPath string, mriid int) ([]DiscussionItem, error)` | 인라인 댓글 목록(해결 여부 포함) 조회 |
| `CreateDiscussion(client, in DiscussionInput) (*DiscussionResult, error)` | diff의 특정 파일·줄에 인라인 댓글 게시 |
| `ResolveDiscussion(client, projectPath string, mriid int, discussionID string, resolve bool) error` | 해결/취소(`resolve=false`) 처리 |

### 파일 (file.go)

| 함수 | 설명 |
|---|---|
| `GetFileContent(client, projectPath, filePath, ref string) (*FileContent, error)` | 저장소 파일 전체 내용 조회(`ref`로 브랜치·SHA 지정) |
| `ListRepositoryTree(client, in ListRepositoryTreeInput) ([]*gitlab.TreeNode, *gitlab.Response, error)` | 디렉토리/파일 목록 조회. `Path`로 하위 디렉토리, `Recursive`로 전체 재귀 조회(2026-07-26) |

### 브랜치 (branch.go)

| 함수 | 설명 |
|---|---|
| `BranchExists(client, projectID int, branch string) (bool, error)` | 브랜치 존재 여부 확인. 404는 에러가 아니라 `false, nil` |

### 브랜치 보호 (protected_branch.go)

| 함수 | 설명 |
|---|---|
| `ApplyProtectedBranches(client, projectID int, branches []ProtectedBranchInput) error` | 브랜치 보호 규칙을 선언적으로 적용(기존 규칙과 비교해 필요한 것만 생성/변경) |

### 파이프라인 (pipeline.go)

| 함수 | 설명 |
|---|---|
| `ListProjectPipelines(client, in ListProjectPipelinesInput) ([]*gitlab.PipelineInfo, *gitlab.Response, error)` | 프로젝트 파이프라인 목록 조회(상태/브랜치/커밋/트리거 소스 필터) |
| `GetPipeline(client, projectPath string, pipelineID int) (*gitlab.Pipeline, error)` | 파이프라인 단건 상세 조회(duration/web_url/detailed_status 포함) |
| `GetPipelineTestReport(client, projectPath string, pipelineID int) (*gitlab.PipelineTestReport, error)` | 파이프라인 JUnit 테스트 리포트 조회(전체·성공·실패·건너뜀·오류 개수와 test_suites) |
| `GetPipelineTestReportSummary(ctx, client, projectPath string, pipelineID int) (*PipelineTestReportSummary, error)` | 파이프라인 테스트 리포트 요약(total·suite별 개수) 조회 — DB 기반이라 JUnit 아티팩트가 만료돼도 남는다 |
| `ListPipelineJobs(client, projectPath string, pipelineID int, page, perPage int) ([]*gitlab.Job, *gitlab.Response, error)` | 파이프라인 내 스테이지별 job 목록 조회 |
| `GetJob(client, projectPath string, jobID int) (*gitlab.Job, error)` | job 단건 상세 조회(로그 URL 등) |
| `GetJobTrace(client, projectPath string, jobID int) (string, error)` | job 실패 로그(trace) 전체 내용 조회 |
| `RetryJob(client, projectPath string, jobID int) (*gitlab.Job, error)` | 실패/취소된 job 하나 재시도 |
| `RetryPipelineBuild(client, projectPath string, pipelineID int) (*gitlab.Pipeline, error)` | 파이프라인 내 실패/취소된 job을 모두 재시도(GitLab UI의 "Retry" 버튼과 동일). 이미 성공한 job은 건드리지 않는다 |
| `CancelJob(client, projectPath string, jobID int) (*gitlab.Job, error)` | 실행 중인 job 하나 취소. `RetryJob`으로 되돌릴 수 있다 |
| `CancelPipelineBuild(client, projectPath string, pipelineID int) (*gitlab.Pipeline, error)` | 파이프라인 내 실행 중인 job을 모두 취소. `RetryPipelineBuild`로 되돌릴 수 있다 |

파이프라인 트리거(`CreatePipeline`)는 감싸지 않는다. 재시도·취소·로그 조회는 AI가 파이프라인 실패를 모니터링·복구하는 용도로 추가했다 — 취소는 재시도로 되돌릴 수 있는 동작이라 삭제처럼 비가역적인 위험은 없다(사용자 확인, 2026-07-22).

### 웹훅 (webhook.go)

| 함수 | 설명 |
|---|---|
| `ApplyWebhooks(client, projectID int, hooks []WebhookInput) error` | 프로젝트 웹훅을 선언적으로 적용. `WebhookEventsInput`으로 이벤트 종류(push/mr/issue 등) 지정 |
| `ParseHook(eventType gitlab.EventType, payload []byte) (any, error)` | 웹훅 페이로드를 이벤트 타입에 맞는 구체 타입(`*gitlab.PushEvent`, `*gitlab.MergeEvent` 등)으로 파싱. xanzy/go-gitlab의 `gitlab.ParseHook`을 그대로 위임하는 얇은 pass-through |

**검증(토큰 비교)은 이 패키지가 담당하지 않는다** — `X-Gitlab-Token`은 단순 공유 비밀 문자열 비교라, 호출자가 `crypto/subtle.ConstantTimeCompare` 등으로 직접 검증한다. `pkg/github`의 `ValidateAndParseWebhook`과 달리 검증+파싱을 하나로 묶지 않는 이유이기도 하다 — GitHub의 HMAC 서명 검증과 달리 GitLab 쪽엔 묶어서 얻을 실질적 가치가 없다.

### 사용자 (user.go)

| 함수 | 설명 |
|---|---|
| `ResolveUserID(client, username string) (int, error)` | username → 사용자 ID 조회 |
| `FindUserByEmail(client, email string) (*gitlab.User, error)` | 이메일로 사용자 검색 |

`ResolveUserID`는 캐싱하지 않는다 — 반복 조회가 필요한 소비 프로젝트(go-gitlab-cli 등)는 자체적으로 캐시한다.

### 이벤트 (events.go)

| 함수 | 설명 |
|---|---|
| `FetchUserEvents(client, userID int64, after, before string, page, perPage int) ([]*gitlab.ContributionEvent, error)` | 사용자 활동 이벤트 조회 (`GET /users/:id/events`) |

### CI/CD 변수 (variable.go)

| 함수 | 설명 |
|---|---|
| `ApplyVariables(client, projectID int, vars []VariableInput) error` | 프로젝트 CI/CD 변수를 선언적으로 적용. 기존 값과 `Value`/`Protected`/`Masked`/`VariableType`이 모두 같으면 건너뛰고, 다르면 갱신, 없으면 생성(webhook/protected_branch와 동일한 idempotent 패턴) |

## 범용 호출 경로 (raw.go)

| 시그니처 | 설명 |
|---|---|
| `Raw(ctx, client *gitlab.Client, method, path string, query url.Values, body []byte) (*RawResponse, error)` | 클라이언트의 host·인증으로 REST 엔드포인트를 그대로 호출 |

- `path`는 API 루트(`/api/v4`) 뒤 부분이다(예: `/projects/42/issues`). 앞에 `/`가 없거나 `://`가 있으면 요청 없이 거부한다 — 인증 정보가 다른 호스트로 새지 않게 한다.
- `DELETE`(대소문자 무시)는 요청 없이 `ErrDeleteNotSupported`. 그 밖의 메서드·경로는 거르지 않는다 — 위험 판정은 호출하는 쪽(CLI) 몫이다.
- 경로의 `?query`는 `query`와 합쳐진다.
- 본문은 `application/json`으로 보낸다. 4xx·5xx는 라이브러리 오류 그대로 — `*gitlab.ErrorResponse`(404는 `gitlab.ErrNotFound`).
- 성공은 `RawResponse{StatusCode, Header, Body}`.

## 삭제(Delete) 기능은 제공하지 않는다

이 SDK 고유 정책이다 (`../../CLAUDE.md` 참고). `DeleteComment`/`DeleteDiscussion`/`DeleteProject`/`DeleteGroup`/`DeleteIssue`/`DeleteMilestone`/`DeleteRelease` 등은 감싸지 않는다 — 필요한 소비 프로젝트는 xanzy/go-gitlab을 직접 호출해 자체 구현한다.

## 필요한 GitLab 토큰 스코프

`NewClient(host, token, ...)`의 `token`은 Personal/Project/Group Access Token 중 아무거나 받는다(`PRIVATE-TOKEN` 헤더로 전달). 어떤 스코프가 필요한지는 실제로 호출하는 함수에 따라 다르다.

| 용도 | 필요 스코프 |
|---|---|
| 조회 전용 (`List*`/`Get*`/`Search*`/`GetFileContent`/`ListRepositoryTree`/`GetJobTrace` 등) | `read_api` |
| 생성·수정이 포함된 함수 (`Create*`/`Update*`/`Apply*`/`RetryJob`/`CancelJob`/`SetCommitStatus`/`AddSpentTime` 등) | `api` |

**GitLab의 액세스 토큰 스코프에는 "쓰기는 되는데 삭제는 안 되는" 세분화된 옵션이 없다** — 쓰기 권한이 하나라도 필요하면 삭제·프로젝트 설정 변경·다른 토큰 회수까지 전부 포함된 `api` 스코프를 줘야 한다. 이 SDK가 `Delete*` 함수를 만들지 않아 이 SDK/CLI를 통해서는 삭제가 일어나지 않지만, `api` 스코프를 가진 토큰 값 자체는 `curl` 등으로 직접 호출하면 기술적으로 삭제도 가능하다 — SDK 정책이 토큰의 실제 권한을 좁혀주지는 않으므로, 토큰 보관(만료 기간을 짧게, `.gitignore` 확인, 노출 시 즉시 Revoke)에 별도로 주의해야 한다.

**이 SDK는 액세스 토큰 발급(Create) 기능 자체를 제공하지 않는다** — GitLab 프로젝트/그룹 액세스 토큰도 "생성은 되는데 회수는 안 되는" 식으로 위험을 분리할 방법이 없어(스코프가 `api`/`read_api` 둘 중 하나뿐이라 쓰기를 넣으면 삭제까지 딸려 옴), 이 SDK의 "위험 기능 제외" 원칙과 맞지 않는다고 판단해 추가하지 않았다(사용자 확인, 2026-07-26). 토큰은 GitLab 웹 UI에서 사람이 직접 발급한다 — 절차는 `go-gitlab-cli`의 README를 참고한다.

### 에러에서 바로 안내받기 (error.go)

| 함수 | 설명 |
|---|---|
| `ExplainAPIError(err error) string` | 401/403 에러면 필요한 스코프·발급 경로 안내를 반환, 그 외엔 `""`. `nil`도 안전 |

이 SDK가 반환하는 에러(`fmt.Errorf("...: %w", err)`로 감싼 것 포함)를 그대로 넘겨도 `errors.As`로 원본 `*gitlab.ErrorResponse`를 찾아낸다. 문서(README)만으로는 사람이든 AI든 401/403을 만날 때마다 매번 찾아 읽어야 하므로, "어떤 스코프가 필요한지"라는 지식을 이 SDK가 소유해 모든 소비자(CLI, 향후 다른 도구)가 자동으로 같은 안내를 받도록 중앙화했다(사용자 확인, 2026-07-26). 소비 프로젝트는 자신의 에러 출력 경로에 `hint := gitlab.ExplainAPIError(err); if hint != "" { ... }` 형태로 이어 붙이기만 하면 된다 — `go-gitlab-cli`의 `cliutil.FormatError`가 실제 사용 예다.

## 의존성 경고

`github.com/xanzy/go-gitlab`은 deprecated 상태이며 공식적으로 `gitlab.com/gitlab-org/api/client-go`로 이전을 권고한다. 소비 프로젝트(go-gitlab-cli 등)가 이미 xanzy 버전(v0.108.0)에 고정돼 있어 이 SDK도 동일 버전을 쓴다 — 마이그레이션은 이 SDK와 소비 프로젝트가 함께 진행해야 하는 별도 작업이다.
