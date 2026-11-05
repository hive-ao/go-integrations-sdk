# pkg/dooray 위키 페이지 참조자(referrers) 지정

## 배경

요구(사용자 2026-11-05, go-dooray-cli 계획자 경유, 그대로): 「참조는 구은회로 해라」 / 「참조자를 채우지 못하는 이유가 뭐냐?」

CLI가 위키 페이지를 쓰며 참조자를 못 채우는 이유는 SDK에 있다 — `pkg/dooray/wiki.go`의 `CreateWikiPage`·`UpdateWikiPage`가 참조자 인자를 받지 않고, 페이지 조회(`GetWikiPage`)도 참조자를 돌려주지 않는다.

- 원문: `#a13110ff`(사람 승인) → SDK 몫 `#df26b0be`. CLI 몫은 go-platform-cli(`cli/dooray`)가 이 SDK의 새 태그를 받아 한다.
- 이름(「구은회」) → organizationMemberId 변환은 CLI 몫이다. SDK는 id만 받는다.

## 두레이 API(`docs/dooray-api/dooray-api-formatted.md` 위키 절)

| 엔드포인트 | 참조자 |
|---|---|
| `POST /wiki/v1/wikis/{wiki-id}/pages` | 본문에 `referrers: [{type:"member", member:{organizationMemberId}}]` 선택 |
| `PUT /wiki/v1/wikis/{wiki-id}/pages/{page-id}` | 본문에 `referrers` — 「기존 참조자는 모두 지워지고 입력으로 덮어씀, null이면 모두 지워짐」. 필드를 **빼면** 어떻게 되는지는 문서에 없다 |
| `PUT /wiki/v1/wikis/{wiki-id}/pages/{page-id}/referrers` | 본문 `{referrers:[…]}` — 참조자만 교체 |
| `GET /wiki/v1/pages/{page-id}` | 응답 `result.referrers[].member.organizationMemberId` |

## 결정(계획자 판단)

1. **등록**: `CreateWikiPage`에 가변 인자 `referrerIDs ...string`(organizationMemberId)을 더한다. 기존 호출은 그대로 컴파일된다. 비면 `referrers` 필드를 보내지 않는다.
2. **수정**: 참조자 교체는 전용 엔드포인트로 새 메서드 `SetWikiPageReferrers(wikiID, pageID string, memberIDs []string) error`. 빈 슬라이스면 `"referrers": []`를 보내 전부 지운다(nil도 빈 배열로 보낸다 — JSON `null`을 보내지 않는다). doc comment에 「목록 통째 교체, 비우면 전부 지움」을 적는다.
3. **`UpdateWikiPage`는 고치지 않는다** — 지금처럼 `referrers`를 보내지 않는다. 「안 주면 건드리지 않는다」를 PUT 본문에 기대지 않고, 참조자는 2의 전용 엔드포인트로만 바꾼다. 필드를 뺐을 때 두레이가 기존 참조자를 지우는지는 CLI 할일이 허락된 테스트 페이지에서 잰다(아래 남은 것).
4. **조회**: `WikiPageDetail`에 `Referrers []string`(organizationMemberId)을 더하고 `GetWikiPage`가 채운다. CLI가 지정 결과를 확인하는 데 쓴다.
5. 삭제 계열 메서드는 만들지 않는다(저장소 지침). 참조자 비우기는 교체의 한 경우라 삭제 API가 아니다.

## 소유 파일

`pkg/dooray/wiki.go` · `pkg/dooray/wiki_test.go`(새로) · `pkg/dooray/README.md` 위키 절 · `CHANGELOG.md` · `changelog/20261105.md`

## 브랜치

`feat/dooray-wiki-referrers`(계획자가 `github/main` ebd2045 위에 만들고 이 문서를 커밋해 push했다). 작업자는 이 브랜치에 커밋하고 push한다. PR·머지·`pkg/dooray/v0.9.0` 태그는 사람 결정 뒤 계획자가 한다.

## 완료 기준

- `pkg/dooray`에서 `go build ./...`·`go vet ./...`·`go test ./...` 통과, 실 두레이 호출 없음(`httptest`, `drive_test.go`·`member_test.go` 패턴).
- 검증되면 끝인 것: 등록 — 참조자를 주면 요청 본문에 `type:"member"`·`organizationMemberId`가 순서대로 실리고, 안 주면 `referrers` 키가 없다 / 교체 — 메서드·경로가 `PUT …/pages/{id}/referrers`이고 빈 목록이면 `[]`(null 아님) / `UpdateWikiPage` 본문에 `referrers` 키가 없다 / `GetWikiPage`가 응답의 참조자 id를 채운다.
- README 위키 표·CHANGELOG가 코드와 같은 커밋에 있다.

## 남은 것

- [x] 구현·테스트 커밋(작업자) — `#bc8cea37` 4ffca81
- [ ] PR → 머지 → `pkg/dooray/v0.9.0` 태그 → CLI 할일 스레드에 태그 이름 전달(계획자) — 사람 허락 받음(2026-11-05 결정 답 「한다」): `#bc8cea37` 완료·검토 뒤 계획자가 바로 실행
- [x] `docs/design.md` pkg/dooray 행 — 위키를 이미 포괄해 고칠 것 없음
- [ ] PUT 페이지 수정에서 `referrers`를 빼면 기존 참조자가 유지되는지 — CLI 할일이 테스트 페이지(https://frefins.dooray.com/project/pages/4458894728693637997)에서 잰다. 지워지면 `UpdateWikiPage`가 참조자를 날리는 결함이므로 SDK 후속 할일로 연다
