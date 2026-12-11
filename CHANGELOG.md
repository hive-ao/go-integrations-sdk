# Changelog

## 2026-12-11 (pkg/dooray)

메신저 채널 메시지 읽기 추가 — `ListChannelMessages`(`BeforeID`·`AfterID`·`Size`, `HasMore`)·`ListChannelMessagesSince`(`since` 이후 `limit`건, `MessengerMessagePage`로 돌려주고 `HasMore`가 「`limit`건 밖에 더 있다」를 알린다), `MessengerMessage`·`MessengerMessagePage`. 공식 문서에 없는 `GET /messenger/v1/channels/{id}/logs`를 실측해 감쌌다. 기존 함수는 그대로다. 상세는 `changelog/20261211.md`. 버전 미발행.

## 2026-11-12 (범용 호출 경로 호스트 탈출 차단 — 9개 패키지)

`Raw`·`Call`이 `//`로 시작하거나 `\`를 포함하는 경로를 요청 없이 거부하고, 조립된 최종 URL의 스킴·호스트가 기반 URL과 다르면 요청 없이 오류를 돌려준다(`///other.host/x`가 인증 헤더와 함께 다른 호스트로 가던 문제). cloudflare `Client`는 기반 URL을 보관한다. 상세는 `changelog/20261112.md`. 버전 미발행.

## 2026-11-12 (pkg/ga4 · pkg/youtube · pkg/slack)

범용 호출 경로 추가 — ga4·youtube는 `(*Client).Raw(ctx, api, method, path, query, body)`(`api`로 호스트 선택), slack은 `(*Client).Call(ctx, apiMethod, params)`. `DELETE`·`delete*` 메서드는 `ErrDeleteNotSupported`, 절대 URL·잘못된 경로는 요청 없이 거부. 기존 함수는 그대로다. 상세는 `changelog/20261112.md`. 버전 미발행.

## 2026-11-12 (pkg/gitlab · pkg/github · pkg/cloudflare)

범용 호출 경로 추가 — gitlab·github는 `Raw(ctx, client, method, path, query, body)` 함수, cloudflare는 `(*Client).Raw(...)`. `DELETE`는 `ErrDeleteNotSupported`, 절대 URL·`/` 없는 경로는 요청 없이 거부. 기존 함수는 그대로다. 상세는 `changelog/20261112.md`. 버전 미발행.

## 2026-11-12 (pkg/dooray · pkg/grafana · pkg/sonarqube)

범용 호출 경로 `(*Client).Raw(ctx, method, path, query, body)` 추가 — 호스트 뒤 경로를 그대로 호출하고 `RawResponse`를 돌려준다. `DELETE`는 `ErrDeleteNotSupported`, 절대 URL·`/` 없는 경로는 요청 없이 거부. 기존 함수는 그대로다. 상세는 `changelog/20261112.md`. 버전 미발행.

## 2026-11-06 (pkg/github)

`FastForwardPullRequest` 추가 — PR을 fast-forward로 병합(base ref를 head SHA로 이동), `ErrPullRequestNotOpen`·`ErrHeadSHAMismatch`·`ErrNotFastForward`. `MergePullRequest`는 그대로. 상세는 `changelog/20261106.md`. 버전 미발행.

## 2026-11-05 (pkg/slack)

스레드 읽기 지원 — `Message.ReplyCount`·`LatestReply`, 기간·커서 단위 조회 `ListMessagesPage`, 부모 + 최근 N개 답글 `ListThreadRepliesLatest`, 채널 이름 조회 `FindChannelByName`·`ErrChannelNotFound`. 기존 함수 시그니처는 그대로다. 상세는 `changelog/20261105.md`. 버전 미발행(다음 태그 후보 `pkg/slack/v0.3.0`).

## 2026-11-05 (pkg/dooray)

위키 페이지 참조자 지원 — `CreateWikiPage` 가변 인자 `referrerIDs`, `SetWikiPageReferrers` 추가, `WikiPageDetail.Referrers`. 상세는 `changelog/20261105.md`. 버전 미발행.

## 2026-10-27 (pkg/aws)

Secrets Manager 조회 추가 — `ListSecrets`·`GetSecretValue`, `IsNotFound`가 `ResourceNotFoundException`도 판별. 상세는 `changelog/20261027.md`. 버전 미발행.

## 2026-10-27 (pkg/aws)

`GetECRRepositoryPolicy` 추가 — ECR 리포 정책 JSON 조회. 상세는 `changelog/20261027.md`. 버전 미발행.

## 2026-10-26 (pkg/aws)

ECR 조회 추가 — `ListECRRepositories`·`GetECRRepositories`·`ListECRImages`·`IsNotFound`. 상세는 `changelog/20261026.md`. 버전 미발행.

## 2026-10-20 (pkg/github)

`ArchiveRepo` 추가 — 저장소 아카이브(해제는 API 미지원). 상세는 `changelog/20261020.md`. 버전 미발행.

## 2026-10-20 (pkg/gitlab)

`ArchiveProject`·`UnarchiveProject` 추가 — 프로젝트 아카이브/해제. 상세는 `changelog/20261020.md`. 버전 미발행.

## 2026-10-18 (pkg/aws)

`ListCodeDeployDeployments` 추가 — CodeDeploy 배포 그룹의 최근 배포 조회. 상세는 `changelog/20261018.md`. 버전 미발행.

## 2026-10-17 (pkg/gitlab)

`GetPipelineTestReportSummary` 추가 — `test_report_summary`(DB 기반) 조회. JUnit 아티팩트 만료와 무관하다. 버전 미발행.

## 2026-10-17 (pkg/gitlab)

`GetPipelineTestReport` 추가 — 파이프라인 JUnit 테스트 리포트(개수·test_suites) 조회. 버전 미발행(Unreleased).

## 2026-10-17 (pkg/aws)

`aws.New`가 정적 자격증명만 받는다(표준 체인 제거, 호환 깨짐). 상세는 `changelog/20261017.md`.

## 2026-10-10 (pkg/github)

`NewClientWithBaseURL` 추가 — baseURL로 GitHub Enterprise 지원. 상세는 `changelog/20261010.md`.

## 2026-10-09 (pkg/youtube)

`pkg/youtube` 신설 — YouTube Data v3·Analytics v2 클라이언트(조회·재개 가능 업로드·수정·재생목록·댓글 답글·자막·통계, OAuth 사용자 동의). 상세는 `changelog/20261009.md`.

## 2026-10-09 (pkg/coverage)

`pkg/coverage` 신설 — 커버리지 보고서 파서 4종과 바뀐 줄 교차. 상세는 `changelog/20261009.md`.

## 2026-10-09 (pkg/aws)

`pkg/aws` 신설 — 공식 `aws-sdk-go-v2` 기반 조회 전용 AWS 클라이언트. 상세는 `changelog/20261009.md`.

## 2026-10-09 (pkg/cloudflare)

`pkg/cloudflare` 신설 — 공식 `cloudflare-go/v4` 기반 조회 + DNS 레코드 추가 클라이언트. 상세는 `changelog/20261009.md`.

## 2026-10-09 (pkg/sonarqube)

`pkg/sonarqube` 신설 — 조회 전용 SonarQube 클라이언트(Server·Cloud 공용: 프로젝트·품질 게이트·이슈·지표·파일별 커버리지·미커버 줄·규칙). 상세는 `changelog/20261009.md`.

## 2026-10-09

`pkg/ga4` 신설 — `google.golang.org/api` 생성 클라이언트 기반 조회 전용 GA4 클라이언트(계정 요약·속성·메타데이터·보고서·실시간 보고서·호환성 검사). 상세는 `changelog/20261009.md`.

## 2026-10-08

`pkg/dooray`에 일반 토큰 구성원 검색 `SearchMembers`(`GET /common/v1/members`, name·email·userCode 필터, 전 페이지 순회)와 단건 조회 `GetMember`(기존 비공개 `fetchMemberDetail` 공개)를 추가했다. 이름→organizationMemberId 조회로 메신저 DM 대상을 특정하기 위한 것이다. 상세는 `changelog/20261008.md`.

## 2026-09-09

`pkg/dooray/v0.7.0` 태그 발행(사용자 승인). go-dooray-cli의 `go.mod`를 이 버전으로 갱신하는 과정에서 그 저장소가 오래전(`v0.3.0`에 멈춘 채)부터 CI가 계속 실패 중이었다는 것을 발견해 함께 복구했다 — go-dooray-cli 쪽 상세는 그 저장소 CHANGELOG 참고.

## 2026-09-08

`pkg/dooray`에 드라이브(Drive) API 신설(`drive.go`) — 드라이브·파일 조회, 폴더 생성, 파일 업로드·다운로드·새 버전 업로드, 복사·이동, 공유링크 CRU(삭제 제외). 업로드·다운로드·버전갱신 3개만 별도 호스트(`fileHost`, `Client.SetFileHost`)를 쓰도록 분리했다 — Go `http.Client`가 크로스호스트 리다이렉트에서 `Authorization` 헤더를 제거하는 동작 때문에 Dooray의 307 응답을 자동 팔로우에 맡길 수 없어서다. `ProjectListItem`/`ProjectInfo`에 `DriveID` 필드도 추가(이미 오던 응답 필드를 마저 파싱).

실 토큰 라이브 테스트로 읽기 전용 엔드포인트를 검증하는 과정에서 `DownloadFile`/`UploadFile`/`UpdateFileContent`가 항상 404였던 버그(`file-api.dooray.com`의 실제 경로에 문서엔 없던 `/downloads`·`/uploads` 세그먼트가 필요했음)를 발견해 수정했다. 나머지 오픈 이슈(멤버 필드 철자, `totalCount`/`revision` 유무)도 대부분 확정됐다 — 멀티파트 업로드 필드명만 쓰기 작업이라 미검증 상태로 남았다. 상세 내용은 `changelog/20260908.md` 참고.

## 2026-08-23

`pkg/kafka` 신설 — `twmb/franz-go`/`kadm` 기반 조회 전용 Kafka 클라이언트(클러스터·토픽·
컨슈머 그룹 메타데이터 + 컨슈머 그룹 미가입 메시지 조회). 상세 내용은
`changelog/20260823.md` 참고.

`pkg/slack` 신설 — `slack-go/slack` v0.29.0 기반 Slack 클라이언트(채널·스레드·사용자 조회 +
메시지 송신). Socket Mode(수신)·메시지 삭제 없음. 상세 내용은 `changelog/20260823.md` 참고.

`pkg/grafana` 확장 — Prometheus 메트릭 쿼리, Alerting 규칙/컨택트 포인트/발화 알림 조회,
Annotations, Tempo 트레이스 검색 함수 18개 추가. 전부 데이터소스 타입별 프록시 경로만
쓴다(`/api/ds/query` 범용 실행기 금지 원칙 유지). 상세 내용은 `changelog/20260823.md` 참고.

`pkg/crypto` 신설 — Google Tink 기반 외부 연동 키(API 토큰·시크릿) 암복호화. 결정적(AES-SIV)·
무작위(AES-GCM), `v1:` 접두, `local`/`kms` 키 소스 분기. `frefins-spring-boot2-crypto`(Java)를
참고 구현으로 삼되 레거시 dual-read·ORM 자동 적용은 가져오지 않았다. 상세 내용은
`changelog/20260823.md` 참고.

`pkg/kafka/v0.1.0`·`pkg/slack/v0.1.0`·`pkg/grafana/v0.3.0` 태그 발행. CI 빌드 매트릭스에
빠져 있던 `pkg/auth`/`pkg/kafka`/`pkg/slack`을 보강. `pkg/slack`에 폴링용
`ListMessagesSince` 추가(`v0.2.0`) — 상세 내용은 `changelog/20260823.md` 참고.

## 2026-08-19

`pkg/auth`의 `AuthURL()`에 `prompt=select_account` 추가(non-breaking) — go-devopsman 운영에서
사파리·엣지로 로그인하면 콜백 이후에도 계속 `/login`으로 튕겨나오는 문제 조사 중 "구글의 무상호작용
자동 리다이렉트가 사파리·엣지의 bounce tracking 방지에 걸린다"는 가설로 추가했으나, 실제 원인은
go-devopsman 운영 `config.yaml`의 `oidc.cookie_domain` 오타였다(이 SDK와 무관, 정정 내용은
`changelog/20260819.md` 참고). `prompt=select_account`는 되돌리지 않고 유지한다 — 로그인마다
계정 선택을 강제하는 것 자체는 무해하고 실익도 있다.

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

