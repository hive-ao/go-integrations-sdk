// @author Seok Kyun. Choi.
// @since 2026-08-12
package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// googleIssuer is Google's fixed OIDC discovery issuer.
const googleIssuer = "https://accounts.google.com"

// ErrWrongDomain means the ID token's hd claim did not match the configured
// HostedDomain — the account is outside the Workspace domain allowed to log in.
var ErrWrongDomain = errors.New("hd 클레임이 허용된 도메인과 일치하지 않습니다")

// ErrEmailNotVerified means the ID token's email_verified claim is false.
var ErrEmailNotVerified = errors.New("google id 토큰의 email_verified가 false입니다")

// IDClaims is the subset of a verified Google ID token this package uses.
type IDClaims struct {
	Sub           string
	Email         string
	EmailVerified bool
	Name          string
	Picture       string
	HD            string
}

// exchanger is the OIDC interaction handler.go depends on. oidcClient is the
// real Google-backed implementation; tests substitute a fake to avoid network
// calls to Google's discovery endpoint.
type exchanger interface {
	AuthURL(state, codeVerifier, loginHint string) string
	Exchange(ctx context.Context, code, codeVerifier string) (*IDClaims, error)
}

// oidcClient drives the Google OIDC authorization code flow with PKCE.
type oidcClient struct {
	oauth2Config oauth2.Config
	verifier     *oidc.IDTokenVerifier
	hostedDomain string
}

// newOIDCClient discovers Google's OIDC configuration and builds an
// exchanger scoped to clientID/redirectURL, enforcing hostedDomain on Exchange.
func newOIDCClient(ctx context.Context, clientID, clientSecret, redirectURL, hostedDomain string) (*oidcClient, error) {
	provider, err := oidc.NewProvider(ctx, googleIssuer)
	if err != nil {
		return nil, fmt.Errorf("google OIDC discovery에 실패했습니다: %w", err)
	}

	return &oidcClient{
		oauth2Config: oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Endpoint:     provider.Endpoint(),
			Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
		},
		verifier:     provider.Verifier(&oidc.Config{ClientID: clientID}),
		hostedDomain: hostedDomain,
	}, nil
}

// AuthURL builds the Google authorization URL for state/PKCE verifier,
// restricting the account chooser to hostedDomain (a UX hint only — Exchange
// performs the actual enforcement via the hd claim). loginHint, if non-empty,
// pre-fills/pre-selects the given email on Google's account chooser — useful
// when the browser has multiple Google sessions signed in. Both are UX hints
// only; neither is a security boundary.
//
// prompt=select_account forces Google to render an interactive account
// chooser instead of silently bouncing an already-authenticated session
// straight back to the redirect URI. Added while chasing a Safari/Edge
// login-loop bug in a consumer of this package that turned out to be an
// unrelated cookie_domain typo in that service's deployment config (see
// go-devopsman's docs/troubleshooting.md) — this param did not fix that bug.
// Kept anyway: forcing account selection on every login is harmless and
// avoids silently signing in with the wrong Google session.
func (c *oidcClient) AuthURL(state, codeVerifier, loginHint string) string {
	opts := []oauth2.AuthCodeOption{
		oauth2.S256ChallengeOption(codeVerifier),
		oauth2.SetAuthURLParam("hd", c.hostedDomain),
		oauth2.SetAuthURLParam("prompt", "select_account"),
	}
	if loginHint != "" {
		opts = append(opts, oauth2.SetAuthURLParam("login_hint", loginHint))
	}
	return c.oauth2Config.AuthCodeURL(state, opts...)
}

// Exchange trades an authorization code for a verified IDClaims, enforcing
// hd == hostedDomain and email_verified == true.
func (c *oidcClient) Exchange(ctx context.Context, code, codeVerifier string) (*IDClaims, error) {
	token, err := c.oauth2Config.Exchange(ctx, code, oauth2.VerifierOption(codeVerifier))
	if err != nil {
		return nil, fmt.Errorf("authorization code를 교환할 수 없습니다: %w", err)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return nil, fmt.Errorf("토큰 응답에 id_token이 없습니다")
	}

	idToken, err := c.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("id 토큰을 검증할 수 없습니다: %w", err)
	}

	var raw struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
		HD            string `json:"hd"`
	}
	if err := idToken.Claims(&raw); err != nil {
		return nil, fmt.Errorf("id 토큰 클레임을 읽을 수 없습니다: %w", err)
	}

	claims := &IDClaims{
		Sub:           idToken.Subject,
		Email:         raw.Email,
		EmailVerified: raw.EmailVerified,
		Name:          raw.Name,
		Picture:       raw.Picture,
		HD:            raw.HD,
	}

	return claims, validateIDClaims(claims, c.hostedDomain)
}

// validateIDClaims applies the domain/verification gate independent of
// network calls, so it can be unit tested directly.
func validateIDClaims(claims *IDClaims, hostedDomain string) error {
	if !claims.EmailVerified {
		return ErrEmailNotVerified
	}
	if claims.HD != hostedDomain {
		return ErrWrongDomain
	}
	return nil
}
