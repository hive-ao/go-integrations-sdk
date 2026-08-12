// @author Seok Kyun. Choi.
// @since 2026-08-12
package auth

import (
	"context"
	"fmt"
)

// Config are the required inputs to build an Auth. All fields are mandatory
// except CookieDomain/Secure, which local development leaves zero-valued.
type Config struct {
	// GoogleClientID/GoogleClientSecret identify the OAuth client registered
	// in Google Cloud Console (ops-console-prod or ops-console-local).
	GoogleClientID     string
	GoogleClientSecret string
	// RedirectURL is this service's own absolute /auth/callback URL, e.g.
	// "https://deploy.frefins.link/auth/callback".
	RedirectURL string
	// HostedDomain is the Google Workspace domain allowed to log in, e.g.
	// "frefins.com". Required (not defaulted) so a missing value fails
	// fast instead of silently accepting any domain.
	HostedDomain string
	// SessionSecret signs the HS256 session/authstate JWTs. It MUST be the
	// identical value across every service sharing SSO — a mismatch breaks
	// cross-service login silently.
	SessionSecret string
	// CookieDomain is the cookie's Domain attribute, e.g. ".frefins.link" in
	// production. Leave "" for host-only cookies in local development.
	CookieDomain string
	// Secure sets the cookie's Secure attribute. Only false for local http
	// development; production must always set true.
	Secure bool
}

// Auth wires together the Google OIDC exchange, session codec, and the gin
// handlers/middleware every service needs to act as an OIDC relying party.
type Auth struct {
	oidc          exchanger
	session       Codec
	sessionSecret []byte
	cookieDomain  string
	secure        bool
}

// New builds an Auth from cfg, discovering Google's OIDC configuration.
func New(ctx context.Context, cfg Config) (*Auth, error) {
	if cfg.SessionSecret == "" {
		return nil, fmt.Errorf("auth: SessionSecret은 필수입니다")
	}
	if cfg.HostedDomain == "" {
		return nil, fmt.Errorf("auth: HostedDomain은 필수입니다")
	}

	client, err := newOIDCClient(ctx, cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.RedirectURL, cfg.HostedDomain)
	if err != nil {
		return nil, err
	}

	secret := []byte(cfg.SessionSecret)
	return &Auth{
		oidc:          client,
		session:       newJWTCodec(secret),
		sessionSecret: secret,
		cookieDomain:  cfg.CookieDomain,
		secure:        cfg.Secure,
	}, nil
}
