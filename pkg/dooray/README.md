# pkg/dooray

Dooray REST API 클라이언트. 업무(post/task)·업무 댓글·프로젝트·태그·위키·위키 댓글·드라이브·메신저·멤버·어드민(조직 전체 조회) API를 감싼다. 외부 의존성 없음(표준 라이브러리만 사용).

## 사용

```go
import "github.com/hive-ao/go-integrations-sdk/pkg/dooray"

client := dooray.New(host, token)
posts, total, err := client.ListPosts(projectID, dooray.ListPostsOptions{})
```

- `dooray.New(host, token) *Client`: 일반 API 토큰으로 인증하는 기본 클라이언트.
- `dooray.NewAdmin(host, token) *AdminClient`: Admin API 전용 토큰으로 인증하는 별도 클라이언트. 일반 API(`GET /common/v1/members`)는 이메일 필터가 필수라 조직 전체 회원을 조회할 수 없어서, `member list`류 조회만 별도 클라이언트·별도 토큰을 쓴다.
- `Client.SetSendPacing(batchSize, delay)`: 메신저 채널 대량 발송 시 속도 제한. 기본은 비활성화(opt-in).
- `Client.SetFileHost(host)`: 드라이브 파일 업로드(`UploadFile`)·다운로드(`DownloadFile`)·버전갱신(`UpdateFileContent`) 3개 메서드가 쓰는 호스트를 오버라이드. `New`가 `host`에서 `https://api.` → `https://file-api.` 규칙으로 기본값을 유도하므로 표준 SaaS 도메인이면 호출할 필요 없다 — 사내 프록시 등 다른 규칙의 배포에서만 쓴다. 아래 "드라이브" 절 참고.

## API

### 프로젝트 (project.go)

| 함수 | 설명 |
|---|---|
| `ListProjects(opts ListProjectsOptions) ([]ProjectListItem, int, error)` | 접근 가능한 프로젝트 목록 조회 |
| `GetProject(projectID string) (*ProjectDetail, error)` | 프로젝트 상세 조회 |
| `CreateProject(in CreateProjectInput) (string, error)` | 프로젝트 생성 |

### 태그 (tag.go)

| 함수 | 설명 |
|---|---|
| `ListTags(projectID string, page, size int) ([]Tag, int, error)` | 프로젝트 태그 목록 조회(페이지 단위) |
| `FetchAllProjectTags(projectID string) ([]Tag, error)` | 전체 페이지를 순회해 모든 태그를 한 번에 조회 |
| `GetTag(projectID, tagID string) (*Tag, error)` | 태그 상세 조회 |
| `CreateTag(projectID, name, color string) (string, error)` | 태그 생성 (`name`이 `"그룹:태그"` 형식이면 그룹 태그) |
| `UpdateTagGroup(projectID, groupID string, mandatory, selectOne *bool) error` | 태그 그룹의 mandatory/selectOne 속성 변경 |

Dooray REST API에는 태그 이름·색상 수정, 태그 삭제 엔드포인트가 없다.

### 업무 — CLI/조회용 (task.go의 `Post*`)

| 함수 | 설명 |
|---|---|
| `FindProject(code string) (*ProjectInfo, error)` | 프로젝트 코드로 ID/위키ID 조회 |
| `ListPosts(projectID string, opts ListPostsOptions) ([]PostSummary, int, error)` | 업무 목록 조회 |
| `GetPost(projectID, postID string) (*PostDetail, error)` | 업무 상세 조회(본문 포함) |
| `FetchPostByNumber(projectID, number string) (*Post, error)` | 업무 번호로 단건 조회 |
| `ResolvePost(client *Client, projectID, projectCode, id string) (postID, taskNumber string, err error)` | 번호 또는 ID 중 무엇이 들어와도 postID로 정규화 |
| `CreatePost(projectID, subject, body string) (string, error)` | 단순 업무 등록(호환 API) |
| `CreatePostWithInput(projectID string, in CreatePostInput) (string, error)` | 담당자·참조자·만기일·단계·태그·우선순위를 포함한 업무 등록 |
| `UpdatePost(projectID, postID, subject, body string) error` | 제목·본문 수정(호환 API) |
| `UpdatePostWithInput(projectID, postID string, in UpdatePostInput) error` | 담당자·참조자와 일정 메타데이터를 포함한 업무 수정 |
| `UpdatePostTags(projectID, postID string, tagIDs []string) error` | 업무 태그 지정 — **기존 태그를 전부 교체**(부분 추가/제거 API 없음) |
| `SetPostWorkflow(projectID, postID, workflowID string) error` | 업무 워크플로(상태) 변경 |
| `SetPostDone(projectID, postID string) error` | 업무를 완료 처리 |

`ListPostsOptions`는 작성자, 담당자, 참조자, 담당자 수, 태그,
상위 업무, 업무 번호, 워크플로, 단계, 제목, 생성·수정·만기 기간과 정렬
필터를 지원한다. `ParentPostID`로 직접 하위 업무를 조회할 수 있지만
상위·하위 관계 설정·변경과 프로젝트 간 이동은 제공하지 않는다.

### 단계/마일스톤 (milestone.go)

| 함수 | 설명 |
|---|---|
| `CreateMilestone(projectID string, in CreateMilestoneInput) (string, error)` | 단계 생성 |
| `ListMilestones(projectID string, opts ListMilestonesOptions) ([]Milestone, int, error)` | 단계 목록 |
| `GetMilestone(projectID, milestoneID string) (*Milestone, error)` | 단계 상세 |
| `UpdateMilestone(projectID, milestoneID string, in UpdateMilestoneInput) error` | 단계 수정 |

Dooray REST API에는 업무 삭제 엔드포인트가 없다(완료 처리만 가능).

### 업무 — 수집기/구조화 저장용 (task.go의 `Task*`)

동일한 엔드포인트를 CLI 표시용(`Post*`)과 다른 목적(예: 데이터 수집·저장)에 맞는 구조화된 타입(`Task`)으로 각각 파싱하는 메서드 쌍이다. 용도에 맞는 쪽을 쓰면 된다.

| 함수 | 설명 |
|---|---|
| `FetchTaskByNumber(projectID, postNumber string) (*Task, error)` | 업무 번호 정확매치로 단건 조회 |
| `FetchTasks(projectID string, params url.Values) ([]Task, int, error)` | 임의 쿼리 파라미터로 목록 조회 |
| `FetchTaskDetail(projectID, postID string) (*Task, error)` | 업무 상세 조회 |

### 업무 댓글 (post_comment.go)

| 함수 | 설명 |
|---|---|
| `ListPostComments(projectID, postID string, page, size int) ([]PostComment, int, error)` | 목록 조회 |
| `GetPostComment(projectID, postID, logID string) (*PostComment, error)` | 상세 조회 |
| `CreatePostComment(projectID, postID, content string) (string, error)` | 등록 |
| `UpdatePostComment(projectID, postID, logID, content string) error` | 수정 |

### 위키 (wiki.go)

| 함수 | 설명 |
|---|---|
| `FetchWikiHomePageID(wikiID string) (string, error)` | 위키 홈(최상위) 페이지 ID 조회 |
| `ListWikiPages(wikiID, parentPageID string) ([]WikiPageSummary, error)` | 페이지 목록 조회(`parentPageID` 생략 시 최상위) |
| `GetWikiPage(pageID string) (*WikiPageDetail, error)` | 페이지 상세 조회 — `pageID`만으로 조회 가능(`wikiID` 불필요), `Referrers`에 참조자 organizationMemberId |
| `CreateWikiPage(wikiID, parentPageID, subject, body string, referrerIDs ...string) (string, error)` | 페이지 등록 — `referrerIDs`(organizationMemberId)를 주면 참조자 지정, 없으면 `referrers`를 보내지 않음 |
| `UpdateWikiPage(wikiID, pageID, subject, body string) error` | 페이지 수정(참조자는 보내지 않음) |
| `SetWikiPageReferrers(wikiID, pageID string, memberIDs []string) error` | 참조자 목록 통째 교체(`PUT …/referrers`) — 빈 목록·nil이면 전부 지움(`[]` 전송) |

### 위키 댓글 (wiki_comment.go)

| 함수 | 설명 |
|---|---|
| `ListWikiComments(wikiID, pageID string, page, size int) ([]WikiComment, int, error)` | 목록 조회 |
| `GetWikiComment(wikiID, pageID, commentID string) (*WikiComment, error)` | 상세 조회 |
| `CreateWikiComment(wikiID, pageID, content string) (string, error)` | 등록 |
| `UpdateWikiComment(wikiID, pageID, commentID, content string) error` | 수정 |

### 드라이브 (drive.go)

Dooray 드라이브(파일 저장소) API를 감싼다. 프로젝트 응답의 `drive.id`를 `ListProjects`(`ProjectListItem.DriveID`)·`FindProject`(`ProjectInfo.DriveID`)에서도 위키ID와 같은 방식으로 조회할 수 있다.

| 함수 | 설명 |
|---|---|
| `ListDrives(opts ListDrivesOptions) ([]Drive, int, error)` | 드라이브 목록 조회 (`ProjectID`/`Type`/`Scope`/`State` 필터) |
| `GetDrive(driveID string) (*DriveDetail, error)` | 드라이브 상세 조회(멤버 목록 포함) |
| `GetDriveChanges(driveID string, opts DriveChangesOptions) ([]DriveChange, error)` | 드라이브 변경사항 조회(`LatestRevision`/`FileID` 커서 기반) — 폴링 소비자를 염두에 둔 시그니처 |
| `GetFileMeta(fileID string) (*File, error)` | file-id만으로 파일 메타 조회 — `GetWikiPage`와 같은 패턴, drive-id 불필요 |
| `ListDriveFiles(driveID string, opts ListDriveFilesOptions) ([]File, int, error)` | 드라이브 내 파일/폴더 목록 조회 (`ParentID` 생략 시 드라이브 루트) |
| `GetDriveFile(driveID, fileID string) (*File, error)` | 드라이브 내 파일 메타 조회 |
| `DownloadFile(driveID, fileID string) (io.ReadCloser, error)` | 파일 원본 다운로드 — `fileHost` 사용, 호출자가 `Close()` 책임 |
| `UploadFile(driveID, parentID, filename string, r io.Reader) (*File, error)` | 파일 1건 업로드 — `fileHost` 사용, multipart |
| `UpdateFileContent(driveID, fileID, filename string, r io.Reader) (*FileVersion, error)` | 파일 새 버전 업로드 — `fileHost` 사용, multipart |
| `RenameFile(driveID, fileID, name string) error` | 파일/폴더 이름 변경 — Dooray가 허용하는 유일한 메타 수정 |
| `CreateFolder(driveID, parentFolderID, name string) (string, error)` | 폴더 생성 |
| `CopyFile(driveID, fileID, destDriveID, destFolderID string) error` | 파일 복사(다른 드라이브로도 가능) |
| `MoveFile(driveID, fileID, destFolderID string) error` | 파일 이동. `destFolderID="trash"`이면 휴지통 이동 — **삭제가 아니라 되돌릴 수 있는 이동**이라 정상 제공 |
| `CreateSharedLink(driveID, fileID string, in CreateSharedLinkInput) (string, error)` | 공유링크 생성 (`Scope`/`ExpiredAt` 필수) |
| `ListSharedLinks(driveID, fileID string, validOnly bool) ([]SharedLink, int, error)` | 공유링크 목록 조회 |
| `GetSharedLink(driveID, fileID, linkID string) (*SharedLink, error)` | 공유링크 상세 조회 |
| `UpdateSharedLink(driveID, fileID, linkID string, in UpdateSharedLinkInput) error` | 공유링크 수정(`Scope`/`ExpiredAt`) |

파일 업로드·다운로드·버전갱신 3개만 별도 호스트(`file-api.dooray.com`, `Client.SetFileHost`)를 쓴다 — 일반 호스트로 부르면 307이 오는데, Go `http.Client`가 크로스호스트 리다이렉트에서 `Authorization` 헤더를 자동 제거하므로 자동 팔로우에 의존하면 401로 조용히 실패한다.

Dooray REST API에는 휴지통 파일 영구삭제, 공유링크 삭제 엔드포인트가 있지만 이 SDK는 감싸지 않는다(아래 "삭제(Delete) 기능은 제공하지 않는다" 참고).

### 메신저 (messenger.go)

| 함수 | 설명 |
|---|---|
| `ListMessengerChannels() ([]MessengerChannel, error)` | 내가 속한 채널 목록 조회 |
| `SendChannelMessage(channelID, text string) (string, error)` | 채널에 메시지 전송. `SetSendPacing`으로 대량 발송 속도 제한 가능 |
| `SendDirectMessage(organizationMemberID, text string) (string, error)` | 1:1 다이렉트 메시지 전송(페이싱 대상 아님) |
| `ListChannelMessages(channelID string, opts ListChannelMessagesOptions) (MessengerMessagePage, error)` | 채널(또는 스레드 채널)의 메시지 한 쪽 조회. 기본은 최신순 `Size`건(생략 시 서버 기본 50, 최대 1000), `BeforeID`는 그 메시지보다 오래된 것(최신순), `AfterID`는 더 새로운 것(오래된 순). `HasMore`로 같은 방향에 더 있는지 알 수 있다. 알 수 없는 ID는 `*APIError`(HTTP 200이어도 `isSuccessful=false`면 오류로 돌려준다) |
| `ListChannelMessagesSince(channelID string, since time.Time, limit int) (MessengerMessagePage, error)` | `since` 이후(`sentAt` 기준, 같은 시각 포함) 메시지를 오래된 순으로 최대 `limit`건(넘으면 최신 `limit`건)을 `Messages`에 담는다. `HasMore`는 이 함수에서 「`since` 이후 메시지가 `limit`건 밖에 더 있다(`Messages[0]`보다 오래된 것)」는 뜻이다 — 정확히 `limit`건이 전부면 `false`, `limit+1`건 이상이면 `true`(`ListChannelMessages`의 `HasMore`와 뜻이 다르다). 서버에 시각 필터가 없어 최신부터 거슬러 올라가며 읽고, 1000건당 한 번 호출한다. `limit`건을 채웠는데 서버에 더 오래된 메시지가 있으면 그 하나가 `since` 이후인지 보려고 1건짜리 요청을 한 번 더 한다(`since`가 영값이면 서버의 `hasMore`를 그대로 쓴다) |

`MessengerMessage`에는 `ID`·`Seq`·`Type`(`NORMAL`·`REPLY`·`FILE`·`FORWARD`·`STICKER`·`SYSTEM`·`WEBHOOK`)·`Flags`(`MODIFIED`면 수정됨)·`SenderMemberID`·`SentAt`·`Text`가 있고, 있을 때만 `ThreadChannelID`(스레드 메시지는 이 값을 `channelID`로 넘겨 읽는다)·`ThreadTotalCount`·`OriginalLogID`(답장·전달 원본)·`FileName`·`Attachments`(웹훅 카드)가 채워진다. 두레이는 멘션 칸을 따로 주지 않아 `Text`의 멘션 표기에서 읽은 `MentionedMemberIDs`(채널 멘션 제외)를 준다 — 나를 언급한 메시지는 `GetMe().ID`(내 `organizationMemberId`)가 여기 있는지로 가른다. DM 여부는 채널의 `Type == "direct"`로 가른다. 메시지 조회 엔드포인트는 두레이 공식 문서에 없는 경로를 실측한 것이다(`docs/dooray-api/dooray-messenger-api-formatted.md`).

### 멤버 (member.go)

| 함수 | 설명 |
|---|---|
| `GetMe() (*Me, error)` | 내 회원 정보 조회(일반 토큰) |
| `FetchMembers(projectID string) ([]Member, error)` | 프로젝트 멤버 목록 조회 |
| `SearchMembers(opts SearchMembersOptions) ([]Member, error)` | 일반 토큰으로 구성원 검색(`name`·`externalEmailAddresses`·`userCode`, 하나 이상 필수, 전 페이지 순회). `name` 일치 방식은 서버 동작을 따른다 |
| `GetMember(memberID string) (*Member, error)` | 일반 토큰으로 구성원 단건 조회(부서 필드는 비어 있음) |

### 어드민 (admin.go, `AdminClient` 전용)

| 함수 | 설명 |
|---|---|
| `ListMembers(opts ListMembersOptions) ([]AdminMember, int, error)` | 조직 전체 회원 목록 조회 |
| `GetMember(memberID string) (*AdminMember, error)` | 회원 상세 조회 |
| `ListOrganizations() ([]AdminOrganization, error)` | 테넌트의 하위 조직 목록 조회 |
| `ListDepartments(opts ListDepartmentsOptions) ([]AdminDepartment, error)` | 부서 목록 조회. 응답에 상위 부서 ID가 없어 트리 구성 시 `TopLevelOnly`(각 조직의 최상위 부서) → `ParentDepartmentID`로 하위 부서를 반복 조회하며 호출자가 직접 계층을 구성해야 함 |
| `ListDepartmentMembers(opts ListDepartmentMembersOptions) ([]AdminDepartmentMember, error)` | 부서-멤버 매핑 조회. 필터 없이 호출하면 테넌트 전체 매핑을 한 번에 순회 — 멤버별 최종 부서는 `PrimaryFlag=true` 항목으로 판별 |

### 웹훅 (hook.go, webhook.go)

Dooray가 업무/프로젝트 이벤트 발생 시 등록된 URL로 보내는 웹훅을 다룬다. 반대 방향(GitLab 등 외부 서비스 → Dooray 메신저)의 IncomingHook과는 다른 기능이다. 상세 페이로드 스펙은 `../../../docs/apis/Dooray API.md`의 "Project > Hooks" 절 참고.

| 함수 | 설명 |
|---|---|
| `CreateProjectHook(projectID string, in CreateProjectHookInput) (string, error)` | 프로젝트 웹훅 등록. `in.SendEvents`는 `[]string`(예: `[]string{"postCreated", "postCommentCreated"}`) |
| `ParseWebhook(payload []byte) (HookEventType, any, error)` | 수신한 웹훅 요청 본문을 `hookEventType`에 맞는 구체 타입으로 파싱. 반환값을 타입 스위치로 처리 |

지원하는 `HookEventType`(= `ParseWebhook`이 디코딩 가능한 이벤트): `HookEventPostCreated`(`*PostCreatedEvent`), `HookEventPostTagChanged`(`*PostTagChangedEvent`), `HookEventPostWorkflowChanged`(`*PostWorkflowChangedEvent`), `HookEventPostDueDateChanged`(`*PostDueDateChangedEvent`), `HookEventPostSubjectChanged`(`*PostSubjectChangedEvent`), `HookEventPostBodyChanged`(`*PostBodyChangedEvent`), `HookEventPostUserChanged`(`*PostUserChangedEvent`), `HookEventPostMilestoneChanged`(`*PostMilestoneChangedEvent`), `HookEventPostCommentCreated`(`*PostCommentCreatedEvent`).

`postParentChanged`/`postMoved`/프로젝트 타입 이벤트(`stateChanged`/`codeChanged`/`memberChanged`)는 `CreateProjectHook`으로 등록은 가능하지만(Dooray 공식 문서에 페이로드 예시가 없어) `ParseWebhook`은 아직 지원하지 않는다 — 해당 이벤트 수신 시 에러를 반환한다.

```go
id, err := client.CreateProjectHook(projectID, dooray.CreateProjectHookInput{
	URL:        "https://example.com/webhook/dooray",
	SendEvents: []string{"postCreated", "postCommentCreated"},
})

// HTTP 핸들러 내부
eventType, event, err := dooray.ParseWebhook(body)
switch e := event.(type) {
case *dooray.PostCreatedEvent:
	// e.Post.Subject, e.Post.Number, ...
case *dooray.PostCommentCreatedEvent:
	// e.Comment.Body.Content, ...
}
```

## 범용 호출 경로 (raw.go)

| 시그니처 | 설명 |
|---|---|
| `(*Client).Raw(ctx, method, path string, query url.Values, body []byte) (*RawResponse, error)` | 이 클라이언트의 host·인증으로 Dooray API를 그대로 호출 |

- `path`는 호스트 뒤 부분이다(예: `/project/v1/projects`). 앞에 `/`가 없거나 `://`가 있으면 요청 없이 거부한다 — 인증 정보가 다른 호스트로 새지 않게 한다.
- `DELETE`(대소문자 무시)는 요청 없이 `ErrDeleteNotSupported`. 그 밖의 메서드·경로는 거르지 않는다 — 위험 판정은 호출하는 쪽(CLI) 몫이다.
- 본문이 있으면 `Content-Type: application/json`로 보낸다.
- 성공(상태 < 400)은 `RawResponse{StatusCode, Header, Body}`, 4xx·5xx는 `*APIError`.

## 삭제(Delete) 기능은 제공하지 않는다

이 SDK 고유 정책이다 (`../../CLAUDE.md` 참고). 댓글·위키 페이지·위키 댓글·드라이브 파일 영구삭제·드라이브 공유링크 삭제 등을 삭제해야 하는 소비 프로젝트는 자체적으로 구현한다. `APIError`(`error.go`)는 노출돼 있지만 HTTP 전송 헬퍼(`get`/`post`/`do` 등)는 비공개라 `Client` 내부를 재사용할 수 없다 — 소비 프로젝트는 자신이 이미 갖고 있는 host/token으로 독립적인 HTTP 호출을 구현해야 한다.

## 에러 처리

HTTP 상태 코드가 400 이상이면 `*dooray.APIError`(Method/URL/StatusCode/ResultCode/ResultMessage/Body)를 반환한다. Dooray의 공통 응답 포맷(`{ header: { resultCode, resultMessage } }`)을 best-effort로 파싱한다.
