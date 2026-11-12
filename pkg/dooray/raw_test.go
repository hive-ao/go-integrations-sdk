// @author Seok Kyun. Choi.
// @since 2026-11-12
package dooray

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
)

func TestRaw(t *testing.T) {
	t.Parallel()

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/fail" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"header":{"resultCode":-1,"resultMessage":"nf"}}`))
			return
		}
		b, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Echo-Method", r.Method)
		w.Header().Set("X-Echo-Query", r.URL.RawQuery)
		w.Header().Set("X-Echo-Auth", r.Header.Get("Authorization"))
		w.Header().Set("X-Echo-Path", r.URL.Path)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write(b)
	}))
	t.Cleanup(srv.Close)
	c := New(srv.URL, "tok")

	t.Run("forwards method, path, query, body and auth", func(t *testing.T) {
		q := url.Values{"a": {"1"}, "b": {"x y"}}
		resp, err := c.Raw(context.Background(), "post", "/project/v1/projects", q, []byte("payload"))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 201 || string(resp.Body) != "payload" {
			t.Errorf("resp = %d %q", resp.StatusCode, resp.Body)
		}
		h := resp.Header
		if h.Get("X-Echo-Method") != "POST" || h.Get("X-Echo-Path") != "/project/v1/projects" || h.Get("X-Echo-Query") != q.Encode() {
			t.Errorf("echo headers = %v", h)
		}
		if h.Get("X-Echo-Auth") != "dooray-api tok" {
			t.Errorf("auth = %q", h.Get("X-Echo-Auth"))
		}
	})

	t.Run("DELETE is refused without a request", func(t *testing.T) {
		before := hits.Load()
		for _, m := range []string{"DELETE", "delete", " Delete "} {
			if _, err := c.Raw(context.Background(), m, "/project/v1/projects", nil, nil); !errors.Is(err, ErrDeleteNotSupported) {
				t.Errorf("%q: err = %v", m, err)
			}
		}
		if hits.Load() != before {
			t.Error("request was sent")
		}
	})

	t.Run("bad paths are refused without a request", func(t *testing.T) {
		before := hits.Load()
		for _, p := range []string{"", "api/x", "https://evil.example/x", "//evil.example/x", "///evil.example/x", `/\evil.example`, "/x?u=http://evil"} {
			if _, err := c.Raw(context.Background(), "GET", p, nil, nil); err == nil {
				t.Errorf("path %q accepted", p)
			}
		}
		if hits.Load() != before {
			t.Error("request was sent")
		}
	})

	t.Run("4xx is an APIError", func(t *testing.T) {
		resp, err := c.Raw(context.Background(), "GET", "/fail", nil, nil)
		var ae *APIError
		if !errors.As(err, &ae) || ae.StatusCode != 404 || ae.ResultMessage != "nf" || resp != nil {
			t.Fatalf("resp=%v err=%v", resp, err)
		}
	})
}
