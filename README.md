# go-integrations-sdk

사내 도구들이 공통으로 쓰는 외부 시스템 연동 클라이언트를 모아둔 멀티 모듈 저장소다. `go-dooray-cli`, `go-dooray-hub`(agent)에 중복 구현되어 있던 Dooray API 클라이언트를 통합하며 시작했고, 향후 GitLab 등 다른 연동도 이 저장소 아래 패키지로 추가한다.

## 구조

```
go-integrations-sdk/
├── go.work              # pkg/* 워크스페이스 정의
└── pkg/
    ├── dooray/          # Dooray API 클라이언트 (업무·메신저·멤버·조직·위키·어드민)
    └── gitlab/          # GitLab API 클라이언트 + 웹훅 이벤트 타입
```

각 `pkg/<name>`은 독립된 Go 모듈이다(자체 `go.mod`). 필요한 패키지만 선택해서 받을 수 있다.

## 설치

```
go get gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray@latest
go get gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/gitlab@latest
```

사내 GitLab(비공개 저장소)이라 아래 설정이 먼저 필요하다.

```
go env -w GOPRIVATE=gitlab.frefins.link/*
git config --global url."git@gitlab.frefins.link:".insteadOf "https://gitlab.frefins.link/"
```

## 개발

```
make build   # 모든 pkg/* 컴파일 검증
make vet     # go vet
make test    # go test
make tidy    # go work sync + 모듈별 go mod tidy
```

상세 설계와 이관 결정 사항은 `docs/design.md`를 참고한다.
