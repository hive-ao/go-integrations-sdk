# pkg/crypto

외부 연동 키(API 토큰·시크릿 등) 암복호화를 위한 Google Tink 기반 라이브러리입니다. 이 SDK의
다른 `pkg/*` 클라이언트(Dooray/GitLab/Slack/Grafana/Kafka 등)를 위해 소비 서비스가 자체 DB에
자격증명을 저장할 때 쓰는 용도입니다.

"우리 인프라" 데이터의 컬럼 암호화는 이 패키지의 대상이 아닙니다 — `go-frefins-sdk`의 `crypto`
패키지가 그 역할을 담당합니다. 두 패키지는 서로 의존하지 않는 독립 구현입니다.

## 주요 기능

- **결정적 암호화**(AES-SIV) — 동일 평문은 항상 동일 암호문. `WHERE =` 동등비교 검색이 필요한
  값에 사용
- **무작위 암호화**(AES-GCM) — 동일 평문이라도 매번 다른 암호문. 검색이 필요 없는 값에 사용
- **키 소스 분기**(`local`/`kms`) — 로컬 개발은 번들된 cleartext keyset, 운영은 AWS KMS 봉투암호화
  keyset을 직접 언랩

## 결정적 vs 무작위 — 어느 쪽을 쓸지

| | 결정적(AES-SIV) | 무작위(AES-GCM) |
|---|---|---|
| 같은 평문 → 같은 암호문 | 예 | 아니오 |
| `WHERE =` 검색 가능 | 예 (암호문 그대로) | **불가능** |
| 용도 | 검색이 필요한 값 (예: 외부 시스템 사용자 식별자) | **외부 연동 키(API 토큰·시크릿)** |

🔴 **외부 연동 키에는 검색용 보조 필드(해시·블라인드 인덱스 등)를 절대 추가하지 않습니다.**
액세스 키·토큰류는 "이 값으로 행을 찾는" 조회 패턴 자체가 정상적으로 존재하면 안 되는 데이터입니다.
검색 가능한 파생값을 옆에 두면 "같은 키를 쓰는 다른 레코드를 찾을 수 있는" 상관관계(correlation)
채널이 생겨, 무작위 암호화를 쓰는 이유(암호문만으로는 평문이 같은지조차 알 수 없게 하는 것)를
스스로 무력화합니다. "이 토큰 값으로 조회해야 한다"는 요구가 나오면 필드를 추가할 게 아니라 설계를
재검토해야 합니다.

일반 컬럼(검색이 정당한 요구사항인 값)에서 무작위 암호화를 썼는데 나중에 검색이 필요해지면, 이
패키지는 그 검색을 대신 지원해주지 않습니다 — 검색용 값을 저장할 별도 필드를 스키마에 추가하거나
그 컬럼 자체를 결정적 암호화로 바꿔야 합니다.

## 사용법

```go
import (
    "context"

    "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/crypto"
)

svc, err := crypto.New(context.Background(), crypto.Config{
    KeySource: crypto.KeySourceLocal, // 로컬 개발: 번들된 keyset 사용
})

ciphertext, err := svc.EncryptRandom(botToken)   // 외부 연동 키 저장 시
plaintext, err := svc.DecryptRandom(ciphertext)  // 조회 시
```

운영 환경(AWS KMS로 봉투암호화된 keyset 사용):

```go
svc, err := crypto.New(ctx, crypto.Config{
    KeySource:           crypto.KeySourceKMS,
    KMSKeyURI:            "aws-kms://arn:aws:kms:ap-northeast-2:<account-id>:key/<id>",
    DeterministicKeyset:  wrappedDeterministicKeysetJSON, // AWS Secrets Manager 등에서 호출자가 조회
    RandomKeyset:         wrappedRandomKeysetJSON,
})
```

이 패키지는 Secrets Manager 조회나 설정 파일 파싱을 하지 않습니다 — 봉투암호화된 keyset 문자열
자체를 얻는 방법은 호출자(소비 서비스) 책임이고, 이 패키지는 그 문자열을 받아 AWS KMS로 풀기만
합니다(`tink-go-awskms` 사용, 기본 AWS 자격증명 체인).

## 컬럼 길이 — 암호문 팽창 주의

암호문은 `v1:` 접두사 + base64 인코딩에 AES-GCM의 nonce·인증 태그까지 더해져 평문보다 훨씬
깁니다. 좁은 컬럼(예: `varchar(20)`)에 그대로 저장하면 실패합니다 — 적용 전에 `varchar(255)`
이상 또는 `text`로 컬럼을 늘려야 합니다.

## 참고 구현

Java 버전(`frefins-spring-boot2-crypto`, "우리 인프라" 대상)과 같은 알고리즘·포맷(`v1:` 접두 +
base64)을 쓰지만 키셋이 서로 달라 암호문 상호 호환 대상은 아닙니다. 레거시 ARIA 암호문 dual-read,
JPA/MyBatis 자동 적용 같은 Java 전용 기능은 이 패키지에 없습니다 — 외부 연동 키는 신규 데이터라
레거시 마이그레이션 대상이 없고, Go에는 대응하는 리플렉션 기반 ORM 자동 적용 메커니즘이 없습니다.

## 로컬 개발용 keyset

`keys/local-deterministic-keyset.json` / `keys/local-random-keyset.json`은 이 패키지 전용으로
새로 생성한 cleartext keyset입니다(Java 참고 구현의 keyset을 재사용하지 않음 — 도메인이 다르면
키도 달라야 합니다). **로컬 개발·테스트 전용이며 운영에서는 반드시 `KeySourceKMS`를 씁니다.**
