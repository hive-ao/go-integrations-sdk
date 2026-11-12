// @author Seok Kyun. Choi.
// @since 2026-10-09
package youtube

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
	yt "google.golang.org/api/youtube/v3"
	yta "google.golang.org/api/youtubeanalytics/v2"
)

// Options configures NewClient.
type Options struct {
	// OAuth is the OAuth client config (see OAuthConfig). Required unless HTTPClient is set.
	OAuth *oauth2.Config
	// Store holds the user's token. Required unless HTTPClient is set.
	Store TokenStore
	// ChunkSize is the resumable upload chunk size in bytes. Zero means 8 MiB.
	ChunkSize int

	// HTTPClient replaces the authenticated client entirely (OAuth and Store
	// are ignored). Intended for tests.
	HTTPClient *http.Client
	// Endpoint overrides the Data API base URL. Intended for tests.
	Endpoint string
	// AnalyticsEndpoint overrides the Analytics API base URL; empty uses Endpoint.
	AnalyticsEndpoint string
}

// Client is a YouTube Data v3 and Analytics v2 client for the authorizing
// user's channel: reads, upload, edits, playlists, comment replies, captions
// and reports. It provides no delete call. Generated client types never
// leave this package.
type Client struct {
	data      *yt.Service
	analytics *yta.Service
	chunk     int
	hc        *http.Client
}

// NewClient builds a client from the stored OAuth token. It returns
// ErrNoToken (wrapped) when the user has not logged in.
func NewClient(ctx context.Context, opts Options) (*Client, error) {
	hc := opts.HTTPClient
	if hc == nil {
		if opts.OAuth == nil || opts.Store == nil {
			return nil, errors.New("youtube: OAuth config and token store are required")
		}
		tok, err := opts.Store.Load(ctx)
		if err != nil {
			return nil, fmt.Errorf("youtube: load token: %w", err)
		}
		if tok == nil {
			return nil, ErrNoToken
		}
		src := &persistingSource{ctx: ctx, src: opts.OAuth.TokenSource(ctx, tok), store: opts.Store, last: tok.AccessToken}
		hc = oauth2.NewClient(ctx, src)
	}
	dataOpts := []option.ClientOption{option.WithHTTPClient(hc)}
	anOpts := []option.ClientOption{option.WithHTTPClient(hc)}
	if opts.Endpoint != "" {
		dataOpts = append(dataOpts, option.WithEndpoint(opts.Endpoint))
		anOpts = append(anOpts, option.WithEndpoint(opts.Endpoint))
	}
	if opts.AnalyticsEndpoint != "" {
		anOpts = append(anOpts[:1], option.WithEndpoint(opts.AnalyticsEndpoint))
	}
	data, err := yt.NewService(ctx, dataOpts...)
	if err != nil {
		return nil, fmt.Errorf("youtube: create data service: %w", err)
	}
	an, err := yta.NewService(ctx, anOpts...)
	if err != nil {
		return nil, fmt.Errorf("youtube: create analytics service: %w", err)
	}
	chunk := opts.ChunkSize
	if chunk <= 0 {
		chunk = 8 << 20
	}
	return &Client{data: data, analytics: an, chunk: chunk, hc: hc}, nil
}

// APIError is an error response from the YouTube APIs or the OAuth token endpoint.
type APIError struct {
	StatusCode int
	// Reason is the API's machine-readable reason (quotaExceeded, videoNotFound, invalid_grant …).
	Reason  string
	Message string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("youtube: status %d (%s): %s", e.StatusCode, e.Reason, e.Message)
	}
	return fmt.Sprintf("youtube: status %d: %s", e.StatusCode, e.Message)
}

// Error kinds returned by KindOf.
const (
	KindAuth            = "auth"
	KindQuota           = "quota"
	KindNotFound        = "not_found"
	KindInvalidArgument = "invalid_argument"
	KindForbidden       = "forbidden"
	KindError           = "error"
)

var quotaReasons = map[string]bool{
	"quotaExceeded": true, "dailyLimitExceeded": true, "rateLimitExceeded": true, "userRateLimitExceeded": true,
}

// KindOf classifies an error for callers that map errors to codes: auth
// (no/expired/revoked token), quota, not_found, invalid_argument, forbidden
// (no permission on the channel) or error.
func KindOf(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, ErrNoToken) {
		return KindAuth
	}
	var ae *APIError
	if !errors.As(err, &ae) {
		return KindError
	}
	switch {
	case ae.StatusCode == 401, ae.Reason == "invalid_grant", ae.Reason == "authError":
		return KindAuth
	case ae.StatusCode == 429, quotaReasons[ae.Reason]:
		return KindQuota
	case ae.StatusCode == 404:
		return KindNotFound
	case ae.StatusCode == 400:
		return KindInvalidArgument
	case ae.StatusCode == 403:
		return KindForbidden
	}
	return KindError
}

// wrapErr converts library errors into *APIError; other errors pass through.
func wrapErr(err error) error {
	if err == nil {
		return nil
	}
	var ge *googleapi.Error
	if errors.As(err, &ge) {
		reason := ""
		if len(ge.Errors) > 0 {
			reason = ge.Errors[0].Reason
		}
		return &APIError{StatusCode: ge.Code, Reason: reason, Message: ge.Message}
	}
	var re *oauth2.RetrieveError
	if errors.As(err, &re) {
		return &APIError{StatusCode: 401, Reason: re.ErrorCode, Message: re.ErrorDescription}
	}
	return err
}

// clampLimit applies a default and maximum to a requested limit.
func clampLimit(limit, def, max int) int {
	if limit <= 0 {
		return def
	}
	if limit > max {
		return max
	}
	return limit
}

// truncate shortens s to n runes, appending "…" when cut.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
