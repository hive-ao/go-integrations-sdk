# go-integrations-sdk

사내 도구들이 공통으로 쓰는 외부 시스템 연동 클라이언트를 모아둔 멀티 모듈 저장소다(GitHub `hive-ao` 조직의 비공개 저장소). `go-dooray-cli`/`go-dooray-hub`(agent)에 중복 구현되어 있던 Dooray API 클라이언트, `go-gitlab-cli`/agent에 중복 구현되어 있던 GitLab API 클라이언트를 통합했다. 향후 다른 연동도 이 저장소 아래 패키지로 추가한다.

## 구조

```
go-integrations-sdk/
├── go.work              # pkg/* 워크스페이스 정의 (커밋 대상 — 이 저장소 내부 경로만 참조)
└── pkg/
    ├── auth/            # Google OIDC 로그인 + 무상태 세션 쿠키 (SSO). gin 핸들러/미들웨어 제공
    ├── crypto/          # Google Tink 기반 외부 연동 키 암복호화 (결정적 AES-SIV·무작위 AES-GCM). local/kms 키 소스 분기
    ├── dooray/          # Dooray API 클라이언트 (업무·메신저·멤버·조직·위키·어드민). 외부 의존성 없음
    ├── github/          # google/go-github 기반 GitHub API 헬퍼 (저장소·이슈·PR·라벨·파일·웹훅·브랜치 보호·Actions 조회·Secrets)
    ├── gitlab/          # xanzy/go-gitlab 기반 GitLab API 헬퍼 (프로젝트·그룹·MR·댓글·discussion·파일·브랜치 보호·웹훅·사용자 이벤트·CI/CD 변수)
    ├── grafana/         # Grafana Alerting 웹훅 수신 페이로드 파싱 + 조회 전용 API 클라이언트 (대시보드·폴더·데이터소스·Loki·Prometheus·Alerting·Annotations·Tempo)
    ├── kafka/           # twmb/franz-go 기반 조회 전용 Kafka 클라이언트 (클러스터·토픽·컨슈머 그룹, 그룹 미가입 메시지 조회)
    └── slack/           # slack-go/slack 기반 Slack 클라이언트 (채널·스레드·사용자 조회, 메시지 송신, 폴링용 ListMessagesSince, 기간·스레드 읽기)
```

**삭제(Delete) 기능은 제공하지 않는다** — 이 저장소 고유 지침. 자세한 내용은 `CLAUDE.md` 참고.

각 `pkg/<name>`은 독립된 Go 모듈이다(자체 `go.mod`). 필요한 패키지만 선택해서 받을 수 있다.

## 설치

```
go get github.com/hive-ao/go-integrations-sdk/pkg/auth@latest
go get github.com/hive-ao/go-integrations-sdk/pkg/crypto@latest
go get github.com/hive-ao/go-integrations-sdk/pkg/dooray@latest
go get github.com/hive-ao/go-integrations-sdk/pkg/github@latest
go get github.com/hive-ao/go-integrations-sdk/pkg/gitlab@latest
go get github.com/hive-ao/go-integrations-sdk/pkg/grafana@latest
go get github.com/hive-ao/go-integrations-sdk/pkg/kafka@latest
go get github.com/hive-ao/go-integrations-sdk/pkg/slack@latest
```

hive-ao GitHub(비공개 저장소)라 아래 설정이 먼저 필요하다.

```
go env -w GOPRIVATE=github.com/hive-ao/*
```

git 인증은 GitHub 자격증명(로컬은 `gh auth login` 또는 Keychain의 HTTPS 자격증명)을 그대로 쓴다. CI처럼 로컬 자격증명이 없는 환경은 hive-ao 저장소 read 권한 토큰(PAT 또는 GitHub App 토큰)으로 `git config --global url."https://x-access-token:${SDK_GITHUB_TOKEN}@github.com/hive-ao/".insteadOf "https://github.com/hive-ao/"`를 설정한다 — 소비 프로젝트의 CI 설정을 참고한다. GitHub Actions의 기본 `GITHUB_TOKEN`은 다른 private 저장소를 읽지 못하므로 별도 토큰이 필요하다.

## 개발

```
make build   # 모든 pkg/* 컴파일 검증
make vet     # go vet
make test    # go test
make tidy    # go work sync + 모듈별 go mod tidy
```

## 버전과 CI

- 패키지마다 독립 버전 태그(`pkg/<name>/vX.Y.Z`)로 발행한다. 소비 프로젝트는 필요한 모듈만 받는다.
- GitHub Actions 워크플로(`.github/workflows/ci.yml`)는 사용 한도 때문에 꺼져 있다. 머지·태그 전 검증은 로컬에서 한다 — 바뀐 `pkg/*`마다 `go build ./...`·`go vet ./...`·`go test ./...`가 통과해야 한다.

상세 설계와 이관 결정 사항은 `docs/design.md`를 참고한다.
