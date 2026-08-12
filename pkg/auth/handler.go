// @author Seok Kyun. Choi.
// @since 2026-08-12
package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

// authStateCookieName is the name of the short-lived login flow cookie.
const authStateCookieName = "ops_authstate"

// LoginHandler starts the OIDC login flow: generates state + a PKCE
// verifier, stashes them (plus the sanitized return path) in a signed
// ops_authstate cookie, and redirects the browser to Google. An optional
// login_hint query parameter is passed through to Google's account chooser
// (a UX convenience only — it does not bypass the hd/email_verified checks
// Exchange performs).
func (a *Auth) LoginHandler(c *gin.Context) {
	state := randomToken()
	verifier := oauth2.GenerateVerifier()
	redirect := SanitizeRedirect(c.Query("redirect"))
	loginHint := c.Query("login_hint")

	stateClaims := newAuthStateClaims(state, verifier, redirect)
	signed, err := encodeAuthState(a.sessionSecret, stateClaims)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	a.setAuthStateCookie(c, signed)
	c.Redirect(http.StatusFound, a.oidc.AuthURL(state, verifier, loginHint))
}

// CallbackHandler completes the OIDC flow: validates state against the
// ops_authstate cookie, exchanges the code (verifying hd/email_verified),
// issues the ops_session cookie, and returns the browser to the original path.
func (a *Auth) CallbackHandler(c *gin.Context) {
	raw, err := c.Cookie(authStateCookieName)
	a.clearAuthStateCookie(c)
	if err != nil || raw == "" {
		c.Redirect(http.StatusFound, "/login?error=state")
		return
	}

	stateClaims, err := decodeAuthState(a.sessionSecret, raw)
	if err != nil || stateClaims.State != c.Query("state") {
		c.Redirect(http.StatusFound, "/login?error=state")
		return
	}

	code := c.Query("code")
	if code == "" {
		c.Redirect(http.StatusFound, "/login?error=state")
		return
	}

	claims, err := a.oidc.Exchange(c.Request.Context(), code, stateClaims.CodeVerifier)
	if err != nil {
		reason := "login_failed"
		if errors.Is(err, ErrWrongDomain) || errors.Is(err, ErrEmailNotVerified) {
			reason = "domain"
		}
		c.Redirect(http.StatusFound, "/login?error="+reason)
		return
	}

	session := NewSessionClaims(claims.Sub, claims.Email, claims.Name, claims.Picture, claims.HD)
	signed, err := a.session.Encode(session)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	a.setSessionCookie(c, signed)
	c.Redirect(http.StatusFound, stateClaims.Redirect)
}

// MeHandler returns the authenticated user. Mount it behind RequireAuth —
// it reads claims already validated and stored under ContextUserKey.
func (a *Auth) MeHandler(c *gin.Context) {
	claims := c.MustGet(ContextUserKey).(*SessionClaims)
	c.JSON(http.StatusOK, gin.H{
		"email":   claims.Email,
		"name":    claims.Name,
		"picture": claims.Picture,
	})
}

// LogoutHandler clears the session cookie and sends the browser to /login.
// Google's own session is left untouched by design — see package README.
func (a *Auth) LogoutHandler(c *gin.Context) {
	a.clearSessionCookie(c)
	c.Redirect(http.StatusFound, "/login")
}

func (a *Auth) setSessionCookie(c *gin.Context, value string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookieName, value, int(sessionMaxAge.Seconds()), "/", a.cookieDomain, a.secure, true)
}

func (a *Auth) clearSessionCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookieName, "", -1, "/", a.cookieDomain, a.secure, true)
}

// setAuthStateCookie/clearAuthStateCookie always use a host-only cookie
// (empty Domain), unlike the session cookie. ops_authstate is a short-lived,
// per-flow value — sharing it across *.frefins.link like the session cookie
// would let two services' concurrent login flows overwrite each other's
// state and break the loser's callback with a state mismatch.
func (a *Auth) setAuthStateCookie(c *gin.Context, value string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(authStateCookieName, value, int(authStateMaxAge.Seconds()), "/auth", "", a.secure, true)
}

func (a *Auth) clearAuthStateCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(authStateCookieName, "", -1, "/auth", "", a.secure, true)
}

// randomToken returns a URL-safe random string suitable for the OIDC state
// parameter (128 bits of entropy).
func randomToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
