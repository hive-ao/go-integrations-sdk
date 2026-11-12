# pkg/github

`github.com/google/go-github/v69`(공식 GitHub API 클라이언트) 위에 얇게 얹은 헬퍼 모음. 향후 go-github-cli가 사용할 저장소·이슈·PR·웹훅 API를 제공한다. `pkg/gitlab`과 마찬가지로 별도 래핑 타입을 만들지 않고 대부분 go-github의 타입(`*github.Repository`, `*github.Issue`, `*github.PullRequest` 등)을 그대로 반환한다.

기본은 github.com이고, `NewClientWithBaseURL`에 baseURL을 주면 GitHub Enterprise(자체 호스팅)를 쓴다.

## 사용

```go
import "context"
import "github.com/google/go-github/v69/github"
import sdkgithub "github.com/hive-ao/go-integrations-sdk/pkg/github"

client, err := sdkgithub.NewClient(token, 30) // *github.Client
issues, resp, err := sdkgithub.ListIssues(context.Background(), client, sdkgithub.ListIssuesInput{Owner: "org", Repo: "repo"})
```

모든 함수는 `ctx context.Context`를 첫 인자로, `client *github.Client`를 두 번째 인자로 받는 자유 함수(패키지 함수)다 — go-github의 모든 API 호출이 `ctx`를 요구하는 관례를 따른다. `pkg/gitlab`은 xanzy/go-gitlab이 `ctx`를 요구하지 않아 `client`가 첫 인자다 — 두 패키지의 인자 순서 차이는 각 기반 라이브러리의 관례를 따른 결과다.

## API

### 클라이언트 (client.go)

| 함수 | 설명 |
|---|---|
| `NewClient(token string, timeoutSeconds int) (*github.Client, error)` | go-github `*github.Client` 생성(github.com) |
| `NewClientWithBaseURL(token string, timeoutSeconds int, baseURL string) (*github.Client, error)` | baseURL을 비우면 github.com, GHE면 `https://<host>/`(`/api/v3/` 자동 부가) |

### 저장소 (repo.go)

| 함수 | 설명 |
|---|---|
| `ListRepos(ctx, client, in ListReposInput) ([]*github.Repository, *github.Response, error)` | 저장소 목록 조회. `in.Org`/`in.User` 지정에 따라 조직/사용자/인증된 사용자 범위로 나뉜다 |
| `GetRepo(ctx, client, owner, repo string) (*github.Repository, error)` | 저장소 조회 |
| `CreateRepo(ctx, client, in CreateRepoInput) (*github.Repository, error)` | 저장소 생성. `in.Org`가 비어있으면 인증된 사용자 소유로 생성 |
| `UpdateRepo(ctx, client, owner, repo string, in UpdateRepoInput) (*github.Repository, error)` | 이름/설명/visibility(`Private`)/기본 브랜치 수정. 지정한 필드만 변경 |

### 브랜치 보호 (protected_branch.go)

| 함수 | 설명 |
|---|---|
| `ApplyProtectedBranches(ctx, client, owner, repo string, branches []ProtectedBranchInput) error` | 브랜치 보호 규칙을 선언적으로 적용. 기존 설정과 다를 때만 `UpdateBranchProtection` 재호출(idempotent) |

`pkg/gitlab/protected_branch.go`와 대응하지만 GitHub의 브랜치 보호 모델은 GitLab의 push/merge 접근 레벨과 1:1로 대응하지 않는다 — `ProtectedBranchInput`은 PR 필수 여부(`RequirePullRequest`)/필요 승인 수(`RequiredApprovingCount`)/관리자 강제 적용(`EnforceAdmins`)/강제 푸시·삭제 허용(`AllowForcePushes`/`AllowDeletions`) 중심으로 구성했다. GitLab은 변경 시 해제 후 재설정이 필요하지만, GitHub의 `UpdateBranchProtection`은 PUT로 전체 설정을 그대로 덮어써 별도 해제 단계가 없다.

### 이슈 (issue.go)

| 함수 | 설명 |
|---|---|
| `ListIssues(ctx, client, in ListIssuesInput) ([]*github.Issue, *github.Response, error)` | 이슈 목록 조회. GitHub API 특성상 PR도 함께 반환되므로 필요시 `IsPullRequest()`로 걸러야 한다. `in.Since`로 특정 시각 이후 갱신된 이슈만 좁혀 조회 가능(폴링용) |
| `GetIssue(ctx, client, owner, repo string, number int) (*github.Issue, error)` | 이슈 상세 조회 |
| `CreateIssue(ctx, client, in CreateIssueInput) (*github.Issue, error)` | 이슈 생성 |
| `UpdateIssue(ctx, client, owner, repo string, number int, in UpdateIssueInput) (*github.Issue, error)` | 제목/본문/담당자/라벨/마일스톤 수정 |
| `CloseIssue(ctx, client, owner, repo string, number int) (*github.Issue, error)` | 이슈 닫기 |
| `ReopenIssue(ctx, client, owner, repo string, number int) (*github.Issue, error)` | 이슈 재오픈 |

이슈 삭제 엔드포인트는 감싸지 않는다 — 삭제 미제공 정책(아래 참고) 때문이다.

### 이슈 댓글 (issue_comment.go)

| 함수 | 설명 |
|---|---|
| `ListIssueComments(ctx, client, in ListIssueCommentsInput) ([]*github.IssueComment, *github.Response, error)` | 이슈 댓글 목록 조회 |
| `GetIssueComment(ctx, client, owner, repo string, commentID int64) (*github.IssueComment, error)` | 댓글 상세 조회 |
| `CreateIssueComment(ctx, client, owner, repo string, number int, body string) (*github.IssueComment, error)` | 댓글 작성 |
| `UpdateIssueComment(ctx, client, owner, repo string, commentID int64, body string) (*github.IssueComment, error)` | 댓글 수정 |

GitHub의 Issue Comments API는 시스템 이벤트(라벨 변경 등)를 별도 Timeline API로 분리해두어, `pkg/gitlab`의 `IncludeSystem` 같은 필터가 필요 없다.

### Pull Request (pr.go)

| 함수 | 설명 |
|---|---|
| `ListPullRequests(ctx, client, in ListPullRequestsInput) ([]*github.PullRequest, *github.Response, error)` | PR 목록 조회 |
| `GetPullRequest(ctx, client, owner, repo string, number int) (*github.PullRequest, error)` | PR 상세 조회 |
| `CreatePullRequest(ctx, client, in CreatePullRequestInput) (*github.PullRequest, error)` | PR 생성 |
| `UpdatePullRequest(ctx, client, owner, repo string, number int, in UpdatePullRequestInput) (*github.PullRequest, error)` | 제목/본문/베이스 브랜치 수정 |
| `ClosePullRequest(ctx, client, owner, repo string, number int) (*github.PullRequest, error)` | PR 닫기(병합 아님) |
| `ReopenPullRequest(ctx, client, owner, repo string, number int) (*github.PullRequest, error)` | 닫힌 PR을 다시 열기 |
| `MergePullRequest(ctx, client, owner, repo string, number int, in MergePullRequestInput) (*github.PullRequestMergeResult, error)` | PR 병합 실행. `in.MergeMethod`로 merge/squash/rebase 지정(기본 merge) |
| `FastForwardPullRequest(ctx, client, owner, repo string, number int, expectedHeadSHA string) (*github.Reference, error)` | PR을 fast-forward로 병합 — 병합 API에 ff가 없어 base 브랜치 ref를 PR head SHA로 옮긴다(`force:false`, SHA 보존·머지 커밋 없음). 닫힌/병합된 PR은 `ErrPullRequestNotOpen`, `expectedHeadSHA`(빈 값이면 생략) 불일치는 `ErrHeadSHAMismatch`, ff 불가(422)는 `ErrNotFastForward`(리베이스 필요). 보호 브랜치·권한 거부는 GitHub 메시지를 그대로 감싼다. head 브랜치는 지우지 않는다 |

PR 승인은 별도 함수를 두지 않는다 — GitHub REST API 자체가 승인을 "APPROVE 이벤트로 리뷰 제출"로 표현하므로, pr_review.go의 `CreateReview(..., Event: "APPROVE")`가 이미 담당한다.

`ListPullRequestsInput`에는 이슈(`Since`)·워크플로우 실행(`Created`)과 달리 시간 기준 필터가 없다 — GitHub REST API의 PR 목록 엔드포인트 자체가 시간 필터를 지원하지 않기 때문에(`Sort`/`Direction`만 가능) SDK로도 채울 수 없다. 폴링처럼 "특정 시각 이후 갱신분만" 필요한 소비 쪽은 `Sort: "updated", Direction: "desc"`로 받은 뒤 커서 이전 항목이 나올 때까지 페이지 단위로 직접 스캔해야 한다.

### PR 변경 파일 (pr_diff.go)

| 함수 | 설명 |
|---|---|
| `ListPullRequestFiles(ctx, client, in ListPullRequestFilesInput) ([]*github.CommitFile, *github.Response, error)` | PR이 변경한 파일 목록 조회 |

`github.CommitFile`은 `Filename`/`Status`/`Additions`/`Deletions`/`Changes`뿐 아니라 `Patch`(파일별 unified diff)까지 포함한다 — `pkg/gitlab`의 discussion.go가 인라인 댓글을 달기 위해 `diff_refs`(base/head/start sha)를 별도로 조회해야 했던 것과 달리, `pkg/github`는 이 함수 하나로 diff 조회가 끝난다.

### 파일 (file.go)

| 함수 | 설명 |
|---|---|
| `GetFileContent(ctx, client, owner, repo, path, ref string) (*FileContent, error)` | 저장소 파일의 디코딩된 내용 조회. `ref`가 비어있으면 기본 브랜치를 사용한다 |

경로가 파일이 아니라 디렉터리면 에러를 반환한다. 파일 쓰기(생성/수정)는 감싸지 않는다 — `pkg/gitlab/file.go`도 조회만 제공한다.

### PR 댓글 (pr_comment.go)

| 함수 | 설명 |
|---|---|
| `ListPullRequestComments(ctx, client, in ListPullRequestCommentsInput) ([]*github.IssueComment, *github.Response, error)` | PR 대화형 댓글 목록 조회 |
| `GetPullRequestComment(ctx, client, owner, repo string, commentID int64) (*github.IssueComment, error)` | 댓글 상세 조회 |
| `CreatePullRequestComment(ctx, client, owner, repo string, number int, body string) (*github.IssueComment, error)` | 댓글 작성 |
| `UpdatePullRequestComment(ctx, client, owner, repo string, commentID int64, body string) (*github.IssueComment, error)` | 댓글 수정 |

GitHub는 PR을 이슈로도 취급해 대화형 댓글이 Issues API를 공유한다 — 이 파일은 issue_comment.go의 함수를 그대로 위임 호출한다. 인라인 diff 댓글은 pr_review.go를 참고한다.

### PR 리뷰 — 인라인 코드리뷰 댓글 (pr_review.go)

| 함수 | 설명 |
|---|---|
| `ListReviewComments(ctx, client, in ListReviewCommentsInput) ([]*github.PullRequestComment, *github.Response, error)` | 인라인 diff 댓글 목록 조회 |
| `CreateReview(ctx, client, in CreateReviewInput) (*github.PullRequestReview, error)` | 리뷰 제출(`in.Event`로 APPROVE/REQUEST_CHANGES/COMMENT 지정), `in.Comments`로 파일·줄 지정 인라인 댓글 포함 가능 |

### 라벨 (label.go)

| 함수 | 설명 |
|---|---|
| `ListLabels(ctx, client, in ListLabelsInput) ([]*github.Label, *github.Response, error)` | 저장소에 정의된 라벨 목록 조회 |
| `GetLabel(ctx, client, owner, repo, name string) (*github.Label, error)` | 라벨 단건 조회 |
| `CreateLabel(ctx, client, in CreateLabelInput) (*github.Label, error)` | 라벨 생성. `Name`/`Color` 필수 |
| `UpdateLabel(ctx, client, owner, repo, name string, in UpdateLabelInput) (*github.Label, error)` | 라벨 수정. `in.NewName`을 지정하면 이름 변경도 겸한다 |

GitHub 라벨은 저장소 단위로만 존재한다 — `pkg/gitlab`의 그룹 라벨 같은 공유 개념이 없다. `priority`(GitLab 라벨의 이슈보드 정렬용 필드)에 대응하는 개념도 없다. 라벨 삭제 엔드포인트는 감싸지 않는다 — 삭제 미제공 정책(아래 참고) 때문이다.

### 워크플로우 (workflow.go)

| 함수 | 설명 |
|---|---|
| `ListWorkflows(ctx, client, owner, repo string, page, perPage int) (*github.Workflows, *github.Response, error)` | 레포의 워크플로우 정의(`.github/workflows/*.yml`) 목록 조회 |
| `ListWorkflowRuns(ctx, client, in ListWorkflowRunsInput) (*github.WorkflowRuns, *github.Response, error)` | 레포 전체 워크플로우 실행 이력 조회(상태/브랜치/이벤트/actor 필터, 워크플로우 무관). `in.Created`로 GitHub 날짜 qualifier 문법(예: `">=2026-07-19T00:00:00Z"`) 필터 가능(폴링용) |
| `GetWorkflowRun(ctx, client, owner, repo string, runID int64) (*github.WorkflowRun, error)` | 워크플로우 실행(run) 단건 상세 조회 |
| `ListWorkflowJobs(ctx, client, in ListWorkflowJobsInput) (*github.Jobs, *github.Response, error)` | 특정 run 내 job 목록 조회 |
| `GetWorkflowJob(ctx, client, owner, repo string, jobID int64) (*github.WorkflowJob, error)` | job 단건 상세 조회(어느 step에서 실패했는지) |
| `GetWorkflowJobLogsURL(ctx, client, owner, repo string, jobID int64) (*url.URL, error)` | job 로그 내용을 서빙하는 presigned URL 조회. URL은 별도 인증 없이 바로 GET으로 로그 내용을 받을 수 있다(짧은 시간 후 만료) |
| `RerunWorkflowJob(ctx, client, owner, repo string, jobID int64) error` | 실패/취소된 job 하나 재시도 |
| `RerunFailedWorkflowJobs(ctx, client, owner, repo string, runID int64) error` | run 내 실패한 job을 모두 재시도(`pkg/gitlab`의 `RetryPipelineBuild`와 동일 의미). 이미 성공한 job은 건드리지 않는다 |
| `CancelWorkflowRun(ctx, client, owner, repo string, runID int64) error` | 실행 중인 run을 취소. `RerunFailedWorkflowJobs`로 되돌릴 수 있다. GitHub Actions는 job 단위 취소 엔드포인트가 없어 항상 run 단위다 |

특정 워크플로우 파일 기준으로 실행 이력을 좁히는 조회(`ListWorkflowRunsByID`/`ListWorkflowRunsByFileName`), 트리거(`CreateWorkflowDispatchEvent*`), 아티팩트 다운로드, 로그 전체(zip) 다운로드는 감싸지 않는다. 재시도·취소·job 로그 조회는 AI가 워크플로우 실패를 모니터링·복구하는 용도로 추가했다 — 취소는 재시도로 되돌릴 수 있는 동작이라 삭제처럼 비가역적인 위험은 없다(사용자 확인, 2026-07-22).

`GetWorkflowJobLogsURL`은 `go-github`의 `GetWorkflowJobLogs`를 그대로 감싼 것으로, SDK가 별도로 로그 내용을 내려받아 반환하지 않는다 — 필요하면 호출자가 반환된 URL로 직접 GET한다.

### 웹훅 (webhook.go)

| 함수 | 설명 |
|---|---|
| `ApplyWebhooks(ctx, client, owner, repo string, hooks []WebhookInput) error` | 저장소 웹훅을 선언적으로 적용(URL 기준으로 기존 웹훅과 비교해 없는 것만 생성) |
| `ValidateAndParseWebhook(r *http.Request, secret string) (any, error)` | 수신 웹훅의 HMAC 서명(`X-Hub-Signature-256`)을 검증하고 `X-GitHub-Event` 헤더 기준으로 페이로드를 구체 타입(`*github.IssuesEvent` 등)으로 파싱 |

**`pkg/gitlab`과 다르게 이 패키지는 웹훅 페이로드 파싱도 감싼다.** GitLab 웹훅은 서명 검증이 없어 `gitlab.ParseWebhook` 직접 호출로 충분했지만, GitHub 웹훅은 시크릿 기반 HMAC 서명 검증이 필수이기 때문에 검증+파싱을 하나로 묶는 실질적인 조합 가치가 있다.

### Secrets (secret.go)

| 함수 | 설명 |
|---|---|
| `ApplySecrets(ctx, client, owner, repo string, secrets []SecretInput) error` | 저장소 Actions Secret을 선언적으로 적용. `GetRepoPublicKey`로 받은 공개키로 각 값을 `golang.org/x/crypto/nacl/box.SealAnonymous` 암호화해 `CreateOrUpdateRepoSecret`(upsert)로 등록 |

**`pkg/gitlab`의 `ApplyVariables`와 달리 항상 덮어쓴다.** GitHub Secrets API는 값을 절대 평문으로 돌려주지 않아 기존 값과 비교할 방법이 없다 — webhook/variable처럼 변경분만 골라 갱신하지 못하고 매번 재암호화해 upsert한다. 결과 상태는 여전히 idempotent(같은 입력이면 같은 최종 상태)다.

## 범용 호출 경로 (raw.go)

| 시그니처 | 설명 |
|---|---|
| `Raw(ctx, client *github.Client, method, path string, query url.Values, body []byte) (*RawResponse, error)` | 클라이언트의 host·인증으로 REST 엔드포인트를 그대로 호출 |

- `path`는 API 루트(github.com은 `api.github.com`, Enterprise는 `/api/v3`) 뒤 부분이다(예: `/repos/o/r/rulesets`). 앞에 `/`가 없거나 `://`가 있으면 요청 없이 거부한다 — 인증 정보가 다른 호스트로 새지 않게 한다.
- `DELETE`(대소문자 무시)는 요청 없이 `ErrDeleteNotSupported`. 그 밖의 메서드·경로는 거르지 않는다 — 위험 판정은 호출하는 쪽(CLI) 몫이다.
- 경로의 `?query`는 `query`와 합쳐진다.
- 본문은 유효한 JSON이어야 하고(go-github가 `application/json`으로 보내며 끝에 개행이 붙는다), 4xx·5xx는 라이브러리 오류 그대로 — `*github.ErrorResponse`·`*github.RateLimitError`.
- 성공은 `RawResponse{StatusCode, Header, Body}`.

## 삭제(Delete) 기능은 제공하지 않는다

이 SDK 고유 정책이다 (`../../CLAUDE.md` 참고). `DeleteIssue`/`DeleteComment`/`DeleteRepo`/`DeleteHook` 등은 감싸지 않는다 — 필요한 소비 프로젝트는 go-github를 직접 호출해 자체 구현한다.

## 범위 밖

- GitHub Actions 워크플로우 **트리거**, 아티팩트·전체 로그(zip) 다운로드(job 단위 재시도·취소·로그 URL 조회는 workflow.go가 지원, 위 참고), Release, Organization/Team 관리 — go-github-cli 요구사항이 구체화되면 별도 작업으로 추가한다.
