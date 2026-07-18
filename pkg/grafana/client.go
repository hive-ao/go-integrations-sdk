// @author Seok Kyun. Choi.
// @since 2026-07-19
package grafana

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is a read-only Grafana API HTTP client. It exposes only typed
// lookup functions for dashboards, folders, datasources and Loki log
// queries — no write, delete, alerting-management or generic passthrough
// call is provided by this package.
type Client struct {
	host       string
	token      string
	httpClient *http.Client
}

// NewClient builds a Grafana API client authenticated with a service
// account token against host (e.g. "https://grafana.example.com").
func NewClient(host, token string, timeoutSeconds int) *Client {
	return &Client{
		host:  host,
		token: token,
		httpClient: &http.Client{
			Timeout: time.Duration(timeoutSeconds) * time.Second,
		},
	}
}

func (c *Client) get(u string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	return doHTTP(c.httpClient, req)
}

// doHTTP executes req and returns its body, translating a >=400 response
// into an *APIError.
func doHTTP(httpClient *http.Client, req *http.Request) ([]byte, error) {
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", req.Method, req.URL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, newAPIError(req.Method, req.URL.String(), resp.StatusCode, body)
	}
	return body, nil
}
