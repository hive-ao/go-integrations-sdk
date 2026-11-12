// @author Seok Kyun. Choi.
// @since 2026-11-12
package ga4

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
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/v1beta/fail":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"code":403,"message":"nope","status":"PERMISSION_DENIED"}}`))
			return
		}
		b, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Seen-Method", r.Method)
		w.Header().Set("X-Seen-Query", r.URL.RawQuery)
		w.Header().Set("X-Seen-CT", r.Header.Get("Content-Type"))
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write(append([]byte(r.URL.Path+"|"), b...))
	})

	t.Run("passes method, path, query and body through", func(t *testing.T) {
		resp, err := c.Raw(context.Background(), DataAPI, "post", "/v1beta/x?a=1", url.Values{"b": {"2"}}, []byte(`{"k":1}`))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 201 || string(resp.Body) != `/v1beta/x|{"k":1}` {
			t.Fatalf("resp = %d %q", resp.StatusCode, resp.Body)
		}
		if resp.Header.Get("X-Seen-Method") != "POST" || resp.Header.Get("X-Seen-Query") != "a=1&b=2" || resp.Header.Get("X-Seen-CT") != "application/json" {
			t.Fatalf("header = %v", resp.Header)
		}
	})

	t.Run("sends credentials of the client", func(t *testing.T) {
		before := hits.Load()
		if _, err := c.Raw(context.Background(), DataAPI, "GET", "/v1beta/x", nil, nil); err != nil {
			t.Fatal(err)
		}
		if hits.Load() != before+1 {
			t.Fatal("request not sent")
		}
	})

	t.Run("delete is refused without a request", func(t *testing.T) {
		before := hits.Load()
		_, err := c.Raw(context.Background(), DataAPI, " Delete ", "/v1beta/x", nil, nil)
		if !errors.Is(err, ErrDeleteNotSupported) || hits.Load() != before {
			t.Fatalf("err = %v, hits changed = %v", err, hits.Load() != before)
		}
	})

	t.Run("bad paths are refused without a request", func(t *testing.T) {
		before := hits.Load()
		for _, p := range []string{"v1beta/x", "", "https://evil.example/x", "//evil.example/x", "///evil.example/x", `/\evil.example`, "/x?u=http://evil.example"} {
			if _, err := c.Raw(context.Background(), DataAPI, "GET", p, nil, nil); err == nil {
				t.Errorf("path %q accepted", p)
			}
		}
		if hits.Load() != before {
			t.Fatal("a request was sent")
		}
	})

	t.Run("4xx is APIError", func(t *testing.T) {
		_, err := c.Raw(context.Background(), DataAPI, "GET", "/v1beta/fail", nil, nil)
		var ae *APIError
		if !errors.As(err, &ae) || ae.StatusCode != 403 || ae.Message != "nope" {
			t.Fatalf("err = %#v", err)
		}
	})

	t.Run("analytics api is reachable", func(t *testing.T) {
		resp, err := c.Raw(context.Background(), AdminAPI, "GET", "/v1beta/accountSummaries", nil, nil)
		if err != nil || string(resp.Body) != "/v1beta/accountSummaries|" {
			t.Fatalf("resp = %v, err = %v", resp, err)
		}
	})

	t.Run("unknown api", func(t *testing.T) {
		if _, err := c.Raw(context.Background(), API(9), "GET", "/x", nil, nil); err == nil {
			t.Fatal("expected error")
		}
	})
}
