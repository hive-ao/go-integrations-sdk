// @author Seok Kyun. Choi.
// @since 2026-11-12
package github

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/go-github/v69/github"
)

func TestRaw(t *testing.T) {
	t.Parallel()

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/api/v3/fail" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"nope"}`))
			return
		}
		b, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Echo-Method", r.Method)
		w.Header().Set("X-Echo-Query", r.URL.RawQuery)
		w.Header().Set("X-Echo-Auth", r.Header.Get("Authorization"))
		w.Header().Set("X-Echo-Path", r.URL.Path)
		w.Header().Set("X-Echo-Ctype", r.Header.Get("Content-Type"))
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write(b)
	}))
	t.Cleanup(srv.Close)
	client, err := NewClientWithBaseURL("tok", 5, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path string, q url.Values, body []byte) (*RawResponse, error) {
		return Raw(context.Background(), client, method, path, q, body)
	}

	t.Run("forwards method, path, query, body and auth", func(t *testing.T) {
		resp, err := call("post", "/things/1?x=1", url.Values{"b": {"y"}}, []byte(`{"k":1}`))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 201 || strings.TrimSpace(string(resp.Body)) != `{"k":1}` {
			t.Errorf("resp = %d %q", resp.StatusCode, resp.Body)
		}
		h := resp.Header
		if h.Get("X-Echo-Method") != "POST" || h.Get("X-Echo-Path") != "/api/v3/things/1" {
			t.Errorf("echo headers = %v", h)
		}
		if q, _ := url.ParseQuery(h.Get("X-Echo-Query")); q.Get("x") != "1" || q.Get("b") != "y" {
			t.Errorf("query = %q", h.Get("X-Echo-Query"))
		}
		if h.Get("X-Echo-Auth") != "Bearer tok" {
			t.Errorf("auth = %q", h.Get("X-Echo-Auth"))
		}
		if h.Get("X-Echo-Ctype") != "application/json" {
			t.Errorf("content-type = %q", h.Get("X-Echo-Ctype"))
		}
	})

	t.Run("GET without body", func(t *testing.T) {
		resp, err := call("GET", "/things", nil, nil)
		if err != nil || resp.Header.Get("X-Echo-Method") != "GET" || len(resp.Body) != 0 {
			t.Fatalf("resp=%v err=%v", resp, err)
		}
	})

	t.Run("DELETE is refused without a request", func(t *testing.T) {
		before := hits.Load()
		for _, m := range []string{"DELETE", "delete", " Delete "} {
			if _, err := call(m, "/things", nil, nil); !errors.Is(err, ErrDeleteNotSupported) {
				t.Errorf("%q: err = %v", m, err)
			}
		}
		if hits.Load() != before {
			t.Error("request was sent")
		}
	})

	t.Run("bad paths are refused without a request", func(t *testing.T) {
		before := hits.Load()
		for _, p := range []string{"", "things", "https://evil.example/x", "//evil.example/x", "///evil.example/x", `/\evil.example`, "/mailto:x", "/x?u=http://evil"} {
			if _, err := call("GET", p, nil, nil); err == nil {
				t.Errorf("path %q accepted", p)
			}
		}
		if hits.Load() != before {
			t.Error("request was sent")
		}
	})

	t.Run("403 is the library error type", func(t *testing.T) {
		resp, err := call("GET", "/fail", nil, nil)
		var er *github.ErrorResponse
		if resp != nil || !errors.As(err, &er) || er.Response.StatusCode != 403 {
			t.Fatalf("resp=%v err=%T %v", resp, err, err)
		}
	})
}
