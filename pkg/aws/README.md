# pkg/aws

**조회 전용** AWS 클라이언트. 공식 `aws-sdk-go-v2`(STS·EC2·ECS·ECR·CodeDeploy·CloudWatch Logs·S3·RDS·SSM·Secrets Manager)를 감싸며 SDK 타입은 밖으로 내지 않는다. 쓰기 호출이 없고, 비밀 값은 `GetSecretValue`로 명시적으로 부를 때만 읽는다(SSM 파라미터 값·S3 객체 본문은 읽지 않는다).

```go
import "github.com/hive-ao/go-integrations-sdk/pkg/aws"

c, err := aws.New(ctx, aws.Options{AccessKeyID: "AKIA…", SecretAccessKey: "…", Region: "ap-northeast-2"}) // 셋 다 필수

id, err := c.CallerIdentity(ctx)
vms, err := c.ListEC2Instances(ctx, aws.EC2Options{States: []string{"running"}, Tags: map[string]string{"Env": "prod"}})
svcs, err := c.ListECSServices(ctx, "my-cluster", 0)
tasks, err := c.ListECSTasks(ctx, "my-cluster", "my-service", 0)
logs, err := c.TailLogs(ctx, "/ecs/app", aws.LogsOptions{Since: 30 * time.Minute, Filter: "ERROR", Limit: 50})
objs, err := c.ListS3Objects(ctx, "my-bucket", aws.S3Options{Prefix: "logs/"})
repos, err := c.GetECRRepositories(ctx, []string{"frefins/backend-total"}) // 없는 리포는 Found:false
imgs, err := c.ListECRImages(ctx, "frefins/backend-total", "", 10)
pol, err := c.GetECRRepositoryPolicy(ctx, "frefins/backend-total", "") // 정책 없으면 Found:false
dbs, err := c.ListRDSInstances(ctx, 0)
params, err := c.ListSSMParameters(ctx, "/app", 0)
secrets, err := c.ListSecrets(ctx, aws.SecretsOptions{Prefix: "abfi/dev/"}) // 값 없이 메타데이터만
sv, err := c.GetSecretValue(ctx, "abfi/dev/application", "") // 빈 stage = AWSCURRENT
```

| 함수 | API | 설명 |
|---|---|---|
| `New(ctx, Options)` | — | 정적 자격증명(`AccessKeyID`·`SecretAccessKey`)과 `Region`(모두 필수, 비면 `ErrNoCredentials`). 환경변수·`~/.aws`·SSO·인스턴스 역할은 읽지 않는다. AWS 호출도 하지 않는다 |
| `CallerIdentity` | STS `GetCallerIdentity` | 계정·ARN·UserID |
| `ListEC2Instances` | EC2 `DescribeInstances` | 상태·태그(`key=value`, AND) 필터, 최근 기동 순 |
| `ListECSServices` | ECS `ListServices`+`DescribeServices` | 원하는 수·실행 수·배포 상태·롤아웃 |
| `ListECSTasks` | ECS `ListTasks`+`DescribeTasks` | 서비스 지정 가능. 상태·헬스·중지 사유 |
| `ListCodeDeployDeployments` | CodeDeploy `ListDeployments`+`BatchGetDeployments` | 배포 그룹의 최근 배포(최신 순) — 상태·시각·생성 주체·리비전·오류 |
| `ListECRRepositories` | ECR `DescribeRepositories` | 이름 없는 전체 목록(이름 순, 기본 100·최대 1000). 리포 ARN으로 좁힌 권한이면 거부되어 `IsAuth`가 참 |
| `GetECRRepositories` | ECR `DescribeRepositories` | 이름마다 한 번씩 조회, 입력 순서대로. 없는 리포는 오류가 아니라 `Found:false` 항목. 권한 거부는 오류 |
| `ListECRImages` | ECR `DescribeImages` | 태그·digest·push 시각·크기, push 최신 순(전부 읽고 정렬 뒤 limit, 기본 20·최대 1000). `tag` 지정 시 없는 태그는 빈 결과, 없는 리포는 오류(`IsNotFound` 참) |
| `TailLogs` | Logs `FilterLogEvents` | 기본 최근 15분·100줄(최대 1000). 창 안을 최대 1만 건까지 읽어 최신 `Limit`건만 남기고 `Truncated`로 알린다 |
| `ListS3Objects` | S3 `ListObjectsV2` | 키·크기·수정 시각·스토리지 클래스. 본문은 읽지 않는다 |
| `ListRDSInstances` | RDS `DescribeDBInstances` | 엔진·클래스·상태·엔드포인트 |
| `GetECRRepositoryPolicy` | ECR `GetRepositoryPolicy` | 리포 하나의 정책 JSON 원문(`Text`, 가공 안 함). `registryID`가 비면 기본 리지스트리. 정책 없음은 오류가 아니라 `Found:false`, 없는 리포는 오류(`IsNotFound` 참), 권한 거부는 오류(`IsAuth` 참) |
| `ListSSMParameters` | SSM `DescribeParameters` | 이름·타입·버전·수정 시각만. 경로 아래를 재귀 조회. `GetParameter`는 호출하지 않는다 |
| `ListSecrets` | Secrets Manager `ListSecrets` | 이름·ARN·설명·변경/접근 시각만(값 없음), AWS 응답 순. `Prefix`는 name 필터(접두 일치) |
| `GetSecretValue` | Secrets Manager `GetSecretValue` | 시크릿 하나의 `SecretString` 원문(JSON도 파싱 안 함). `versionStage`가 비면 `AWSCURRENT`. 바이너리만 있으면 `Binary:true`·빈 문자열(오류 아님, 바이트 미반환). 없는 시크릿은 오류(`IsNotFound` 참), 권한 거부는 오류(`IsAuth` 참). 오류에 값은 들어가지 않는다 |

- 목록 `limit` 기본 50·최대 500(0이면 기본값).
- `IsNotFound(err)`는 ECR `RepositoryNotFoundException`·`ImageNotFoundException`과 `ResourceNotFoundException`(Secrets Manager·CloudWatch Logs 등)을 판별한다.
- `IsAuth(err)`는 `ErrNoCredentials`·만료·AccessDenied 계열을 판별한다.
- 필요한 IAM 권한은 위 API의 읽기 동작(`sts:GetCallerIdentity`, `ec2:DescribeInstances`, `ecs:List*`·`Describe*`, `ecr:DescribeRepositories`·`ecr:DescribeImages`·`ecr:GetRepositoryPolicy`, `codedeploy:ListDeployments`·`codedeploy:BatchGetDeployments`, `logs:FilterLogEvents`, `s3:ListBucket`, `rds:DescribeDBInstances`, `ssm:DescribeParameters`, `secretsmanager:ListSecrets`·`secretsmanager:GetSecretValue`)이다. 고객 관리 KMS 키로 암호화된 시크릿은 `kms:Decrypt`도 필요하다.
- 테스트는 서비스별 최소 인터페이스를 가짜로 바꿔 끼워 변환을 검증한다.
