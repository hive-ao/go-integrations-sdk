# pkg/crypto — 외부 연동 키 암복호화 (결정적/무작위)

## 배경

`go-frefins-sdk`의 `docs/tasks/20260819-sdk-bootstrap.md`(U-15)가 컬럼 암호화를 확정했다 — Tink 기반
결정적(AES-SIV)·무작위(AES-GCM), `v1:` 접두, 해시 컬럼 없음. 그 문서는 "연동 저장소 구분"도 이미
정해뒀다: **우리 인프라=`go-frefins-sdk` / 공개 외부=`go-integrations-sdk`**.

**외부 연동에 사용되는 키(이 SDK가 다루는 Dooray/GitLab/Slack/Grafana/Kafka 등의 API 토큰·시크릿을
소비 프로젝트가 자체 DB에 저장할 때 암호화해야 하는 값)는 "남의 서비스" 영역이라 그 경계상
`go-integrations-sdk`가 암복호화 기능을 제공해야 한다**(2026-08-23 사용자 결정). `go-frefins-sdk`
쪽 문서에도 이 경계를 남겼다.

## 참고 구현 — `frefins-spring-boot2-crypto`

실제로 운영 중인 Java 구현(`/Volumes/Develop/workspace/frefins/frefins-spring/frefins-spring-boot2-crypto`)을
참고 모델로 삼는다. Go 포트가 아니라 **같은 설계 원칙을 Go 관례로 다시 짜는 것**이다.

| Java 구성요소 | 역할 | Go로 가져올지 |
|---|---|---|
| `CryptoService`(인터페이스) + `TinkCryptoService`(구현) | `encryptDeterministic`/`decryptDeterministic`/`encryptRandom`/`decryptRandom` | **그대로 가져온다.** Go는 단일 구현이라 인터페이스 없이 `*Service` 구조체 하나로 둔다(Go 관용 — 필요하면 소비자가 자기 코드에서 좁은 인터페이스를 직접 선언) |
| `CryptoProperties`(`keySource: local\|kms`, keyset/keyset-location, `kmsKeyUri`) | keyset 로딩 방식 설정 | **그대로 가져온다.** `local`은 cleartext keyset 파일 경로, `kms`는 KMS로 봉투암호화된 keyset JSON 문자열 + `kmsKeyUri` |
| `TinkCryptoService`의 KMS 언랩(`AwsKmsClient(...).withDefaultCredentials().getAead(...)`) | keyset 자체가 아니라 **AWS KMS로 감싼 keyset을 이 패키지가 직접 풀어서(unwrap) 쓴다** | **그대로 가져온다.** Tink의 AWS KMS 통합(`tink-go-awskms`)을 그대로 쓴다 — `go-frefins-sdk`의 `secrets` 패키지에 의존하지 않는다(두 SDK 독립 원칙). "Secrets Manager에서 봉투암호화된 keyset 문자열을 어떻게 꺼내오는지"는 호출자(소비 서비스) 책임이고, 이 패키지는 그 문자열을 받아 KMS로 풀기만 한다 |
| `v1:` 접두 + base64 | 암호문 포맷 | **그대로 가져온다** (관례만 동일, Java 암호문과 상호 호환 대상 아님 — 키셋이 다르다) |
| 레거시 `ARIAUtil` dual-read(`legacyPrivateKey`, `Predicate<String>` 오버로드) | 마이그레이션 기간 임시 기능 | **가져오지 않는다.** 외부 연동 키는 신규 데이터라 레거시 ARIA 암호문이 존재하지 않는다 |
| JPA `AttributeConverter` / MyBatis `TypeHandler` / `@AutoConfiguration` | 컬럼에 애노테이션만 붙이면 자동 적용(Spring DI) | **가져오지 않는다.** Go에는 대응하는 프레임워크가 없다 — 컬럼 매핑은 소비 서비스가 `Service.EncryptRandom`/`DecryptRandom`을 직접 호출해서 처리한다(ORM 통합 타입 필요 여부는 "확인이 필요한 항목" 참고) |
| README의 "컬럼 길이 — 암호문 팽창 주의" | 암호문이 평문보다 훨씬 길다(`v1:` + base64 + GCM nonce/태그) | **그대로 가져온다** — Go 쪽 README에도 동일하게 명시(사전에 `varchar(255)` 이상/`text`로 컬럼을 늘려야 함) |
| README의 `autoApply` 미지원(컬럼마다 명시 적용) | 실수로 전체 String 필드에 적용되는 사고 방지 | **같은 원칙을 유지** — Go는 애초에 자동 적용 메커니즘이 없으므로 자연히 해당 |

## 검색과 암호화 모드 — 무작위 암호화는 검색을 지원하지 않는다

- **결정적 암호화(AES-SIV)**: 같은 평문은 항상 같은 암호문이 나온다. 그래서 그 컬럼 자체에
  `WHERE =` 동등비교·유일키 제약을 바로 걸 수 있다. 별도 해시 컬럼이 필요 없다.
- **무작위 암호화(AES-GCM)**: 같은 평문이라도 매번 다른 암호문이 나온다. **구조적으로 검색을
  지원하지 않는다.** Java 참고 구현도 무작위 암호화를 "검색이 필요 없는 자유 텍스트/JSON 컬럼용"
  으로만 문서화하고, 검색을 위한 보조 장치(해시·블라인드 인덱스)를 전혀 제공하지 않는다.
- **만약 무작위로 암호화하기로 한 값인데 나중에 검색이 필요해지면**, 무작위 암호문 컬럼 하나로는
  방법이 없다. **검색을 위한 값을 저장할 별도 공간 — 즉 테이블에 필드(컬럼)가 하나 더 있어야
  한다**(예: 결정적 암호문을 담는 별도 컬럼, 또는 블라인드 인덱스/해시 컬럼). 이 패키지는 그런
  보조 검색 필드를 자동으로 만들어주지 않는다 — 스키마 설계는 소비 서비스 책임이며, 처음부터
  검색 요구가 있다면 애초에 결정적 암호화를 선택해야 한다.
- 위 "별도 필드 추가" 탈출구는 **email/phone류처럼 검색이 정당한 요구사항인 컬럼**을 염두에 둔
  크립토 모듈 자체의 일반 원칙이다 — **외부 연동 키(API 토큰·시크릿)에는 적용하지 않는다.**
  - 🔴 **액세스 키·토큰류는 "이 값으로 행을 찾는" 조회 패턴 자체가 정상적으로 존재하면 안 된다.**
    소유자/프로젝트 ID 같은 비밀 아닌 식별자로 행을 찾은 뒤 그 행을 복호화해 키를 얻는 흐름만
    있어야 한다.
  - 🔴 **검색 가능한 파생값(결정적 암호문·해시)을 굳이 옆에 두면 오히려 위험이 커진다.** 같은
    평문이면 같은 값이 나오게 만드는 것이 검색을 가능케 하는 원리인데, 이는 뒤집으면 "그 파생값만
    비교해도 두 레코드가 같은 키를 쓰는지 알 수 있다"는 뜻이다. 무작위 암호화를 쓰는 이유가 정확히
    이 상관관계(correlation)를 막기 위해서이므로, 검색 필드를 추가하는 순간 그 방어를 스스로
    무력화한다. 같은 토큰을 여러 레코드가 재사용하는 경우 유출 시 영향 범위(어디에 또 쓰이는지)까지
    노출되는 부작용도 있다.
  - 따라서 이 SDK가 다루는 외부 연동 키에는 검색용 보조 필드를 **절대 만들지 않는다.** "이 토큰
    값으로 조회해야 한다"는 요구가 나오면 필드를 추가할 게 아니라 설계 자체를 재검토해야 한다
    (사용자 확인, 2026-08-23).

## 전제

- **`go-frefins-sdk`에 의존하지 않는다.** 두 SDK는 독립 모듈이고 "우리 인프라/남의 서비스" 경계를
  유지한다. keyset을 감싸는 AWS KMS 언랩은 Tink 자체의 AWS 통합으로 하고, `go-frefins-sdk`의
  `secrets` 패키지 코드를 가져오지 않는다.
- 삭제(Delete) 미제공 정책과는 무관하다 — 암복호화는 삭제가 아니다.
- 레거시 ARIA dual-read, Spring류 자동 설정/DI는 범위 밖이다(위 표 참고).

## 결정한 것

| 항목 | 결정 |
|---|---|
| 패키지 | `pkg/crypto`, 독립 `go.mod` (`pkg/auth`처럼 외부 시스템이 아닌 횡단 유틸리티) |
| 알고리즘 | Tink 기반 결정적(AES-SIV, `DeterministicAEAD`) · 무작위(AES-GCM, `AEAD`) |
| API 형태 | 단일 `*Service` 구조체에 `EncryptDeterministic`/`DecryptDeterministic`/`EncryptRandom`/`DecryptRandom` 4개 메서드 (Java `CryptoService`와 동일 메서드 이름) |
| 포맷 | `v1:` 접두 + base64 — Java와 관례만 동일, 키셋이 달라 암호문 상호 호환 대상 아님 |
| keySource | `local`(cleartext keyset 파일 경로) / `kms`(AWS KMS로 봉투암호화된 keyset JSON 문자열 + `kmsKeyUri`) — Java `CryptoProperties`와 동일 구조를 `Config` 구조체로 이식 |
| KMS 언랩 | 이 패키지가 `tink-go-awskms`로 직접 수행한다(Java의 `AwsKmsClient` 대응) — 기본 AWS 자격증명 체인 사용 |
| 레거시 dual-read | 없음 — 외부 연동 키는 신규 데이터라 대상 자체가 없음 |
| ORM 통합 | 없음(1차) — Go에 Java AttributeConverter/TypeHandler 같은 리플렉션 기반 자동 적용이 없어, 소비 서비스가 함수를 직접 호출 |
| `go-frefins-sdk` 의존 | 없음 — 두 SDK는 독립적으로 유지한다 |
| 삭제 정책 | 영향 없음 (암복호화 함수만 제공) |

## 확인이 필요한 항목 → 결정 (2026-08-23 구현 중 확정)

| # | 항목 | 결정 |
|---|---|---|
| 1 | Tink Go 모듈·버전 | `github.com/tink-crypto/tink-go/v2 v2.8.0` + `github.com/tink-crypto/tink-go-awskms/v3 v3.0.0`로 고정. awskms는 v2.1.0(AWS SDK v1, 구식)과 v3.0.0(AWS SDK v2, `context.Context` 요구) 중 v3을 선택 — AWS SDK v1은 유지보수 모드라 신규 코드에 채택할 이유가 없다. tink-go-awskms v3는 `tink-go/v2`(같은 메이저)를 그대로 쓴다. Go 1.24+ 요구도 이 저장소의 `go 1.25.0`과 충돌 없음 |
| 2 | 로컬 개발용 keyset | Java 것을 재사용하지 않고 `keyset.NewHandle` + `insecurecleartextkeyset.Write`로 새로 생성해 `pkg/crypto/keys/local-{deterministic,random}-keyset.json`에 번들(`//go:embed`). 생성에 쓴 임시 스크립트는 커밋하지 않음(1회성) |
| 3 | ORM/DB 통합 타입 | **제공하지 않는다.** `Service.Encrypt*`/`Decrypt*` 함수만 노출 — 이 저장소의 다른 `pkg/*`도 프레임워크 통합 타입을 두지 않는 것과 같은 원칙. 필요해지면 그때 소비 서비스 요구를 보고 추가 |
| 4 | 첫 소비 프로젝트 | **아직 없음** — 실제 배선·계약 검증은 다음 단계로 남겨둔다 |

## 파일 구성 (예상)

```
pkg/crypto/
├── go.mod / go.sum
├── doc.go              패키지 주석 (저자 블록 없음)
├── config.go           Config, KeySource
├── service.go          Service, New(ctx, Config) — Deterministic/Random 암복호화 4개 메서드,
                         ErrUnsupportedFormat
├── keyset.go           local cleartext(go:embed 기본값)/KMS 언랩(tink-go-awskms) keyset 로딩
├── keys/
│   ├── local-deterministic-keyset.json
│   └── local-random-keyset.json
├── service_test.go     라운드트립·비교불가성·포맷 검증 테이블 테스트
└── README.md           결정적/무작위 선택 기준, "외부 연동 키에 검색 필드 금지" 명시,
                         컬럼 길이 주의(암호문 팽창)
```

(계획 대비 변경: `error.go` 대신 `service.go`에 `ErrUnsupportedFormat` 하나만 두었다 — HTTP API 에러를 감싸는 다른 `pkg/*`의 `APIError`와 달리 별도 파일이 필요한 만큼 타입이 늘지 않았다. `config.go`는 계획에 없었으나 `Config`/`KeySource`를 `service.go`와 분리해 가독성을 높였다.)

## 작업 순서

- [x] 확인이 필요한 항목(1~4) 확정
- [x] `pkg/crypto` 모듈 생성 + `go.work` 추가 + Tink 의존성 버전 고정(`tink-go/v2 v2.8.0`,
      `tink-go-awskms/v3 v3.0.0`)
- [x] `config.go` / `service.go` / `keyset.go` / `doc.go`
- [x] `README.md` — 결정적 vs 무작위 선택 기준, 무작위 암호화는 검색 불가(별도 필드 필요) +
      외부 연동 키에는 검색 필드를 절대 두지 않는다는 원칙, 컬럼 길이 주의 명시
- [x] 로컬 개발용 keyset 신규 생성 + 번들
- [x] 루트 `README.md` / `docs/design.md` / `Makefile` / `.gitlab-ci.yml`에 패키지 반영
- [x] `make build` / `make vet` / `make test` 통과 (전체 워크스페이스 기준)
- [ ] 실제 소비 프로젝트에 배선해 계약 검증 — 다음 단계
