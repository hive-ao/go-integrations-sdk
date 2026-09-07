// @author Seok Kyun. Choi.
// @since 2026-07-09
package dooray

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Client is the Dooray API HTTP client.
type Client struct {
	host       string
	fileHost   string // drive/v1 upload, download, and version-update only — see SetFileHost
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
		host:     host,
		fileHost: defaultFileHost(host),
		token:    token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// defaultFileHost derives the file-api host Dooray requires for drive file
// upload/download/version-update from the main API host, by rewriting the
// "://api." segment to "://file-api." (e.g. https://api.dooray.com ->
// https://file-api.dooray.com). If host doesn't match that pattern (e.g. a
// custom internal gateway), it is returned unchanged — callers on a non-SaaS
// deployment must set the correct host via SetFileHost.
func defaultFileHost(host string) string {
	const from, to = "://api.", "://file-api."
	before, after, found := strings.Cut(host, from)
	if !found {
		return host
	}
	return before + to + after
}

// SetFileHost overrides the host used for drive file upload (UploadFile),
// download (DownloadFile), and version update (UpdateFileContent). Dooray
// requires those three operations to hit a separate host — calling the main
// API host for them returns a 307 redirect, and Go's http.Client strips the
// Authorization header when a redirect crosses hosts, so relying on
// automatic redirect-following silently fails with 401. New already derives
// a same-SaaS-domain default (see defaultFileHost) — call this only when
// that default doesn't match your deployment.
func (c *Client) SetFileHost(host string) {
	c.fileHost = host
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

// getRaw issues a GET and returns the response body unread, for streaming
// consumers (DownloadFile) that must not buffer an arbitrarily large file
// into memory the way get/doHTTP do. The caller is responsible for closing
// the returned ReadCloser. On a >=400 response it reads the (small) error
// body itself and returns an *APIError, same as doHTTP.
func (c *Client) getRaw(u string) (io.ReadCloser, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+c.token)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", req.Method, req.URL, err)
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("read body: %w", err)
		}
		return nil, newAPIError(req.Method, req.URL.String(), resp.StatusCode, body)
	}
	return resp.Body, nil
}

// sendMultipart uploads a single file field (named "file") via method to u —
// used by UploadFile/UpdateFileContent. Dooray's file endpoints accept only
// one file per request. The body is streamed through an io.Pipe rather than
// buffered, so large files aren't held in memory twice.
func (c *Client) sendMultipart(method, u, filename string, r io.Reader) ([]byte, error) {
	pr, pw := io.Pipe()
	w := multipart.NewWriter(pw)
	go func() {
		part, err := w.CreateFormFile("file", filename)
		if err != nil {
			pw.CloseWithError(fmt.Errorf("create multipart field: %w", err))
			return
		}
		if _, err := io.Copy(part, r); err != nil {
			pw.CloseWithError(fmt.Errorf("write multipart body: %w", err))
			return
		}
		pw.CloseWithError(w.Close())
	}()
	req, err := http.NewRequest(method, u, pr)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+c.token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return c.do(req)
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
