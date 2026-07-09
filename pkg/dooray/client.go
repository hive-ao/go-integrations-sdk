// @author Seok Kyun. Choi.
// @since 2026-07-09
package dooray

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Client is the Dooray API HTTP client.
type Client struct {
	host       string
	token      string
	httpClient *http.Client

	pacingMu    sync.Mutex
	pacingCount int
	pacingBatch int           // SendChannelMessage 몇 건마다 pacingDelay만큼 대기할지. 0 이하면 비활성화
	pacingDelay time.Duration // 0이면 비활성화
}

// New creates a Dooray client for the given host and API token.
func New(host, token string) *Client {
	return &Client{
		host:  host,
		token: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SetSendPacing configures pacing for SendChannelMessage: after every batchSize calls,
// the call waits delay before proceeding. Messages are never dropped — only delayed.
// SendDirectMessage is not paced. batchSize <= 0 or delay <= 0 disables pacing (the default).
func (c *Client) SetSendPacing(batchSize int, delay time.Duration) {
	c.pacingMu.Lock()
	defer c.pacingMu.Unlock()
	c.pacingBatch = batchSize
	c.pacingDelay = delay
}

// paceChannelSend blocks for pacingDelay once every pacingBatch calls, if pacing is enabled.
func (c *Client) paceChannelSend() {
	c.pacingMu.Lock()
	if c.pacingBatch <= 0 || c.pacingDelay <= 0 {
		c.pacingMu.Unlock()
		return
	}
	c.pacingCount++
	shouldWait := c.pacingCount%c.pacingBatch == 0
	c.pacingMu.Unlock()
	if shouldWait {
		time.Sleep(c.pacingDelay)
	}
}

// projectBase returns the base URL for project-scoped API calls.
func (c *Client) projectBase(projectID string) string {
	return c.host + "/project/v1/projects/" + projectID
}

func (c *Client) get(u string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+c.token)
	return c.do(req)
}

func (c *Client) postJSON(u string, payload any) ([]byte, error) {
	return c.sendJSON(http.MethodPost, u, payload)
}

// post issues a POST request with no request body, for endpoints Dooray
// documents as taking none (e.g. set-done).
func (c *Client) post(u string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+c.token)
	return c.do(req)
}

// delete issues a DELETE request with no request body.
func (c *Client) delete(u string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodDelete, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+c.token)
	return c.do(req)
}

func (c *Client) sendJSON(method, u string, payload any) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal payload: %w", err)
	}
	req, err := http.NewRequest(method, u, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+c.token)
	req.Header.Set("Content-Type", "application/json")
	return c.do(req)
}

func (c *Client) do(req *http.Request) ([]byte, error) {
	return doHTTP(c.httpClient, req)
}

// doHTTP executes req and returns its body, translating a >=400 response
// into an *APIError. It is a free function (not a Client method) so
// AdminClient — which talks to a different host/token but expects the
// same response handling — can share it without depending on Client.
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
