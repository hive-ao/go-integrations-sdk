// @author Seok Kyun. Choi.
// @since 2026-08-12
package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	sessionIssuer   = "ops-console"
	sessionAudience = "ops-console"

	sessionMaxAge   = 30 * 24 * time.Hour
	renewThreshold  = 15 * 24 * time.Hour
	authStateMaxAge = 10 * time.Minute
)

// SessionClaims is the payload carried by the ops_session cookie.
type SessionClaims struct {
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
	HD      string `json:"hd"`
	jwt.RegisteredClaims
}

// NewSessionClaims builds SessionClaims for sub/email/name/picture/hd with a
// fresh 30-day expiry.
func NewSessionClaims(sub, email, name, picture, hd string) SessionClaims {
	now := time.Now()
	return SessionClaims{
		Email:   email,
		Name:    name,
		Picture: picture,
		HD:      hd,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    sessionIssuer,
			Subject:   sub,
			Audience:  jwt.ClaimStrings{sessionAudience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(sessionMaxAge)),
		},
	}
}

// NeedsRenewal reports whether claims are within renewThreshold of expiry and
// should be re-issued with a fresh 30-day window (sliding session).
func NeedsRenewal(claims *SessionClaims) bool {
	return time.Until(claims.ExpiresAt.Time) < renewThreshold
}

// Codec encodes/decodes SessionClaims to an opaque cookie value. jwtCodec (a
// stateless HS256 JWT) is the only implementation today; swap in a
// server-side store implementation if session revocation is ever required.
type Codec interface {
	Encode(SessionClaims) (string, error)
	Decode(raw string) (*SessionClaims, error)
}

// jwtCodec signs/verifies SessionClaims as an HS256 JWT.
type jwtCodec struct {
	secret []byte
}

func newJWTCodec(secret []byte) *jwtCodec {
	return &jwtCodec{secret: secret}
}

// Encode signs claims into an HS256 JWT string.
func (c *jwtCodec) Encode(claims SessionClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(c.secret)
	if err != nil {
		return "", fmt.Errorf("세션을 서명할 수 없습니다: %w", err)
	}
	return signed, nil
}

// Decode verifies raw as an HS256 JWT with the expected issuer/audience,
// rejecting expired, forged, or alg-confused tokens.
func (c *jwtCodec) Decode(raw string) (*SessionClaims, error) {
	var claims SessionClaims
	_, err := jwt.ParseWithClaims(raw, &claims, func(t *jwt.Token) (interface{}, error) {
		return c.secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(sessionIssuer),
		jwt.WithAudience(sessionAudience),
	)
	if err != nil {
		return nil, fmt.Errorf("세션 쿠키를 검증할 수 없습니다: %w", err)
	}
	return &claims, nil
}

// authStateClaims carries the login flow's CSRF state, PKCE verifier, and
// return path across the redirect to Google (stored in ops_authstate).
type authStateClaims struct {
	State        string `json:"state"`
	CodeVerifier string `json:"code_verifier"`
	Redirect     string `json:"redirect"`
	jwt.RegisteredClaims
}

func newAuthStateClaims(state, codeVerifier, redirect string) authStateClaims {
	now := time.Now()
	return authStateClaims{
		State:        state,
		CodeVerifier: codeVerifier,
		Redirect:     redirect,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(authStateMaxAge)),
		},
	}
}

func encodeAuthState(secret []byte, claims authStateClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(secret)
	if err != nil {
		return "", fmt.Errorf("로그인 임시 상태를 서명할 수 없습니다: %w", err)
	}
	return signed, nil
}

func decodeAuthState(secret []byte, raw string) (*authStateClaims, error) {
	var claims authStateClaims
	_, err := jwt.ParseWithClaims(raw, &claims, func(t *jwt.Token) (interface{}, error) {
		return secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, fmt.Errorf("로그인 임시 상태를 검증할 수 없습니다: %w", err)
	}
	return &claims, nil
}
