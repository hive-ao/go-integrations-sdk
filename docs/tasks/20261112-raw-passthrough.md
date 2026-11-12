# SDK 범용 호출 경로(바이패스)

## 배경

요구(사람, 2026-11-12, frefins-keycloak 세션, 그대로):
- 「aws cli 기능을 그대로 바이패스하고 그중에서 위험이 있는 것만 aws-ro-cli 에서 필터하는 방향으로하자」
- 「다른 cli 도 의존되는 라이브러리를 사용할거고 그것들도 모두 바이패스하는 데 위험한것만 cli 에서 필터하는 방향으로 하자.」

계기: aws-ro-cli에 보안 그룹 조회가 없어 운영 반영을 확인하지 못했다. 지금은 조회 하나를 더하려면 SDK 메서드와 태그, CLI 명령과 태그가 필요해 저장소 두 개가 움직인다.

- 원문: `#8a237243`(frefins-keycloak 계획자 → 이 경로). aws는 `#4336f99e`(공식 aws CLI 바이패스)로 이미 넘어가 있다.
- 원칙과 패키지별 경로: `docs/design.md` 「바이패스 원칙」. 이 문서는 구현 순서와 완료 기준만 담는다.

## 결정(계획자 판단)

1. 범용 경로는 패키지마다 `Raw`(slack만 `Call`)다. 모양은 설계 문서 표를 따른다. 경로 인자는 호스트 뒤 부분(`/project/v1/...`)이고, 앞에 `/`가 없거나 `://`가 있으면 거부한다. 다른 호스트로 토큰이 새지 않게 하려는 것이다.
2. `DELETE` 메서드는 `ErrDeleteNotSupported`로 거부한다(패키지마다 같은 이름). 메서드는 대문자로 정규화해 비교한다.
3. `RawResponse{StatusCode int; Header http.Header; Body []byte}`. 4xx·5xx는 기존 오류 타입(`APIError`, `*gitlab.ErrorResponse`, `*github.ErrorResponse` 등)으로 돌려준다.
4. 거르지 않는다 — GET 외 메서드도 그대로 보낸다. 위험 판정은 CLI 몫이다.
5. 기존 타입 헬퍼는 건드리지 않는다.

## 조각과 소유 파일

공용 파일(`CHANGELOG.md`·`changelog/20261112.md`)이 겹치므로 조각을 차례로 잇는다(A → B → C).

| 조각 | 패키지 | 소유 파일 |
|---|---|---|
| A | dooray · grafana · sonarqube | `pkg/{dooray,grafana,sonarqube}/raw.go`·`raw_test.go`(새로), 각 `README.md` |
| B | gitlab · github · cloudflare | `pkg/{gitlab,github,cloudflare}/raw.go`·`raw_test.go`(새로), 각 `README.md` |
| C | ga4 · youtube · slack | `pkg/{ga4,youtube,slack}/raw.go`·`raw_test.go`(새로), 각 `README.md` |

조각마다 `CHANGELOG.md`·`changelog/20261112.md`에 한 줄씩 덧붙인다.

## 브랜치

`feat/raw-passthrough`(계획자가 `github/main` 위에 만들고 설계·이 문서를 커밋해 push했다). 작업자는 이 브랜치에 커밋하고 push한다. PR·머지·패키지별 태그는 사람 결정 뒤 계획자가 한다.

## 완료 기준

- 해당 패키지마다 `go build ./...`·`go vet ./...`·`go test ./...` 통과, 실 서비스 호출 없음(httptest).
- 검증되면 끝인 것: 메서드·경로·쿼리·본문이 그대로 서버에 닿고 인증 헤더가 실린다 / `DELETE`는 요청을 보내지 않고 `ErrDeleteNotSupported` / 절대 URL·`/` 없는 경로는 요청 없이 거부 / 4xx는 기존 오류 타입 / 2xx 응답의 상태·본문이 `RawResponse`에 담긴다.
- README에 범용 경로 절, CHANGELOG가 코드와 같은 커밋.

## 다음(다른 경로)

- go-platform-cli: CLI마다 범용 경로를 쓰는 `api` 명령, GET 외는 `pkg/guard`로 거름. SDK 태그 뒤. 백로그로 넘긴다.
- go-aws-cli `#4336f99e`: 설계와 맞다(aws는 공식 바이너리). 다만 aws-ro-cli 코드는 go-platform-cli `cli/aws`에 있다 — 그 할일 스레드에 알린다.

## 남은 것

- [x] A·B·C 구현(작업자) — `#6689e129`(완료 3690aba9b) → `#32dde4d0`(완료 2c35e94ff) → `#e2ae46d6`(완료 1411c4950) → 보강 `#d6f013e2`
- [x] PR·머지·태그(완료 — PR #20 ff 병합 main e9b6a5d, 9개 태그 push, `#c37ef6b0` 스레드에 알림) — 사람 허락 받음(2026-11-12 결정 답 「한다」): 보강 `#d6f013e2` 완료 뒤 계획자가 `feat/raw-passthrough` → `main` PR을 만들어 fast-forward로 머지하고 바뀐 9개 패키지(dooray·grafana·sonarqube·gitlab·github·cloudflare·ga4·youtube·slack)에 각자 마이너 태그(`pkg/<이름>/vX.(Y+1).0`)를 단다. 머지 전에 `go-integrations-sdk` CI 통과를 본다. 태그를 단 뒤 go-platform-cli 할일 `#c37ef6b0` 스레드에 패키지별 태그 이름을 적는다(그쪽 `#b56955db`·`#195260f7`이 기다린다).
- [x] go-platform-cli 후속 백로그 — `#c37ef6b0`(C에 선행)
- [x] `#4336f99e` 스레드에 설계 일치·경로(go-aws-cli 디스크에 없음) 알림

## 보강 — 경로 호스트 탈출(머지 전)

C 작업자가 짚고 계획자가 재현했다: github `Raw`는 `path[1:]`를 go-github `NewRequest`에 넘기고, 그것은 `BaseURL.Parse`로 푼다. `path`가 `///evil.example/x`면 `path[1:]`=`//evil.example/x`가 스킴 상대 URL로 읽혀 `https://evil.example/x`로 요청이 가고 인증 헤더가 실린다. cloudflare도 `path[1:]`를 기반 URL에 풀어 같은 꼴일 수 있다.

결정(계획자 판단):
- 9개 패키지 모두 `Raw`가 요청 전에 거부한다 — `path`가 `//`로 시작(선행 `/` 뒤 또 `/`)하거나, 조립된 최종 요청 URL의 스킴·호스트가 클라이언트 기반 URL과 다르면 요청 없이 오류. 둘 다 건다(앞은 빠른 거부, 뒤는 라이브러리 해석이 바뀌어도 막는 마지막 방어).
- 테스트: 패키지마다 `///other.host/x` 경로가 httptest 서버(또는 다른 호스트)에 요청을 보내지 않고 오류가 나는 것.
- 소유 파일: `pkg/*/raw.go`·`raw_test.go`(9개 패키지), `CHANGELOG.md`·`changelog/20261112.md` 한 줄.
