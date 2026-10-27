# pkg/aws ECR 리포 정책 조회 — GetECRRepositoryPolicy

## 배경

요구(사용자 2026-10-27, go-devopsman 계획자 결정 답): "aws-ro-cli 조회기능이 없으면 개발해야지."

terraform-ephemeral-env 임시 환경은 개발 계정 058264221858의 ECR 이미지를 frefins-stg에서 pull한다. 리포 정책이 ① stg ECS 실행 역할 `ROLE-AN2-FRF-STG-ECS-EXECUTION`의 pull(`ecr:BatchGetImage`·`ecr:GetDownloadUrlForLayer`·`ecr:BatchCheckLayerAvailability`) ② EPH CI 자격증명(frefins-stg)의 `ecr:DescribeRepositories`를 허용하는지 AI가 조회 전용으로 봐야 한다. `pkg/aws/ecr.go`는 리포·이미지 조회만 있다(v0.4.0).

- 원문 할일: `#05f41508` (넘긴 곳: go-devopsman `docs/tasks/20261026-env-request.md` R2)
- 소비자: `go-aws-cli`(aws-ro-cli) — 그쪽 백로그가 이 작업을 선행으로 건다.
- 확인 대상 리포: `frefins/backend-total`·`frefins/frontend-total`·`frefins/nice-tunnel`·`frefins/ephemeral-env-mariadb`·`frefins/ephemeral-env-activemq`·`test/redis`
- 앞 작업: `docs/tasks/20261026-aws-ecr.md`(같은 파일에 덧붙인다)

## 범위

| 메서드(확정) | AWS API | 반환 |
|---|---|---|
| `GetECRRepositoryPolicy(ctx, repo, registryID string) (ECRRepositoryPolicy, error)` | `ecr:GetRepositoryPolicy` | 정책 JSON 원문. 정책이 없으면 오류가 아니라 `Found:false` |

타입(SDK 타입은 밖으로 내지 않는다):

- `ECRRepositoryPolicy{Repository, RegistryID, Text string; Found bool}` — `Text`는 AWS가 준 정책 JSON 그대로(가공·재정렬하지 않는다). `RegistryID`는 응답 값(입력이 비었으면 기본 리지스트리 계정 id). `Found:false`면 `Repository`(+입력 `RegistryID`)만 채운다.

범위 밖: 정책 설정·삭제(`SetRepositoryPolicy`·`DeleteRepositoryPolicy` — 쓰기 없음 원칙), 정책 해석(특정 principal·action 허용 여부 판정은 소비자/AI 몫), 레지스트리 정책(`GetRegistryPolicy`), 여러 리포 일괄 조회(소비자가 루프), `pkg/aws` 버전 태그(사람 몫).

## 결정(계획자 판단)

1. **정책 없음은 오류가 아니다.** `RepositoryPolicyNotFoundException` → `Found:false`, `nil` 오류. 리포 자체가 없으면(`RepositoryNotFoundException`) 오류이고 `IsNotFound`가 참. 권한 거부는 오류이고 `IsAuth`가 참.
2. **`IsNotFound`에 `RepositoryPolicyNotFoundException`을 더하지 않는다.** 메서드 안에서 `Found:false`로 바꾸므로 밖으로 나가지 않는다 — 판별은 `ListECRImages`의 `isImageNotFound`처럼 파일 안 비공개 함수로 둔다.
3. **`registryID`는 비우면 넣지 않는다**(기본 리지스트리 = 자격증명 계정). 채우면 `RegistryId`로 넘긴다. 대상 리포가 058264221858에 있고 프로필도 그 계정이라 보통 비운다.
4. **한 번에 리포 하나.** `GetRepositoryPolicy`가 리포 하나만 받으므로 그대로 따른다.
5. `ecrAPI` 인터페이스에 `GetRepositoryPolicy` 한 줄을 더한다. 새 모듈 없음(`service/ecr` 이미 있음).
6. README 메서드 표에 한 줄, IAM 권한 줄에 `ecr:GetRepositoryPolicy`를 더한다. `CHANGELOG.md`·`changelog/20261027.md`에 "버전 미발행"으로 적는다.

## 소유 파일

`pkg/aws/ecr.go` · `pkg/aws/client.go` · `pkg/aws/aws_test.go` · `pkg/aws/README.md` · `CHANGELOG.md` · `changelog/20261027.md`(신규)

## 브랜치

`feat/aws-ecr-policy`(계획자가 `origin/main` 50dd83c 위에 만들고 이 문서를 커밋해 push했다). 작업자는 이 브랜치에 커밋한다. PR·머지·`pkg/aws/v0.5.0` 태그는 사람 결정 뒤 계획자가 한다.

## 완료 기준

- `pkg/aws`에서 `go build ./...`·`go vet ./...`·`go test ./...` 통과, 실 AWS 호출 없음(가짜 `ecrAPI`).
- 검증되면 끝인 것: 정책이 있으면 `Text`가 원문 그대로·`Found:true` · 정책 없음은 `Found:false`·오류 없음 · 없는 리포는 오류이고 `IsNotFound` 참 · 권한 거부는 오류이고 `IsAuth` 참 · `registryID`가 비면 입력에 `RegistryId`가 없고, 채우면 넘어간다.
- README·CHANGELOG 갱신이 코드와 같은 커밋에 있다.

## 남은 것

- [x] 구현·테스트 커밋(작업자) — 3b0dcff
- [x] PR → 머지 → `pkg/aws/v0.5.0` 태그 — PR #15, 659a4f1
- [ ] 실계정에서 프로필 `frefins`(`USER-AN2-FRF-DEV-CODEDEPLOY-READONLY`)에 `ecr:GetRepositoryPolicy` 권한이 있는지 — SDK 작업을 막지 않는다. 없으면 IAM 추가는 사람 몫(소비자 `go-aws-cli` 쪽에서 실행할 때 드러난다)
- [x] `docs/design.md` pkg/aws 행 현행화(계획자, 완료 뒤)
