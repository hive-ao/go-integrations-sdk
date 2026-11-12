// @author Seok Kyun. Choi.
// @since 2026-10-09
package ga4

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/analyticsadmin/v1beta"
	"google.golang.org/api/analyticsdata/v1beta"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
	htransport "google.golang.org/api/transport/http"
)

// readonlyScope is the only OAuth scope this package ever requests.
const readonlyScope = "https://www.googleapis.com/auth/analytics.readonly"

// Options configures NewClient.
type Options struct {
	// CredentialsFile is the path of a service account JSON key. When empty,
	// Application Default Credentials are used (GOOGLE_APPLICATION_CREDENTIALS
	// or a user-created ADC file).
	CredentialsFile string

	// HTTPClient, when set, replaces the authenticated client entirely
	// (CredentialsFile is ignored). Intended for tests.
	HTTPClient *http.Client

	// Endpoint overrides the API base URL for both the Data and Admin APIs.
	// Intended for tests.
	Endpoint string
}

// Client is a read-only Google Analytics 4 client. It exposes only lookup
// functions (account summaries, property, metadata, reports, realtime
// reports, compatibility checks); no write or delete call is provided.
// Generated client types never leave this package.
type Client struct {
	data  *analyticsdata.Service
	admin *analyticsadmin.Service
	hc    *http.Client
}

// NewClient builds a GA4 client with the analytics.readonly scope.
func NewClient(ctx context.Context, opts Options) (*Client, error) {
	var co []option.ClientOption
	switch {
	case opts.HTTPClient != nil:
		co = append(co, option.WithHTTPClient(opts.HTTPClient))
	case opts.CredentialsFile != "":
		co = append(co, option.WithCredentialsFile(opts.CredentialsFile), option.WithScopes(readonlyScope))
	default:
		if _, err := google.FindDefaultCredentials(ctx, readonlyScope); err != nil {
			return nil, fmt.Errorf("ga4: find default credentials: %w", err)
		}
		co = append(co, option.WithScopes(readonlyScope))
	}
	if opts.Endpoint != "" {
		co = append(co, option.WithEndpoint(opts.Endpoint))
	}
	data, err := analyticsdata.NewService(ctx, co...)
	if err != nil {
		return nil, fmt.Errorf("ga4: create data service: %w", err)
	}
	admin, err := analyticsadmin.NewService(ctx, co...)
	if err != nil {
		return nil, fmt.Errorf("ga4: create admin service: %w", err)
	}
	hc, _, err := htransport.NewClient(ctx, co...)
	if err != nil {
		return nil, fmt.Errorf("ga4: create http client: %w", err)
	}
	return &Client{data: data, admin: admin, hc: hc}, nil
}

// APIError is returned for any non-2xx GA4 API response.
type APIError struct {
	StatusCode int
	Message    string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	return fmt.Sprintf("ga4: status %d: %s", e.StatusCode, e.Message)
}

// wrapErr converts a generated-client googleapi.Error into *APIError.
func wrapErr(err error) error {
	var ge *googleapi.Error
	if errors.As(err, &ge) {
		return &APIError{StatusCode: ge.Code, Message: ge.Message}
	}
	return err
}

// NormalizeProperty accepts "123456789" or "properties/123456789" and returns
// the resource name form. An empty value is an error.
func NormalizeProperty(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", errors.New("ga4: property is required")
	}
	if strings.HasPrefix(p, "properties/") {
		return p, nil
	}
	return "properties/" + p, nil
}
