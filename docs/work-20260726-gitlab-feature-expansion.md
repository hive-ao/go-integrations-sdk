# 작업 계획: pkg/gitlab 기능 확장 (담당자·리뷰어/마일스톤/검색 등)

## 배경

MR 리뷰어 지정 기능이 없다는 이슈가 반복적으로 발생했다. 확인해보니 `xanzy/go-gitlab`은 `AssigneeIDs`(다중 담당자)·`ReviewerIDs`를 MR Create/Update 옵션에 이미 갖고 있는데(merge_requests.go:691-692, 736-737), `pkg/gitlab`의 `CreateMergeRequestInput`/`UpdateMergeRequestInput`은 단일 `Assignee` 문자열만 받고 리뷰어 필드 자체가 없었다. go-gitlab-cli도 `--assignee` 플래그만 있고 `--reviewer`는 없다.

이런 "라이브러리엔 있고 삭제도 아닌데 안 뚫린" 기능이 또 있을지 xanzy 전체 서비스 목록(150개 파일)을 훑어 후보를 추렸고, 위험성(삭제/강제 히스토리 변경/소유권 이동)이 있는 항목을 제외한 목록을 사용자에게 제시해 승인받았다(2026-07-26).

## 범위 (사용자 승인, 2026-07-26)

**포함:**

- MR 담당자·리뷰어 다중 지정
- 마일스톤 (List/Get/Create/Update, Delete 제외)
- 전역 검색 (이슈/MR/커밋/프로젝트)
- 시간 추적 (이슈/MR 공용 estimate/spent)
- 커밋 상태 (GetCommitStatuses/SetCommitStatus)
- 리소스 변경 이력 (label/state/milestone 변경 로그, read-only)
- 저장소 트리/디렉토리 목록 조회
- Releases 조회/생성 (Delete 제외, 태그 자동생성 부작용 문서화)
- 커밋 목록/비교(Compare)/커밋 코멘트

**제외 (사용자 판단):**

- Todo(할 일 목록), 이슈 연결(Issue Links), Award Emoji, Draft Notes, MR Rebase, 이슈 이동(Move)

**대상 저장소 3단:** `pkg/gitlab`(SDK) → `go-gitlab-cli`(CLI 커맨드/플래그) → `go-mcp-server`의 `gitlab-mcp`(MCP 툴 등록). 이 문서는 SDK 작업만 상세히 다루고, CLI/MCP는 각 저장소의 work 문서로 별도 기록한다.

## 작업 항목 — pkg/gitlab

### mr.go — 담당자·리뷰어 다중 지정

- [x] `CreateMergeRequestInput`/`UpdateMergeRequestInput`에 `Assignees []string`(다중), `Reviewers []string` 추가 — 기존 단일 `Assignee` 필드는 하위 호환을 위해 유지하되 `Assignees`와 동시 사용 시 에러 처리
- [x] `resolveUserIDs` 재사용(issue.go에 이미 존재)해 username → ID 변환

### milestone.go (신규)

- [x] `ListMilestones`/`GetMilestone`/`CreateMilestone`/`UpdateMilestone` (프로젝트 단위). Delete 제외
- [x] `UpdateIssueInput`/`UpdateMergeRequestInput`에 `Milestone *string`(마일스톤 title) 필드 추가

### search.go (신규)

- [x] `SearchIssues`/`SearchMergeRequests`/`SearchCommits`/`SearchProjects` — 프로젝트/그룹/전역 스코프를 `Scope` 필드로 통일

### time_stats.go (신규)

- [x] 이슈/MR 공용 `SetTimeEstimate`/`ResetTimeEstimate`/`AddSpentTime`/`ResetSpentTime`/`GetTimeSpent`

### commit.go (신규)

- [x] `ListCommits`/`GetCommit`/`CompareBranches`/`GetCommitComments`/`PostCommitComment`
- [x] `GetCommitStatuses`/`SetCommitStatus`

### resource_events.go (신규)

- [x] 이슈/MR의 라벨/상태/마일스톤 변경 이력 read-only 조회 (`ListIssueLabelEvents` 등)

### file.go 확장

- [x] `ListRepositoryTree` — 디렉토리/파일 목록 조회 (재귀 옵션 포함)

### release.go (신규)

- [x] `ListReleases`/`GetRelease`/`CreateRelease`/`UpdateRelease`. Delete 제외. `CreateRelease`가 태그를 자동 생성할 수 있다는 부작용을 doc comment/README에 명시

### 문서

- [x] `docs/design.md` — pkg/gitlab 절에 신규 파일들 반영
- [x] `pkg/gitlab/README.md` — API 표 갱신
- [x] `CHANGELOG.md`, `changelog/20260726.md`

## 완료 기준

- [x] `go build`/`go vet` 통과
- [x] 문서 갱신 후 사용자 확인 커밋
