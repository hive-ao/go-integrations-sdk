# pkg/auth

frefins.com Google Workspace 계정으로 로그인하는 OIDC Relying Party + 무상태 세션 쿠키 구현체.
`go-devopsman`·`go-dashboard`가 이 패키지 하나를 공유해서 한 번 로그인하면 두 서비스 모두
로그인 상태가 되는 SSO를 구성한다. 설계 배경·트레이드오프는
[ops-console의 작업 계획](../../../../ops-console/docs/tasks/20260812-google-oidc-sso.md)을 참고한다
(다른 저장소이므로 클론 경로에 따라 상대 경로가 달라질 수 있다).

## 구조

각 서비스가 직접 OIDC Relying Party 역할을 수행한다(별도 인증 서버 없음). 서비스 간 공유하는
것은 세션 서명 비밀키(`SessionSecret`) 하나뿐이다 — 두 서비스가 같은 값을 읽으면 쿠키
`Domain=.frefins.link`를 통해 SSO가 성립한다.

## 사용

```go
import (
    "context"

    "github.com/gin-gonic/gin"
    "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/auth"
)

a, err := auth.New(context.Background(), auth.Config{
    GoogleClientID:     cfg.OIDC.ClientID,
    GoogleClientSecret: cfg.OIDC.ClientSecret,
    RedirectURL:        "https://deploy.frefins.link/auth/callback",
    HostedDomain:       "frefins.com",
    SessionSecret:      cfg.OIDC.SessionSecret, // 두 서비스가 반드시 같은 값
    CookieDomain:       ".frefins.link",        // 로컬은 "" (host-only)
    Secure:             true,                    // 로컬은 false
})

r.GET("/auth/login", a.LoginHandler)
r.GET("/auth/callback", a.CallbackHandler)
r.GET("/auth/me", a.RequireAuth, a.MeHandler)
r.POST("/auth/logout", auth.RequireOrigin(allowedOrigins...), a.LogoutHandler)

api := r.Group("/api")
api.Use(a.RequireAuth) // 미인증 요청은 401 (리다이렉트 아님)
```

`a.RequireAuth`가 성공하면 `*auth.SessionClaims`를 `gin.Context`에 `auth.ContextUserKey`로
저장한다. `redirect` 쿼리 파라미터(예: `/auth/login?redirect=/deployments/42`)는
`auth.SanitizeRedirect`로 검증되어 open redirect가 원천 차단된다 — 화이트리스트를 별도로
관리할 필요가 없다. `login_hint` 쿼리 파라미터(예: `/auth/login?login_hint=sk.choi@frefins.com`)는
Google 계정 선택 화면에 그대로 전달된다 — 브라우저에 여러 Google 세션이 있을 때 선택 화면을
건너뛰게 하는 UX 편의용이며, 보안 검증과는 무관하다(빈 값이면 생략).

`LoginHandler`가 만드는 authorize URL은 `prompt=select_account`를 항상 포함한다(`v0.1.3+`) —
이미 로그인된 계정이 하나뿐이어도 구글이 계정 선택 화면을 건너뛰지 않고 최소 한 번 클릭하게
만든다. go-devopsman에서 겪은 사파리·엣지 로그인 반복 실패를 조사하며 "구글의 무상호작용 자동
리다이렉트가 사파리·엣지의 bounce tracking 방지에 걸린다"는 가설로 추가했으나, 실제 원인은
소비 서비스의 `cookie_domain` 설정 오타였음이 나중에 확인됐다(자세한 내용은 go-devopsman의
`docs/troubleshooting.md` 참고) — 즉 이 파라미터가 그 문제를 고친 것은 아니다. 다만 매번 계정
선택을 강제하는 것 자체는 다른 세션의 계정으로 잘못 로그인하는 것을 막는 실익이 있어 유지한다.

## 쿠키 계약

두 서비스가 공유하는 계약이다. 한쪽만 바꾸면 SSO가 조용히 깨진다.

| 쿠키 | 값 | 속성 |
|---|---|---|
| `ops_session` | HS256 JWT (`SessionClaims`) | `HttpOnly; SameSite=Lax; Path=/; Max-Age=30d` (+`Secure`/`Domain`은 `Config`가 결정) |
| `ops_authstate` | HS256 JWT (state/PKCE verifier/redirect) | `HttpOnly; SameSite=Lax; Path=/auth; Max-Age=10m` |

`SessionClaims`의 `iss`/`aud`는 `"ops-console"`로 고정이다. 세션은 잔여 기간이 15일 미만이면
`RequireAuth`가 요청 처리 중 자동으로 재발급한다(슬라이딩 갱신).

## 인증 실패 시 리다이렉트

`CallbackHandler`는 실패 사유를 `/login?error=<reason>` 쿼리로 프론트에 전달한다 —
프론트가 이 값으로 거부 사유를 사람이 읽을 수 있게 표시한다.

| `error` 값 | 의미 |
|---|---|
| `state` | state 불일치·`ops_authstate` 쿠키 없음/만료 — 콜백 위조 또는 시간 초과 |
| `domain` | `hd` 클레임 불일치 또는 `email_verified=false` — frefins.com 계정이 아님 |
| `login_failed` | 그 외 코드 교환/ID 토큰 검증 실패 |

## Google 로그아웃은 하지 않는다

`LogoutHandler`는 `ops_session` 쿠키만 지운다. Google 계정 자체는 로그아웃시키지 않는다 —
사용자의 다른 Google 서비스 세션까지 끊는 과한 부작용을 피하기 위한 의도된 동작이다. 재로그인
시 계정 선택 없이 통과한다.

## API

### 진입점 (auth.go)

| 심볼 | 설명 |
|---|---|
| `Config` | `New`에 필요한 입력값 (클라이언트 ID/시크릿, redirect URL, 허용 도메인, 세션 비밀키, 쿠키 속성) |
| `New(ctx, cfg) (*Auth, error)` | Google OIDC discovery 수행 후 `Auth` 생성 |

### 핸들러 (handler.go)

| 심볼 | 설명 |
|---|---|
| `(*Auth) LoginHandler(c *gin.Context)` | `GET /auth/login` — state+PKCE 생성, `ops_authstate` 발급, Google로 리다이렉트 |
| `(*Auth) CallbackHandler(c *gin.Context)` | `GET /auth/callback` — state 대조, code 교환, `ops_session` 발급 |
| `(*Auth) MeHandler(c *gin.Context)` | `GET /auth/me` — `RequireAuth` 뒤에 마운트해야 함 |
| `(*Auth) LogoutHandler(c *gin.Context)` | `POST /auth/logout` — 세션 쿠키 삭제 |

### 미들웨어 (middleware.go)

| 심볼 | 설명 |
|---|---|
| `(*Auth) RequireAuth(c *gin.Context)` | 세션 검증. 미인증 시 401(JSON) |
| `RequireOrigin(allowed ...string) gin.HandlerFunc` | 상태 변경 요청의 `Origin` 헤더 검증 (CSRF 방어 심화) |

### 세션 (session.go)

| 심볼 | 설명 |
|---|---|
| `SessionClaims` | 세션 쿠키 페이로드 (`email`/`name`/`picture`/`hd` + 표준 JWT 클레임) |
| `NewSessionClaims(sub, email, name, picture, hd) SessionClaims` | 30일 만료로 클레임 생성 |
| `NeedsRenewal(*SessionClaims) bool` | 잔여 기간 15일 미만이면 true (슬라이딩 갱신 판단) |
| `Codec` | 세션 인코딩/디코딩 인터페이스. 현재는 HS256 JWT(`jwtCodec`)만 구현 — 서버 저장소로 교체 가능하도록 인터페이스 뒤에 둠 |

### OIDC (oidc.go)

| 심볼 | 설명 |
|---|---|
| `IDClaims` | 검증된 Google ID 토큰에서 뽑은 필드 |
| `ErrWrongDomain` | `hd` 클레임이 `HostedDomain`과 불일치 |
| `ErrEmailNotVerified` | `email_verified=false` |

### Redirect (redirect.go)

| 심볼 | 설명 |
|---|---|
| `SanitizeRedirect(path string) string` | `/`로 시작하지 않거나 `//`·`\`·개행을 포함하면 `/`로 대체 |
