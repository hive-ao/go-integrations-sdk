// @author Seok Kyun. Choi.
// @since 2026-08-12
package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SessionCookieName is the name of the long-lived session cookie.
const SessionCookieName = "ops_session"

// ContextUserKey is the gin.Context key RequireAuth stores *SessionClaims
// under on success.
const ContextUserKey = "auth.user"

// RequireAuth validates the ops_session cookie and rejects unauthenticated
// requests with 401 — it never redirects, since only API callers (never
// the browser directly) are expected to hit routes behind this middleware.
// On success it stores *SessionClaims under ContextUserKey and, if the
// session is within its renewal window, re-issues a fresh 30-day cookie.
func (a *Auth) RequireAuth(c *gin.Context) {
	raw, err := c.Cookie(SessionCookieName)
	if err != nil || raw == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	claims, err := a.session.Decode(raw)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if NeedsRenewal(claims) {
		renewed := NewSessionClaims(claims.Subject, claims.Email, claims.Name, claims.Picture, claims.HD)
		if signed, err := a.session.Encode(renewed); err == nil {
			a.setSessionCookie(c, signed)
			claims = &renewed
		}
	}

	c.Set(ContextUserKey, claims)
	c.Next()
}

// RequireOrigin rejects requests whose Origin header isn't in allowed,
// defense in depth alongside the session cookie's SameSite=Lax attribute.
// Requests without an Origin header (same-origin top-level navigations) pass
// through unchanged.
func RequireOrigin(allowed ...string) gin.HandlerFunc {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, origin := range allowed {
		allowedSet[origin] = struct{}{}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			c.Next()
			return
		}
		if _, ok := allowedSet[origin]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "origin not allowed"})
			return
		}
		c.Next()
	}
}
