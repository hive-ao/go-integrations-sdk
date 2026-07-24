# pkg/dooray에 부서(Department) Admin API 추가

## 배경

go-dooray-agent가 Dooray 조직도(부서 계층) 동기화 기능을 추가하는 중 — 상세 계획은 go-dooray-agent의 `docs/work-20260724-department-hierarchy-sync.md` 참고. 이 기능에 필요한 부서 목록(`GET /admin/v1/departments`)·부서-멤버 매핑(`GET /admin/v1/department-members`) API가 `pkg/dooray`의 `AdminClient`에 아직 없어(`ListMembers`/`GetMember`/`ListOrganizations`만 존재) 먼저 이 저장소에 추가한다.

## 작업 내용

- [x] `pkg/dooray/admin.go`
  - `ListDepartments(opts ListDepartmentsOptions) ([]AdminDepartment, error)` — `GET /admin/v1/departments`. `TopLevelOnly`(`type=organization`), `ParentDepartmentID` 필터 지원, 페이지네이션 내장
  - `ListDepartmentMembers(opts ListDepartmentMembersOptions) ([]AdminDepartmentMember, error)` — `GET /admin/v1/department-members`. `OrganizationMemberID` 필터(옵션), 페이지네이션 내장
  - id 필드는 Dooray API 문서 자체에서 목록/상세 응답 간 quoted string/bare number가 일치하지 않는 것으로 확인되어(`docs/apis/Drooay Admin API.md` 예시 참고), 기존 `messenger.go`의 `flexID`(quoted/unquoted 모두 string으로 안전하게 파싱)를 재사용
- [x] `pkg/dooray/README.md` — 어드민 API 표에 두 함수 추가
- [x] 검증: `gofmt`/`go build`/`go vet` 클린

## 결정 사항

- 부서 트리는 API 응답에 상위 부서 ID가 없어 서버 쪽에서 완성된 트리를 주지 않는다 — `ListDepartments`를 얇게 감싸고, 트리 구성(재귀 탐색)은 소비 프로젝트(go-dooray-agent) 책임으로 남긴다. SDK가 트리 자료구조까지 만들어주지 않는 이유는 다른 소비 프로젝트가 다른 방식(예: 부분 트리만 필요)으로 쓸 수 있어서다.
