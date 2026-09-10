# pkg/dooray 드라이브(Drive) 연동

## 배경

사용자가 Dooray 드라이브 연동을 SDK(`go-integrations-sdk`)·CLI(`go-dooray-cli`)·MCP(`go-mcp-server`의 `dooray-mcp`) 세 저장소 모두에 추가해달라고 요청했다(2026-09-08). 이 문서는 그중 SDK(`pkg/dooray`) 부분의 구현 계획이다. 기능 전체 진행 상태는 [`docs/features/dooray-drive.md`](../features/dooray-drive.md) 참고 — SDK가 없으면 CLI가, CLI가 없으면 MCP가 만들어지지 않으므로 이 저장소가 선행 작업이다.

API 사양 출처: `/Volumes/Develop/workspace/devtools/docs/apis/Dooray API.md`의 "Drive" 절(3375~4109행, `## Drive > Drives`/`## Drive > Files`/`## Drive > Drives > Files`/`## Drive > Drives > Files > SharedLinks`).

## 범위

### 포함할 엔드포인트 → SDK 메서드 매핑

| 엔드포인트 | 메서드(안) | 비고 |
|---|---|---|
| `GET /drive/v1/drives` | `ListDrives(opts ListDrivesOptions) ([]Drive, int, error)` | `ProjectID`/`Type`/`Scope`/`State` 필터 |
| `GET /drive/v1/drives/{drive-id}` | `GetDrive(driveID string) (*DriveDetail, error)` | `Members`(조직멤버ID+역할) 포함 |
| `GET /drive/v2/drives/{drive-id}/changes` | `GetDriveChanges(driveID string, opts DriveChangesOptions) ([]DriveChange, error)` | `LatestRevision`/`FileID`/`Size`. `tag.go`의 페이지 순회 없음 — 커서 기반, 폴링 소비자(향후 `dooray-poll-mcp` 확장 후보)를 염두에 둔 시그니처로 설계 |
| `GET /drive/v1/files/{file-id}?media=meta` | `GetFileMeta(fileID string) (*File, error)` | `wiki.go`의 `GetWikiPage(pageID)`와 동일한 패턴 — drive-id 없이 file-id만으로 조회, 응답의 `driveId`로 이후 다운로드 등에 사용 |
| `GET /drive/v1/drives/{drive-id}/files` | `ListDriveFiles(driveID string, opts ListDriveFilesOptions) ([]File, int, error)` | `Type`(=folder)/`SubTypes`/`ParentID`/`Page`/`Size` |
| `GET /drive/v1/drives/{drive-id}/files/{file-id}?media=meta` | `GetDriveFile(driveID, fileID string) (*File, error)` | |
| `GET /drive/v1/drives/{drive-id}/files/{file-id}?media=raw` | `DownloadFile(driveID, fileID string) (io.ReadCloser, error)` | **`fileHost` 사용** — 아래 "설계 결정" 참고. 호출자가 `Close()` 책임 |
| `POST /drive/v1/drives/{drive-id}/files?parentId={}` | `UploadFile(driveID, parentID, filename string, r io.Reader) (*File, error)` | **`fileHost` 사용**, multipart, 1건씩만 |
| `PUT /drive/v1/drives/{drive-id}/files/{file-id}?media=raw` | `UpdateFileContent(driveID, fileID, filename string, r io.Reader) (*FileVersion, error)` | **`fileHost` 사용**, multipart, 응답은 `{id, version}`뿐 |
| `PUT /drive/v1/drives/{drive-id}/files/{file-id}?media=meta` | `RenameFile(driveID, fileID, name string) error` | 이름 변경 전용(다른 메타 필드 변경 불가 — 문서상 `name`만 받음) |
| `POST /drive/v1/drives/{drive-id}/files/{folder-id}/create-folder` | `CreateFolder(driveID, parentFolderID, name string) (string, error)` | |
| `POST /drive/v1/drives/{drive-id}/files/{file-id}/copy` | `CopyFile(driveID, fileID, destDriveID, destFolderID string) error` | |
| `POST /drive/v1/drives/{drive-id}/files/{file-id}/move` | `MoveFile(driveID, fileID, destFolderID string) error` | `destFolderID="trash"`이면 휴지통 이동 — **삭제가 아니라 이동**이므로 포함 대상(아래 "삭제 정책 적용" 참고) |
| `POST /drive/v1/drives/{drive-id}/files/{file-id}/shared-links` | `CreateSharedLink(driveID, fileID string, in CreateSharedLinkInput) (string, error)` | `Scope`/`ExpiredAt`(필수) |
| `GET /drive/v1/drives/{drive-id}/files/{file-id}/shared-links` | `ListSharedLinks(driveID, fileID string, validOnly bool) ([]SharedLink, int, error)` | `valid` 파라미터 |
| `GET /drive/v1/drives/{drive-id}/files/{file-id}/shared-links/{link-id}` | `GetSharedLink(driveID, fileID, linkID string) (*SharedLink, error)` | |
| `PUT /drive/v1/drives/{drive-id}/files/{file-id}/shared-links/{link-id}` | `UpdateSharedLink(driveID, fileID, linkID string, in UpdateSharedLinkInput) error` | `ExpiredAt`/`Scope` |

### 제외 (삭제 정책 적용)

저장소 정책(`CLAUDE.md`: "새 패키지를 추가하거나 기존 패키지를 확장할 때 `Delete*`류 메서드를 만들지 않는다")에 따라 아래 2개 `DELETE` 엔드포인트는 감싸지 않는다.

- `DELETE /drive/v1/drives/{drive-id}/files/{file-id}` — 휴지통 파일 영구삭제
- `DELETE /drive/v1/drives/{drive-id}/files/{file-id}/shared-links/{link-id}` — 공유링크 삭제

`MoveFile`(휴지통으로 이동)은 위 두 영구삭제와 다르다 — 되돌릴 수 있는 상태 변경(`pkg/gitlab`/`pkg/github`의 Cancel류를 "조회 전용" 원칙에서 예외로 포함시킨 것과 같은 판단, `docs/design.md`의 2026-07-22 항목 참고)이므로 포함한다.

### 부수 변경 — 프로젝트→드라이브ID 해석 경로 보강

Dooray 프로젝트 목록 응답에는 이미 `"drive":{"id":""}`가 내려오지만(`docs/apis/Dooray API.md` 787행), SDK는 지금 `Wiki`만 파싱하고 버린다(`project.go:60-62`의 `ListProjects`, `task.go:45-47`의 `FindProject` 둘 다 동일). 위키 커맨드가 `--project CODE`를 `WikiID`로 바꾸는 것과 같은 경로로 드라이브 커맨드도 `--project CODE`를 `DriveID`로 바꿔야 하므로, 아래 두 곳에 필드를 추가한다(엔드포인트 추가 없음, 이미 오는 응답 필드를 마저 파싱하는 것뿐).

- `project.go`: `ProjectListItem`에 `DriveID string` 추가
- `task.go`: `ProjectInfo`에 `DriveID string` 추가 (`FindProject`가 반환)

## 설계 결정

### 1. 파일 업로드/다운로드/버전갱신은 별도 호스트(`file-api.dooray.com`)를 쓴다

API 문서가 "파일 업로드/다운로드는 `file-api.dooray.com`에서 수행해야 함, 일반 호스트로 호출하면 307"이라고 명시한다(3573·3699·3781행). 이 307을 Go `http.Client` 기본 동작(자동 리다이렉트 팔로우)에 맡기면 안 된다 — **Go는 리다이렉트 대상 호스트가 원래 요청과 다르면 `Authorization` 헤더를 자동으로 제거한다**(`net/http` 보안 동작). 즉 일반 호스트로 호출해 307을 따라가면 `file-api.dooray.com`에는 인증 헤더 없이 요청이 가서 401로 실패한다. 따라서:

- `Client`에 `fileHost` 필드를 추가하고 `New(host, token)` 시점에 `https://api.dooray.com` → `https://file-api.dooray.com` 규칙으로 기본값을 유도하되, `SetFileHost(host string)`(옵션 세터, `SetSendPacing`과 같은 패턴)로 오버라이드 가능하게 한다. 소비 프로젝트 설정(`dooray.host`)이 기본 SaaS 도메인이 아닐 가능성(사내 프록시 등)에 대비한 탈출구다.
- `UploadFile`/`DownloadFile`/`UpdateFileContent` 3개만 `fileHost`를 쓰고, 나머지 Drive 메서드는 기존 `c.host`를 그대로 쓴다.

### 2. 스트리밍 다운로드용 새 HTTP 헬퍼 필요

기존 `doHTTP`(`client.go:114`)는 항상 `io.ReadAll`로 응답 전체를 메모리에 읽는다 — 메타데이터(JSON)는 작아서 문제없지만 파일 다운로드는 크기가 임의로 크므로 그대로 쓰면 안 된다. `DownloadFile`은 성공(200) 시 `resp.Body`를 닫지 않고 그대로 반환하는 별도 경로가 필요하고, 실패(>=400)일 때만 바디를 읽어 `APIError`를 구성해야 한다. `do`/`doHTTP`와 나란히 `getRaw(u string) (io.ReadCloser, error)` 형태의 헬퍼를 추가한다.

### 3. 업로드/버전갱신은 `mime/multipart`로 직접 구현 (외부 의존성 없음 원칙 유지)

`pkg/dooray`는 표준 라이브러리만 쓴다(`docs/design.md`의 "공유 표준"). `mime/multipart`(표준 라이브러리)로 단일 파트 전송을 구현한다 — 문서가 "업로드는 1개씩 진행해야 함"이라고 명시하므로 멀티파일 업로드는 애초에 지원 범위 밖이다.

## 라이브 테스트 결과 (2026-09-08, 실 Dooray 토큰·DEV 프로젝트 대상)

읽기 전용 엔드포인트를 실 토큰으로 검증했다. 쓰기 엔드포인트(업로드/이름변경/이동/복사/폴더생성/공유링크)는 아직 검증 전이다 — 사용자 승인 후 진행한다.

### 🔴 발견·수정한 실제 버그: `file-api.dooray.com`의 실제 경로에 `/downloads`·`/uploads` 세그먼트가 있다

API 문서(`Dooray API.md`)는 파일 업로드/다운로드가 `file-api.dooray.com`에서 처리된다고만 적었지, 그 호스트에서의 **경로가 `/drive/v1/...`와 다르다**는 사실은 어디에도 없었다. 실제로 `api.dooray.com`이 보내는 307의 `Location` 헤더를 직접 확인한 결과:

- 다운로드(`GET .../files/{id}?media=raw`) → `https://file-api.dooray.com/downloads/drive/v1/drives/{id}/files/{id}?media=raw`
- 업로드(`POST .../files?parentId=...`) → `https://file-api.dooray.com/uploads/drive/v1/drives/{id}/files?parentId=...`
- 버전갱신(`PUT .../files/{id}?media=raw`) → `https://file-api.dooray.com/uploads/drive/v1/drives/{id}/files/{id}`(**`?media=raw` 쿼리가 빠짐** — 다운로드의 GET과 다름)

즉 이전 구현(`c.fileHost + "/drive/v1/drives/..."`)은 항상 404였다 — 다운로드로 실제 재현해 확인했다(`DownloadFile` 호출 시 `404 status 404: null`). `DownloadFile`/`UploadFile`/`UpdateFileContent` 세 메서드를 `/downloads`·`/uploads` 프리픽스로 수정하고, 수정한 URL로 실제 파일(2.2MB PDF) 다운로드를 end-to-end로 재현해 성공을 확인했다. 단위 테스트(`drive_test.go`)의 mock 서버 경로도 함께 수정하고, `UpdateFileContent` 전용 테스트를 새로 추가했다(이전엔 없었음).

### 확정된 나머지 오픈 이슈

- **멀티파트 필드 이름**: 아직 미확정 — 업로드는 쓰기 작업이라 실행하지 않았다. 다운로드 버그와 별개로 남은 리스크.
- **`GetDrive`의 `Members[].organizationMemberId` 철자**: 실제 응답은 **정상 철자**(`organizationMemberId`)였다 — API 문서의 `organiationMemberId`(z 누락)는 문서 자체의 오탈자였다. `driveMemberRaw`의 방어적 폴백은 그대로 둔다(무해하고, 문서가 다시 이 오탈자로 바뀌어도 안전).
- **`GET /drive/v1/files/{file-id}?media=meta`의 `revision` 부재**: 확인됨 — 실제로 이 엔드포인트는 `revision`을 반환하지 않는다(문서 예시가 정확했다).
- **`ListDriveFiles`의 `totalCount`**: 확인됨 — 실제로 존재한다(문서 예시가 지면상 생략한 것이었다). `meta.total`이 정상적으로 채워지는 것을 확인했다.
- **`ListSharedLinks`의 `totalCount` 문자열 여부**: 미확인 — 대상 파일에 기존 공유링크가 없어 빈 배열만 확인했다. `json.Number` 방어적 파싱은 그대로 유지.
- **프로젝트→드라이브ID 캐시 마이그레이션**: 코드 버그는 아니지만 실사용 중 발견 — 이 기능 이전에 캐싱된 `cache.json`의 `ProjectEntry`(예: 기존 `DEV` 항목)에는 `driveId`가 없어, `--project` 플래그로 드라이브 커맨드를 쓰면 캐시가 24시간 TTL로 만료되기 전까지 "드라이브가 없습니다" 오류가 난다. `--refresh` 플래그나 `dooray-cli cache clear`로 즉시 우회 가능 — go-dooray-cli README에 안내 추가.

## 버전 태그 발행과 go-dooray-cli CI 복구 (2026-09-09)

`pkg/dooray/v0.7.0` 태그 발행 후 go-dooray-cli의 `go.mod`를 갱신하려다, **그 저장소의 `frefins/go-dooray-cli` 원격 `main` CI가 2026-08-22부터(이 드라이브 작업과 무관하게) 계속 실패 중이었다는 사실을 발견했다.** `go.mod`가 `pkg/dooray v0.3.0`(2026-07-16)에 멈춰 있는데 코드는 이미 그 이후 버전(v0.4.0~v0.6.0의 `Milestone`/`PostUserInput`/`ParentPostID` 등)을 쓰고 있어 CI의 `go vet`이 컴파일 자체를 못 하고 있었다 — `develop` 브랜치가 없어 이 실패가 그대로 `main`에 누적된 상태였다.

- `go get gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray@v0.7.0` + `go mod tidy`로 한 번에 v0.3.0→v0.7.0 갱신 — v0.4.0~v0.7.0 사이의 모든 기능 공백을 동시에 해소했다.
- go-dooray-cli 저장소에 커밋(`fix: pkg/dooray 의존성을 v0.3.0에서 v0.7.0으로 갱신`) 후 push, GitLab 파이프라인(6608) `success` 확인.
- 상세는 `go-dooray-cli/docs/tasks/20260908-dooray-drive-cli.md`(다른 저장소) 참고.

## 작업 순서

- [x] `client.go`: `fileHost` 필드, `SetFileHost`, `getRaw`, multipart POST/PUT 헬퍼 추가
- [x] `project.go`/`task.go`: `DriveID` 필드 보강 (위 "부수 변경")
- [x] `drive.go` 신설: 위 표의 타입 + 메서드 구현
- [x] 실 토큰으로 라이브 테스트(읽기 전용) — `/downloads`·`/uploads` 경로 버그 발견·수정, 나머지 오픈 이슈 대부분 확정 (위 "라이브 테스트 결과" 참고)
- [ ] 실 토큰으로 쓰기 엔드포인트 라이브 테스트(업로드/이름변경/이동/복사/폴더생성/공유링크) — **사용자가 보류 결정**(2026-09-08): 삭제 기능이 없어 만든 테스트 데이터를 되돌릴 방법이 없다는 점 때문에 지금은 하지 않기로 함. 재개하려면 이 항목부터 시작 — 멀티파트 폼 필드명(`file`로 가정)이 유일하게 남은 미확정 오픈 이슈
- [x] 가능한 범위에서 단위 테스트 (`drive_test.go` — 멤버 필드 오탈자 폴백, `totalCount` 문자열 파싱, 멀티파트 업로드/버전갱신 필드명·내용, 다운로드 스트리밍·에러 경로, `fileHost` 유도 규칙)
- [x] `pkg/dooray/README.md`에 "드라이브" 절 추가 (기존 절 형식 준수)
- [x] `docs/design.md`: "컴포넌트 역할과 현재 상태" 표 갱신 + "비자명한 설계 결정"에 `fileHost`/스트리밍 다운로드 판단 근거 추가
- [x] `CHANGELOG.md`/`changelog/20260908.md` 작성
- [x] 버전 태그 `pkg/dooray/v0.7.0` 발행(2026-09-09, 사용자 승인) — 동시에 go-dooray-cli의 `go.mod`가 오래전부터 `v0.3.0`에 멈춰있던 것도 함께 발견해 `v0.7.0`으로 갱신, CI 복구 확인(아래 참고)
