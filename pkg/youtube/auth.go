// @author Seok Kyun. Choi.
// @since 2026-10-09
package youtube

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	yt "google.golang.org/api/youtube/v3"
	yta "google.golang.org/api/youtubeanalytics/v2"
)

// Scopes are the OAuth scopes the client needs: upload, channel management,
// comments/captions (force-ssl) and read-only analytics.
var Scopes = []string{
	yt.YoutubeUploadScope,
	yt.YoutubeScope,
	yt.YoutubeForceSslScope,
	yta.YtAnalyticsReadonlyScope,
}

// ErrNoToken is returned when no OAuth token is stored; the user must log in first.
var ErrNoToken = errors.New("youtube: no OAuth token stored (log in first)")

// TokenStore persists the OAuth token (including the refresh token). The
// file-backed implementation belongs to the consumer (the CLI).
type TokenStore interface {
	// Load returns the stored token, or ErrNoToken when there is none.
	Load(ctx context.Context) (*oauth2.Token, error)
	// Save stores the token; it is called after a refresh changed the access token.
	Save(ctx context.Context, tok *oauth2.Token) error
}

// OAuthConfig builds the OAuth config from a Google "OAuth client ID
// (desktop app)" client_secret.json. redirectURL is the loopback URL the
// login flow listens on (for example "http://127.0.0.1:52341").
func OAuthConfig(clientSecretJSON []byte, redirectURL string) (*oauth2.Config, error) {
	cfg, err := google.ConfigFromJSON(clientSecretJSON, Scopes...)
	if err != nil {
		return nil, fmt.Errorf("youtube: parse client secret: %w", err)
	}
	cfg.RedirectURL = redirectURL
	return cfg, nil
}

// AuthURL returns the consent URL. It asks for offline access and forces the
// consent screen so Google returns a refresh token.
func AuthURL(cfg *oauth2.Config, state string) string {
	return cfg.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"))
}

// Exchange trades the authorization code from the redirect for a token.
func Exchange(ctx context.Context, cfg *oauth2.Config, code string) (*oauth2.Token, error) {
	tok, err := cfg.Exchange(ctx, code)
	if err != nil {
		return nil, wrapErr(err)
	}
	return tok, nil
}

// persistingSource saves the token to the store whenever a refresh changed it.
type persistingSource struct {
	ctx   context.Context
	src   oauth2.TokenSource
	store TokenStore

	mu   sync.Mutex
	last string
}

func (p *persistingSource) Token() (*oauth2.Token, error) {
	tok, err := p.src.Token()
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if tok.AccessToken != p.last {
		p.last = tok.AccessToken
		// A failed save only loses the refreshed access token; the stored
		// refresh token stays valid, so the request is not failed for it.
		_ = p.store.Save(p.ctx, tok)
	}
	return tok, nil
}
