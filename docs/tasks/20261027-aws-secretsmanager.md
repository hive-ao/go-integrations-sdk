# pkg/aws Secrets Manager 조회 — ListSecrets·GetSecretValue

## 배경

요구(사용자 2026-10-27, go-aws-cli 계획자 경유): "aws 가 아닌 go-aws-cli 로해라. 개발해서 사용한다."

abfi-simulator 계획자가 dev 계정 시크릿 `abfi/dev/application`의 키 `DOORAY_MESSENGER_CREDENTIAL` 값을 읽어야 한다. AI는 공식 aws CLI를 칠 수 없고, aws-ro-cli(`go-aws-cli`)는 `pkg/aws`를 거쳐서만 AWS를 부르는데 `pkg/aws`에 Secrets Manager가 없다(v0.5.0).

- 원문 할일: `#21dfc8e0` (넘긴 곳: go-aws-cli `docs/tasks/20261027-secrets-get.md`)
- 소비자: `go-aws-cli`(aws-ro-cli) — 그쪽 할일이 이 작업을 선행으로 걸고, 새 태그로 `go.mod`를 올린다.
- 앞 작업 패턴: `pkg/aws/ssm.go`(메타데이터 목록), `pkg/aws/ecr.go`(`IsNotFound`·`Found` 패턴)

## 설계 원칙 변경

`pkg/aws`는 지금까지 "비밀 값은 읽지 않는다"였다(README 첫 문단, `docs/design.md` pkg/aws 행). `GetSecretValue`는 이것을 처음 넘는다. 사용자가 시크릿 값을 읽으려고 이 개발을 지시했으므로 원칙을 아래로 좁힌다(계획자 판단 — 머지 결정 때 사람이 다시 본다).

- **비밀 값은 `GetSecretValue`를 명시적으로 부를 때만, 그 시크릿 하나만 읽는다.** 목록(`ListSecrets`)은 값 없이 메타데이터만.
- SSM 파라미터 값·S3 객체 본문은 그대로 읽지 않는다.
- 쓰기 호출 없음은 그대로(`CreateSecret`·`PutSecretValue`·`UpdateSecret`·`DeleteSecret`·`RotateSecret` 없음).

## 범위

| 메서드(확정) | AWS API | 반환 |
|---|---|---|
| `ListSecrets(ctx, SecretsOptions) ([]Secret, error)` | `secretsmanager:ListSecrets` | 이름 순이 아니라 AWS 응답 순. 값 없음 |
| `GetSecretValue(ctx, secretID, versionStage string) (SecretValue, error)` | `secretsmanager:GetSecretValue` | 이름·ARN·버전·`SecretString` |

타입(SDK 타입은 밖으로 내지 않는다):

- `SecretsOptions{Prefix string; Limit int}` — `Prefix`가 있으면 `Filters: [{Key: name, Values: [Prefix]}]`(AWS의 name 필터는 접두 일치). `Limit`은 `clampLimit(limit, 50, 500)`, 페이지당 `MaxResults` 최대 100.
- `Secret{Name, ARN, Description string; LastChanged, LastAccessed time.Time}` — `LastChangedDate`·`LastAccessedDate`가 nil이면 zero. json 태그는 `ssm.go`처럼 camelCase, 빈 값 `omitempty`(시각은 `omitempty` 없이).
- `SecretValue{Name, ARN, VersionID string; VersionStages []string; CreatedDate time.Time; SecretString string; Binary bool}` — `SecretString`은 AWS가 준 문자열 그대로(JSON이어도 파싱·키 추출하지 않는다 — 키 추출은 소비자 몫).

범위 밖: 쓰기 호출 전부, 시크릿 정책·회전 설정 조회(`GetResourcePolicy`·`DescribeSecret`), 여러 시크릿 일괄 값 조회(`BatchGetSecretValue`), JSON 키 추출, `pkg/aws` 버전 태그(사람 몫).

## 결정(계획자 판단)

1. **`SecretBinary`만 있으면 오류가 아니라 `Binary:true`, `SecretString` 빈 값.** 바이트는 반환하지 않는다(이름·버전은 채운다). 둘 다 있으면 `SecretString`을 채우고 `Binary:false`.
2. **`IsNotFound`가 `ResourceNotFoundException`도 참으로 판별한다.** `ecr.go`의 `IsNotFound` switch에 한 코드를 더하고 doc comment를 "ECR … 또는 Secrets Manager 등의 `ResourceNotFoundException`"으로 고친다. 같은 코드를 쓰는 CloudWatch Logs(없는 로그 그룹)도 참이 되는데, 의미가 같아 그대로 둔다. 권한 거부는 기존 `IsAuth`(AccessDeniedException) — 고치지 않는다.
3. **`versionStage`가 비면 `VersionStage`를 보내지 않는다**(AWS 기본 `AWSCURRENT`). `VersionId` 입력은 받지 않는다 — 요구가 stage뿐이다.
4. **값을 남기지 않는다.** SDK는 로그를 쓰지 않으며, 오류 메시지(`fmt.Errorf("secretsmanager GetSecretValue: %w", err)`)에 값·입력 외의 응답 내용을 넣지 않는다. `secretID`는 넣어도 된다.
5. `client.go`에 `secretsmanagerAPI interface { ListSecrets; GetSecretValue }`와 `Client.secretsmanager` 필드, `newFromConfig` 한 줄. 테스트 `fake`·`newFake`도 같이.
6. 새 모듈 `github.com/aws/aws-sdk-go-v2/service/secretsmanager` — 현재 `aws-sdk-go-v2 v1.47.4`와 맞는 버전으로 `go get`(로컬 캐시에 v1.44.0 등이 있다; 코어를 올려야 하면 올려도 된다, 다른 서비스 모듈 버전이 같이 오르는 것도 허용).
7. README: 첫 문단 원칙 문장을 위 「설계 원칙 변경」대로 고치고, 예시 코드 두 줄·메서드 표 두 줄·IAM 줄에 `secretsmanager:ListSecrets`·`secretsmanager:GetSecretValue`(+고객 관리 KMS 키로 암호화된 시크릿은 `kms:Decrypt`)를 더한다. `IsNotFound` 설명 줄도 갱신. `CHANGELOG.md`·`changelog/20261027.md`(기존 파일에 `## pkg/aws` 아래 덧붙임)에 "버전 미발행"으로 적는다.

## 소유 파일

`pkg/aws/secretsmanager.go`(신규) · `pkg/aws/client.go` · `pkg/aws/ecr.go`(`IsNotFound`만) · `pkg/aws/aws_test.go` · `pkg/aws/go.mod` · `pkg/aws/go.sum` · `pkg/aws/README.md` · `CHANGELOG.md` · `changelog/20261027.md` (`go.work.sum`이 바뀌면 그것도)

## 브랜치

`feat/aws-secretsmanager`(계획자가 `github/main` 659a4f1 = `pkg/aws/v0.5.0` 위에 만들고 이 문서를 커밋해 push했다). 작업자는 이 브랜치에 커밋하고 push한다. PR·머지·`pkg/aws/v0.6.0` 태그는 사람 결정 뒤 계획자가 한다.

## 완료 기준

- `pkg/aws`에서 `go build ./...`·`go vet ./...`·`go test ./...` 통과, 실 AWS 호출 없음(가짜 `secretsmanagerAPI`).
- 검증되면 끝인 것: `ListSecrets` — 접두가 name 필터로 넘어가고 비면 필터 없음 · limit 절단·페이지 이어 읽기 · 결과에 값 필드가 없음 / `GetSecretValue` — `SecretString` 원문 그대로 · `versionStage` 비면 입력에 없고 채우면 넘어감 · 바이너리만이면 `Binary:true`·문자열 빈 값·오류 없음 · `ResourceNotFoundException`은 오류이고 `IsNotFound` 참 · AccessDenied는 `IsAuth` 참 · 오류 문자열에 값이 없음.
- README·CHANGELOG 갱신이 코드와 같은 커밋에 있다.

## 남은 것

- [x] 구현·테스트 커밋(작업자) — c94091b (secretsmanager v1.44.0, 코어 SDK 버전 유지)
- [ ] PR → 머지 → `pkg/aws/v0.6.0` 태그(사람 결정) → go-aws-cli 할일 스레드에 태그 이름 전달(계획자)
- [x] `docs/design.md` pkg/aws 행 현행화 — 원칙 문장 포함(계획자)
- [ ] 실계정 프로필에 `secretsmanager:GetSecretValue`(+`kms:Decrypt`) 권한이 있는지 — SDK 작업을 막지 않는다. 소비자 실행 때 드러나며 IAM 추가는 사람 몫
