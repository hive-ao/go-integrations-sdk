// @author Seok Kyun. Choi.
// @since 2026-08-12
package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// fakeExchanger is an exchanger test double — CallbackHandler tests must not
// reach Google's real discovery/token endpoints over the network.
type fakeExchanger struct {
	exchangeCalled  bool
	lastLoginHint   string
	lastAuthURLCall bool
}

func (f *fakeExchanger) AuthURL(state, codeVerifier, loginHint string) string {
	f.lastAuthURLCall = true
	f.lastLoginHint = loginHint
	return ""
}

func (f *fakeExchanger) Exchange(ctx context.Context, code, codeVerifier string) (*IDClaims, error) {
	f.exchangeCalled = true
	return &IDClaims{HD: "frefins.com", EmailVerified: true}, nil
}

func newTestAuth(oidc exchanger) *Auth {
	secret := []byte("test-secret")
	return &Auth{
		oidc:          oidc,
		session:       newJWTCodec(secret),
		sessionSecret: secret,
	}
}

func TestCallbackHandler_StateMismatch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name        string
		withCookie  bool
		queryState  string
		cookieState string
	}{
		{"ops_authstate 쿠키가 없으면 거부", false, "state-1", ""},
		{"쿼리 state가 쿠키의 state와 다르면 거부", true, "wrong-state", "expected-state"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeExchanger{}
			a := newTestAuth(fake)

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			req := httptest.NewRequest(http.MethodGet, "/auth/callback?state="+tt.queryState+"&code=abc", nil)

			if tt.withCookie {
				stateClaims := newAuthStateClaims(tt.cookieState, "verifier", "/dashboard")
				signed, err := encodeAuthState(a.sessionSecret, stateClaims)
				if err != nil {
					t.Fatalf("encodeAuthState() error = %v", err)
				}
				req.AddCookie(&http.Cookie{Name: authStateCookieName, Value: signed})
			}
			c.Request = req

			a.CallbackHandler(c)

			if w.Code != http.StatusFound {
				t.Fatalf("status = %d, want %d", w.Code, http.StatusFound)
			}
			if loc := w.Header().Get("Location"); loc != "/login?error=state" {
				t.Fatalf("Location = %q, want %q", loc, "/login?error=state")
			}
			if fake.exchangeCalled {
				t.Fatal("state 불일치 시 Exchange가 호출되지 않아야 한다")
			}
		})
	}
}

func TestLoginHandler_LoginHint(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name     string
		query    string
		wantHint string
	}{
		{"login_hint이 있으면 그대로 전달", "/auth/login?login_hint=sk.choi@frefins.com", "sk.choi@frefins.com"},
		{"login_hint이 없으면 빈 문자열로 전달", "/auth/login", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeExchanger{}
			a := newTestAuth(fake)

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, tt.query, nil)

			a.LoginHandler(c)

			if !fake.lastAuthURLCall {
				t.Fatal("AuthURL이 호출되지 않았다")
			}
			if fake.lastLoginHint != tt.wantHint {
				t.Fatalf("loginHint = %q, want %q", fake.lastLoginHint, tt.wantHint)
			}
		})
	}
}
