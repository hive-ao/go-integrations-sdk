# 작업 계획: pipeline/workflow job 재시도·로그 조회 추가 (GitLab/GitHub)

## 배경

파이프라인 상태 확인/재시도를 위해 `pkg/gitlab`/`pkg/github`에 없는 기능을 GitLab REST API curl로 직접 호출해서 우회하고 있었다.

1. Job 재시도 — `pkg/gitlab/pipeline.go`는 조회 전용으로 설계돼 있어 재시도 기능이 없다.
2. Job 실패 로그(trace) 조회 — `GetJob`은 상태만 반환하고 로그 내용은 없다.

`docs/design.md`의 기존 결정("트리거·재시도·취소는 제외")을 뒤집는 변경이라 범위를 사용자와 확인했다(2026-07-22).

## 범위 (사용자 확인, 2026-07-22)

- GitLab + GitHub 둘 다 대상.
- GitHub job 로그 조회는 presigned URL만 반환한다 (`go-github`의 `GetWorkflowJobLogs`가 원래 URL만 주고 내용을 안 받아오는 것과 동일한 방식 — SDK가 별도로 net/http를 호출해 내용을 followed하지 않음).
- 단일 job 재시도 외에 파이프라인/워크플로우 런 **전체** 재시도(실패한 job만 다시 실행)도 함께 추가한다.
- Cancel(취소)류는 처음엔 실행 중인 작업을 중단시키는 위험성 있는 변경으로 판단해 제외했으나, 사용자가 "취소는 위험성이 없다"(재시도로 되돌릴 수 있어 삭제와 다름)고 정정해 함께 추가하기로 했다(2026-07-22). Delete류는 저장소 정책상 항상 제외.

## 작업 항목

### pkg/gitlab/pipeline.go

- [x] `RetryJob(client, projectPath, jobID) (*gitlab.Job, error)` — `JobsService.RetryJob` 래핑
- [x] `GetJobTrace(client, projectPath, jobID) (string, error)` — `JobsService.GetTraceFile` 래핑, `*bytes.Reader` → string
- [x] `RetryPipelineBuild(client, projectPath, pipelineID) (*gitlab.Pipeline, error)` — `PipelinesService.RetryPipelineBuild` 래핑 (실패/취소된 job만 재시도, GitLab UI의 "Retry" 버튼과 동일 동작)
- [x] `CancelJob(client, projectPath, jobID) (*gitlab.Job, error)` — `JobsService.CancelJob` 래핑
- [x] `CancelPipelineBuild(client, projectPath, pipelineID) (*gitlab.Pipeline, error)` — `PipelinesService.CancelPipelineBuild` 래핑

### pkg/github/workflow.go

- [x] `RerunWorkflowJob(ctx, client, owner, repo, jobID int64) error` — `ActionsService.RerunJobByID` 래핑
- [x] `GetWorkflowJobLogsURL(ctx, client, owner, repo, jobID int64) (*url.URL, error)` — `ActionsService.GetWorkflowJobLogs` 래핑 (maxRedirects=1 고정, URL만 반환)
- [x] `RerunFailedWorkflowJobs(ctx, client, owner, repo, runID int64) error` — `ActionsService.RerunFailedJobsByID` 래핑 (GitLab의 `RetryPipelineBuild`와 동일 의미: 실패한 job만 재시도)
- [x] `CancelWorkflowRun(ctx, client, owner, repo, runID int64) error` — `ActionsService.CancelWorkflowRunByID` 래핑 (GitHub Actions는 job 단위 취소가 없어 run 단위만 존재)

### 문서

- [x] `docs/design.md` — pipeline.go/workflow.go 절에 반영 (조회 전용 → 재시도/로그 조회 추가로 갱신), "비자명한 설계 결정"에 이번 범위 확장 이유 기록
- [x] `pkg/gitlab/README.md`, `pkg/github/README.md` — 신규 함수 사용법 추가
- [x] `CHANGELOG.md`, `changelog/20260722.md`

## 완료 기준

- [x] `go build`/`go vet` 통과 (두 모듈)
- [x] 문서 갱신 후 사용자 확인 커밋 — `222c981`(계획), `d8b576e`(구현)
- [x] 버전 태그 — `pkg/gitlab/v0.10.0`, `pkg/github/v0.7.0` 발행 및 push 완료(go-gitlab-cli/go-github-cli가 소비할 수 있도록, 2026-07-22)
