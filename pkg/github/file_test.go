// @author Seok Kyun. Choi.
// @since 2026-11-10
package github

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fileServer(t *testing.T, meta func(base string) map[string]any, raw string, rawStatus int) (*httptest.Server, *[]string) {
	t.Helper()
	var reqs []string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqs = append(reqs, r.URL.RequestURI())
		if strings.HasPrefix(r.URL.Path, "/raw/") {
			w.WriteHeader(rawStatus)
			_, _ = w.Write([]byte(raw))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(meta(srv.URL))
	}))
	t.Cleanup(srv.Close)
	return srv, &reqs
}

func TestGetFileContent_Small(t *testing.T) {
	srv, _ := fileServer(t, func(string) map[string]any {
		return map[string]any{"type": "file", "name": "a.md", "encoding": "base64",
			"content": base64.StdEncoding.EncodeToString([]byte("hello"))}
	}, "", 200)
	c, _ := NewClientWithBaseURL("tok", 5, srv.URL)
	got, err := GetFileContent(t.Context(), c, "o", "r", "a.md", "")
	if err != nil || got.Content != "hello" {
		t.Fatalf("got %+v err %v", got, err)
	}
}

func TestGetFileContent_LargeFallsBackToRaw(t *testing.T) {
	srv, reqs := fileServer(t, func(base string) map[string]any {
		return map[string]any{"type": "file", "name": "CHANGELOG.md", "encoding": "none", "content": "",
			"download_url": base + "/raw/CHANGELOG.md?ref=v1"}
	}, "big body", 200)
	c, _ := NewClientWithBaseURL("tok", 5, srv.URL)
	got, err := GetFileContent(t.Context(), c, "o", "r", "CHANGELOG.md", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Content != "big body" || got.Ref != "v1" {
		t.Fatalf("got %+v", got)
	}
	if len(*reqs) != 2 || !strings.Contains((*reqs)[0], "ref=v1") || !strings.Contains((*reqs)[1], "ref=v1") {
		t.Fatalf("ref not kept: %v", *reqs)
	}
}

func TestGetFileContent_LargeDownloadFails(t *testing.T) {
	srv, _ := fileServer(t, func(base string) map[string]any {
		return map[string]any{"type": "file", "encoding": "none", "download_url": base + "/raw/x"}
	}, "nope", 404)
	c, _ := NewClientWithBaseURL("tok", 5, srv.URL)
	if _, err := GetFileContent(t.Context(), c, "o", "r", "x", ""); err == nil || !strings.Contains(err.Error(), "HTTP 404") {
		t.Fatalf("err = %v", err)
	}
}
