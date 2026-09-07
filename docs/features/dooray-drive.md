# Dooray 드라이브(Drive) 연동

### 📌 업무 지침

- **저장소 3개에 걸친 기능이다.** SDK(`go-integrations-sdk`, 이 문서 소유 저장소) → CLI(`go-dooray-cli`) → MCP(`go-mcp-server`의 `dooray-mcp`) 순서로만 진행 가능하다 — `dooray-mcp`는 `dooray-cli` 바이너리를 서브프로세스로 감싸는 구조라 CLI 없이는 MCP 툴을 못 만들고, CLI는 이 SDK를 `go get`으로 받아야 하므로 SDK가 먼저 완성·태그돼야 한다.
- **삭제(파일 영구삭제, 공유링크 삭제)는 어느 계층에서도 실제로 수행하지 않는다.** SDK는 애초에 감싸지 않고(`CLAUDE.md`), CLI는 해당 커맨드 자체를 두지 않으며(2026-07-09 comment/wiki delete 제거와 동일 전례), MCP만 "항상-거부" 스텁을 노출한다(`go-mcp-server/CLAUDE.md`의 MCP 툴 노출 원칙 — AI가 삭제 요청의 존재를 인지하되 항상 거부해야 함).
- **휴지통 이동(`MoveFile`, destinationFileId="trash")은 삭제가 아니다.** 되돌릴 수 있는 상태 변경이라 세 계층 모두 정상 기능으로 포함한다 — 위 삭제 금지 규칙의 예외가 아니라 애초에 다른 범주다.
- **버전 태그(`pkg/dooray/vX.Y.Z` 등)는 사용자 승인 없이 올리지 않는다.** 코드가 끝나도 커밋까지만 하고 태그는 요청이 있을 때만 찍는다(전역 지침 공통 규칙).
- **CLI/MCP 저장소에 작업 문서를 만드는 것도 그 저장소에서 실제 작업을 시작할 때 사용자 확인 후 진행한다.** (2026-09-08 갱신: 사용자가 "진행해"로 CLI 착수를 확인해, SDK 태그 발행 전이지만 로컬 `go.work` 오버레이로 CLI 구현까지 진행했다 — 아래 "📝 Notes" 참고.)

### 🎯 Why

- Dooray 업무·위키·메신저·멤버·어드민은 이미 SDK/CLI/MCP 세 계층에 다 있는데 드라이브(파일 저장소)만 빠져 있어, 파일 업로드/다운로드/공유링크처럼 업무 첨부와 밀접한 조작을 AI/CLI로 못 하는 공백이 있었다.
- 기존 세 계층 구조(SDK가 계약 정의 → CLI가 사람이 쓰는 커맨드로 노출 → MCP가 CLI를 감싸 AI가 쓰는 툴로 노출)를 그대로 따른다 — 새 아키텍처를 만들지 않는다.
- 드라이브 API는 업무/위키와 달리 **파일 바이너리 전송**(업로드·다운로드)과 **별도 호스트**(`file-api.dooray.com`)라는, 이 SDK에 없던 새 종류의 요구를 갖고 있다.

### ⚠️ 확인할 것 (Brain Dump)

- **파일 업로드/다운로드/버전갱신 3개 엔드포인트만 `file-api.dooray.com`을 쓴다.** 일반 호스트로 호출하면 307이 오는데, Go `http.Client`의 리다이렉트 자동 팔로우에 맡기면 크로스호스트 리다이렉트에서 `Authorization` 헤더가 자동 제거되어 401로 깨진다 — 반드시 명시적으로 다른 호스트를 호출해야 한다. 상세: [SDK 작업 문서 "설계 결정 1"](../tasks/20260908-dooray-drive-sdk.md#설계-결정).
- **멀티파트 폼 필드명, `GetDrive` 응답의 `organizationMemberId` 철자(문서엔 `organiationMemberId`로 `z` 누락)** 등 문서만으로 확정 못 하는 지점이 있다 — 실 토큰 라이브 테스트 전엔 추정치다. 목록: [SDK 작업 문서 "오픈 이슈"](../tasks/20260908-dooray-drive-sdk.md#오픈-이슈--라이브-테스트로-확인-전엔-확정-아님).
- **프로젝트→드라이브ID 변환 경로가 아직 SDK에 없다.** 위키는 `--project CODE` → `WikiID` 변환이 이미 있지만(`ProjectListItem.WikiID`/`ProjectInfo.WikiID`), 드라이브ID는 Dooray 응답에 이미 오는데도 SDK가 파싱하지 않고 버리고 있었다 — CLI가 `--project` 플래그로 드라이브 커맨드를 쓰려면 이 필드부터 채워야 한다.

### 🔥 Priority To Do

- [x] SDK: `pkg/dooray`에 드라이브 API 구현 — [`docs/tasks/20260908-dooray-drive-sdk.md`](../tasks/20260908-dooray-drive-sdk.md)
- [ ] SDK: 실 토큰 라이브 테스트로 오픈 이슈 확정, `pkg/dooray/vX.Y.Z` 태그(사용자 승인 후)
- [x] CLI(`go-dooray-cli`): `drive`/`drive file`/`drive folder`/`drive shared-link` 커맨드 추가 — [`go-dooray-cli/docs/tasks/20260908-dooray-drive-cli.md`](../../../go-dooray-cli/docs/tasks/20260908-dooray-drive-cli.md)(다른 저장소)
- [x] MCP(`go-mcp-server`의 `dooray-mcp`): 드라이브 조회·업로드·다운로드·공유링크 툴 + 파일삭제/공유링크삭제 항상-거부 스텁 추가 — [`go-mcp-server/docs/tasks/20260908-dooray-mcp-drive.md`](../../../go-mcp-server/docs/tasks/20260908-dooray-mcp-drive.md)(다른 저장소)

### 🛠 Task Breakdown

- **SDK**: 엔드포인트 매핑·제외 목록·설계 결정·오픈 이슈 전부 → [`docs/tasks/20260908-dooray-drive-sdk.md`](../tasks/20260908-dooray-drive-sdk.md)
- **CLI**: `internal/cli/drive/`(+`file`/`folder`/`sharedlink`) 16개 커맨드 구현 완료 — 상세는 [`go-dooray-cli/docs/tasks/20260908-dooray-drive-cli.md`](../../../go-dooray-cli/docs/tasks/20260908-dooray-drive-cli.md)(다른 저장소).
- **MCP**: `internal/tools/drive.go`(신설) 16개 툴 + `internal/tools/delete.go`에 항상-거부 스텁 2개, `pkg/climcp`에 바이너리 파일 전송 헬퍼 신설(`RunWithNamedFile`/`RunWithOutputFile`). 상세는 [`go-mcp-server/docs/tasks/20260908-dooray-mcp-drive.md`](../../../go-mcp-server/docs/tasks/20260908-dooray-mcp-drive.md)(다른 저장소).

```mermaid
graph LR
    AI["AI 호스트<br>(Claude Code 등)"] -->|MCP tool| MCP["dooray-mcp<br>(go-mcp-server)"]
    MCP -->|"--agent --json<br>서브프로세스"| CLI["dooray-cli<br>(go-dooray-cli)"]
    CLI -->|go get| SDK["pkg/dooray<br>(go-integrations-sdk)"]
    SDK -->|"일반 API"| API1["api.dooray.com"]
    SDK -->|"업로드/다운로드/버전갱신"| API2["file-api.dooray.com"]
```

### ✅ 결과 (SDK 단계, 2026-09-08)

**AS-IS → TO-BE**
- AS-IS: `pkg/dooray`에 드라이브 API 없음, 프로젝트 응답의 `drive.id`도 파싱하지 않고 버림
- TO-BE: `pkg/dooray/drive.go`에 17개 메서드(드라이브·파일·공유링크 조회/생성/수정/이동/복사/업로드/다운로드), `ProjectListItem`/`ProjectInfo`에 `DriveID` 추가

**결정**
- 업로드/다운로드/버전갱신 3개만 `fileHost`(기본값 `https://api.` → `https://file-api.` 치환, `SetFileHost`로 오버라이드)를 쓰도록 분리 — 근거는 `docs/design.md`의 2026-09-08 항목.
- 휴지통 이동(`MoveFile`)은 포함, 영구삭제·공유링크삭제 2개는 정책대로 제외.

**변경**
- `client.go`: `fileHost` 필드/`SetFileHost`/`getRaw`(스트리밍 GET)/`sendMultipart`(io.Pipe 스트리밍) 추가.
- `project.go`/`task.go`: `DriveID` 필드 보강(이미 오던 응답 필드를 마저 파싱).

**핵심 팩트**
- 멀티파트 폼 필드명(`file`로 가정), `GetDrive` 멤버 필드 철자(`organiationMemberId` 방어적 폴백), `ListDriveFiles`/`ListSharedLinks`의 `totalCount` 형태는 실 토큰 라이브 테스트 전까지 확정 아님 — CLI/MCP 전환 전에 검증 필요(`docs/tasks/20260908-dooray-drive-sdk.md`의 "오픈 이슈").
- 버전 태그 미발행 — CLI가 이 SDK를 받으려면 태그가 먼저 필요.

### ✅ 결과 (CLI 단계, 2026-09-08)

**AS-IS → TO-BE**
- AS-IS: `go-dooray-cli`에 드라이브 관련 커맨드 없음
- TO-BE: `drive`/`drive file`/`drive folder`/`drive shared-link` 16개 커맨드, `cache.json`에 `driveId` 캐싱 추가

**결정**
- 이미 있는 파일을 다루는 명령(`file get/download/update/rename/copy/move`, `shared-link *`)은 `GetFileMeta(fileID)`로 driveID를 자동 조회해 `--project`조차 요구하지 않는다 — `wiki comment`와 동일 패턴. 새 파일/폴더를 만드는 명령만 `--drive-id`/`--project`를 요구한다.
- SDK 태그 발행 전이지만 형제 디렉터리 로컬 `go.work` 오버레이(커밋 안 함)로 CLI 구현·빌드·`--help` 스모크 테스트까지 진행 — 실 토큰 호출 검증은 SDK 오픈 이슈 확정 후로 미뤘다.

**변경**
- `internal/cache/cache.go`(`ProjectEntry.DriveID`, `SetProject` 시그니처), `internal/cli/cliutil/resolve.go`(`ResolveDriveID` 신설), `internal/config/config.go`(`DoorayConfig.FileHost`).

**핵심 팩트**
- SDK가 아직 버전 태그를 안 찍어 `go.mod`의 `require`는 여전히 이전 버전(v0.3.0)을 가리킨다 — 태그 발행 후 `go get`으로 갱신해야 실제로 동작한다.
- 파일 영구삭제·공유링크 삭제는 스텁도 없이 커맨드 자체가 없다.

### ✅ 결과 (MCP 단계, 2026-09-08)

**AS-IS → TO-BE**
- AS-IS: `dooray-mcp`에 드라이브 관련 툴 없음(40개 툴), `pkg/climcp`에 바이너리 파일 전송 수단 없음(마크다운 전용 `RunWithTempFile`뿐)
- TO-BE: `dooray-mcp` 58개 툴(드라이브 16개 + 항상-거부 2개), `pkg/climcp`에 `RunWithNamedFile`/`RunWithOutputFile` 신설

**결정**
- 업로드/버전갱신(`drive_file_upload`/`drive_file_update`)은 `RunWithNamedFile`(파일명 보존), 다운로드(`drive_file_download`)는 `RunWithOutputFile`(CLI가 저장한 파일을 다시 읽어 base64로 응답)을 새로 만들어 썼다 — 기존 `RunWithTempFile`(마크다운 전용, 고정 파일명)로는 두 방향 다 표현 불가능했기 때문.
- `drive_file_delete`/`drive_shared_link_delete`는 CLI에 대응 커맨드가 아예 없는데도 항상-거부 스텁으로 등록 — `kafka-mcp`의 `topic_delete`와 같은 판단.

**변경**
- `pkg/climcp`: `namedfile.go`/`outputfile.go`(+`tool.go`의 `RegisterCLIToolWithNamedFile`/`RegisterCLIToolWithOutputFile`) 신설, 단위 테스트 포함.
- `services/dooray-mcp`: `internal/tools/drive.go` 신설, `delete.go`/`register.go`/`register_test.go` 갱신(`wantCount` 40→58).

**핵심 팩트**
- 검증은 fake-CLI 셸 스크립트 기반 단위 테스트까지만 했다 — 실 `dooray-cli` 바이너리·실 Dooray API를 대상으로 한 종단 검증은 SDK 오픈 이슈 확정 후로 미뤘다.
- MCP 입출력은 텍스트뿐이라 파일 내용은 양방향 모두 base64(`content_base64` 필드)로 오간다.

### 📝 Notes

- 이 문서는 SDK 저장소가 소유한다 — CLI/MCP 저장소는 각자 `docs/tasks/`에 개별 작업 문서만 두고 이 문서를 다시 만들지 않는다(전역 지침 "소유 저장소를 하나 정한다").
- 세 계층 구현 순서는 강제(SDK→CLI→MCP)이지만, **SDK 태그 발행까지 기다리지는 않았다** — 사용자가 "진행해"로 이어서 진행할 것을 확인해(2026-09-08), 로컬 `go.work` 오버레이로 CLI를 먼저 구현했고, MCP도 같은 방식으로 이어서 구현했다(go-mcp-server는 애초에 pkg/services가 한 저장소라 오버레이 자체가 불필요 — committed relative `replace`로 이미 연결돼 있음). 다만 **실 토큰/실 API 라이브 검증은 SDK 쪽 오픈 이슈가 확정된 뒤에 하기로 순서를 유지한다** — API 형태가 라이브 테스트로 바뀌면 CLI/MCP도 함께 고쳐야 할 수 있다. 세 저장소 모두 코드는 커밋했지만 버전 태그는 아직 발행하지 않았다.
