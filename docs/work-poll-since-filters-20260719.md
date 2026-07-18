# 작업 계획 — 목록 조회에 since 필터 추가 (2026-07-19)

## 배경

`go-mcp-server`에서 `gitlab-poll-mcp`/`github-poll-mcp`(신설 예정, `go-mcp-server`의 `docs/work-*-poll-mcp-*.md` 참고)가 이슈·MR·워크플로우 실행을 주기적으로 폴링해야 한다. 폴링은 매 tick마다 "커서 이후 항목만" 가져와야 효율적인데, 이 SDK의 목록 조회 함수들은 정렬(`Sort`/`OrderBy`)만 노출하고 시간 기준 필터는 노출하지 않는다.

기반 라이브러리 확인 결과:

| 대상 | 기반 라이브러리에 실제 지원 여부 |
|---|---|
| GitLab 이슈 목록 (`xanzy/go-gitlab` `ListProjectIssuesOptions`) | `UpdatedAfter *time.Time` 있음 (`updated_after` 쿼리) |
| GitLab MR 목록 (`ListProjectMergeRequestsOptions`) | `UpdatedAfter *time.Time` 있음 |
| GitHub 이슈 목록 (`go-github` `IssueListByRepoOptions`) | `Since time.Time` 있음 (`since` 쿼리 — 지정 시각 이후 업데이트된 이슈) |
| GitHub PR 목록 (`PullRequestListOptions`) | **시간 필터 없음** — API 자체에 없어 SDK로도 못 채운다. 소비 쪽(폴링 서비스)이 정렬+클라이언트 사이드 스캔으로 처리해야 한다 |
| GitHub workflow run 목록 (`ListWorkflowRunsOptions`) | `Created string` 있음 (GitHub 날짜 qualifier 문법, 예: `">=2026-07-19T00:00:00Z"`) |

즉 이슈/MR/workflow_run 3곳은 기반 라이브러리가 이미 필터를 지원하는데 이 SDK 래퍼만 노출을 안 하고 있었다 — 사용자 확인 후 SDK를 먼저 채우기로 결정(2026-07-19, `go-mcp-server` 세션).

## 변경 대상 (공개 심볼)

| 패키지 | 구조체 | 추가 필드 | 매핑 대상 |
|---|---|---|---|
| `pkg/gitlab` | `ListIssuesInput` | `UpdatedAfter *time.Time` | `opt.UpdatedAfter` |
| `pkg/gitlab` | `ListMergeRequestsInput` | `UpdatedAfter *time.Time` | `opt.UpdatedAfter` |
| `pkg/github` | `ListIssuesInput` | `Since time.Time` | `opt.Since` (zero value면 생략) |
| `pkg/github` | `ListWorkflowRunsInput` | `Created string` | `opt.Created` |

GitHub PR 목록(`ListPullRequestsInput`)은 범위에서 제외 — 기반 라이브러리에 대응하는 필드가 없어 SDK가 채울 수 없다. 소비 쪽(폴링 서비스)이 `Sort=updated&Direction=desc`로 받아 정렬된 목록을 커서 이전 항목이 나올 때까지 페이지 단위로 스캔하는 방식으로 처리한다.

## 변경 내용

- `pkg/gitlab/issue.go`: `ListIssuesInput`에 `UpdatedAfter *time.Time` 추가, `ListIssues`에서 `if in.UpdatedAfter != nil { opt.UpdatedAfter = in.UpdatedAfter }`
- `pkg/gitlab/mr.go`: `ListMergeRequestsInput`에 `UpdatedAfter *time.Time` 추가, `ListMergeRequests`에서 동일 패턴
- `pkg/github/issue.go`: `ListIssuesInput`에 `Since time.Time` 추가, `ListIssues`에서 `if !in.Since.IsZero() { opt.Since = in.Since }`
- `pkg/github/workflow.go`: `ListWorkflowRunsInput`에 `Created string` 추가, `ListWorkflowRuns`에서 `opt.Created = in.Created`
- `pkg/gitlab/README.md`, `pkg/github/README.md`의 해당 함수 표에 필드 설명 갱신
- `docs/design.md`의 "컴포넌트 역할과 현재 상태" 표는 갱신 불필요(기존 함수 시그니처 확장이라 큰 틀은 그대로) — "비자명한 설계 결정"에 이번 추가 이유만 한 항목 추가

## 진행 상태

- [x] 작업 계획 수립
- [x] `pkg/gitlab` 변경 + `go build`/`go vet`/`go test`
- [x] `pkg/github` 변경 + `go build`/`go vet`/`go test`
- [x] README 갱신
- [x] `docs/design.md` "비자명한 설계 결정"에 항목 추가
- [ ] 버전 태그 (`pkg/gitlab/vX.Y.Z`, `pkg/github/vX.Y.Z`) — 태그 push는 사용자 확인 후 진행
