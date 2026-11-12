// @author Seok Kyun. Choi.
// @since 2026-11-12
package sonarqube

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sync/atomic"
	"testing"
)

func TestRaw(t *testing.T) {
	t.Parallel()

	var hits atomic.Int32
	c := newTestClient(t, TypeServer, "", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/fail" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"msg":"nf"}]}`))
			return
		}
		b, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Echo-Method", r.Method)
		w.Header().Set("X-Echo-Query", r.URL.RawQuery)
		w.Header().Set("X-Echo-Auth", r.Header.Get("Authorization"))
		w.Header().Set("X-Echo-Path", r.URL.Path)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write(b)
	})

	t.Run("forwards method, path, query, body and auth", func(t *testing.T) {
		q := url.Values{"a": {"1"}, "b": {"x y"}}
		resp, err := c.Raw(context.Background(), "post", "/api/issues/do_transition", q, []byte("payload"))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 201 || string(resp.Body) != "payload" {
			t.Errorf("resp = %d %q", resp.StatusCode, resp.Body)
		}
		h := resp.Header
		if h.Get("X-Echo-Method") != "POST" || h.Get("X-Echo-Path") != "/api/issues/do_transition" || h.Get("X-Echo-Query") != q.Encode() {
			t.Errorf("echo headers = %v", h)
		}
		if h.Get("X-Echo-Auth") != "Bearer tok" {
			t.Errorf("auth = %q", h.Get("X-Echo-Auth"))
		}
	})

	t.Run("DELETE is refused without a request", func(t *testing.T) {
		before := hits.Load()
		for _, m := range []string{"DELETE", "delete", " Delete "} {
			if _, err := c.Raw(context.Background(), m, "/api/x", nil, nil); !errors.Is(err, ErrDeleteNotSupported) {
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
		if !errors.As(err, &ae) || ae.StatusCode != 404 || ae.Message != "nf" || resp != nil {
			t.Fatalf("resp=%v err=%v", resp, err)
		}
	})
}
