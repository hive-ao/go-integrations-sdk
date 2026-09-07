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

## 오픈 이슈 — 라이브 테스트로 확인 전엔 확정 아님

`~/.claude/guidelines/live-test.md` 절차대로, 아래는 실제 Dooray API 응답으로 검증 전까지는 "문서 기준 추정"이다.

- **멀티파트 필드 이름**: API 문서에 `multipart/form upload`라고만 적혀 있고 폼 필드명이 명시되지 않았다(3591행). 통상 `file`로 가정하고 구현한 뒤 실 토큰으로 1차 검증이 필요하다.
- **`GetDrive`의 `Members[].organizationMemberId` 오탈자**: 응답 예시가 `"organiationMemberId"`로 되어 있다(3460행, `z` 누락 — 대소문자 차이가 아니라 철자 누락이라 `webhook.go`가 쓰는 "camelCase만 정의하고 대소문자 무시 매칭에 맡긴다" 전략이 통하지 않는다). 실제 응답이 문서의 오탈자를 그대로 따르는지, 아니면 문서만 오탈자고 실제론 정상 철자인지 확인 후 구조체 태그를 확정한다. 확인 전에는 두 철자 필드를 모두 선언해두고 정상 철자가 비어있을 때만 오탈자 철자로 폴백하는 방어적 파싱(`drive.go`의 `driveMemberRaw`)으로 개발했다.
- **`GET /drive/v1/files/{file-id}?media=meta`(drive-id 없이 조회) 응답에 `revision` 필드가 없다**(3549행 예시엔 없고, drive-id 포함 버전인 3679행 예시엔 있음) — 문서 예시 누락인지 실제로 필드가 다른지 확인 필요.
- **`fileHost` 기본값 유도 규칙**: `https://api.dooray.com` → `https://file-api.dooray.com` 문자열 치환이 유일한 SaaS 환경이라 가정 — 사내에 별도 프록시/게이트웨이가 있다면 `SetFileHost` 오버라이드가 필수가 된다는 점을 `pkg/dooray/README.md`에 명시한다.
- **`ListDriveFiles`(`GET /drive/v1/drives/{id}/files`) 응답에 `totalCount`가 없다**(3643행 예시 — `header`/`result`만 있고 다른 목록 조회엔 있는 `totalCount`가 안 보인다). 문서 예시가 지면상 생략한 것인지 실제로 이 엔드포인트만 총 개수를 안 주는지 확인 필요 — 실제로 없다면 `ListDriveFiles`가 반환하는 `total`은 항상 0이다.
- **`ListSharedLinks`(`GET .../shared-links`) 응답의 `totalCount`가 문자열로 따옴표가 붙어 있다**(`"totalCount": "1"`, 4012행) — 다른 모든 목록 조회는 숫자(`"totalCount":1`)다. `json.Number`로 파싱해 두 형태 다 받아들이게 했지만, 실제 응답이 어느 쪽인지는 라이브 테스트 전엔 모른다.

## 작업 순서

- [x] `client.go`: `fileHost` 필드, `SetFileHost`, `getRaw`, multipart POST/PUT 헬퍼 추가
- [x] `project.go`/`task.go`: `DriveID` 필드 보강 (위 "부수 변경")
- [x] `drive.go` 신설: 위 표의 타입 + 메서드 구현
- [ ] 실 토큰으로 라이브 테스트 — 위 "오픈 이슈" 항목 확인, 구조체 태그 확정
- [x] 가능한 범위에서 단위 테스트 (`drive_test.go` — 멤버 필드 오탈자 폴백, `totalCount` 문자열 파싱, 멀티파트 업로드 필드명/내용, 다운로드 스트리밍·에러 경로, `fileHost` 유도 규칙)
- [x] `pkg/dooray/README.md`에 "드라이브" 절 추가 (기존 절 형식 준수)
- [x] `docs/design.md`: "컴포넌트 역할과 현재 상태" 표 갱신 + "비자명한 설계 결정"에 `fileHost`/스트리밍 다운로드 판단 근거 추가
- [x] `CHANGELOG.md`/`changelog/20260908.md` 작성
- [ ] 버전 태그(`pkg/dooray/vX.Y.Z`)는 **사용자 승인 후에만** — 이 SDK가 먼저 태그돼야 CLI가 `go get`으로 받을 수 있음
