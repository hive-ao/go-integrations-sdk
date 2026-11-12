// @author Seok Kyun. Choi.
// @since 2026-11-12
package slack

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
)

func TestCall(t *testing.T) {
	t.Parallel()

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/api/auth.test":
			_ = r.ParseForm()
			if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer xoxb-test" || r.Form.Get("a") != "1" {
				t.Errorf("request = %s %v %v", r.Method, r.Header, r.Form)
			}
			_, _ = w.Write([]byte(`{"ok":true,"user":"bot"}`))
		case "/api/fail.slack":
			_, _ = w.Write([]byte(`{"ok":false,"error":"channel_not_found"}`))
		case "/api/fail.status":
			w.WriteHeader(http.StatusBadGateway)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	c := &Client{token: "xoxb-test", hc: srv.Client(), apiURL: srv.URL + "/api/"}
	ctx := context.Background()

	t.Run("returns response json unmodified", func(t *testing.T) {
		raw, err := c.Call(ctx, "auth.test", url.Values{"a": {"1"}})
		if err != nil || string(raw) != `{"ok":true,"user":"bot"}` {
			t.Fatalf("raw = %s, err = %v", raw, err)
		}
	})

	t.Run("ok false is APIError", func(t *testing.T) {
		_, err := c.Call(ctx, "fail.slack", nil)
		var ae *APIError
		if !errors.As(err, &ae) || ae.Op != "fail.slack" || ae.Err.Error() != "channel_not_found" {
			t.Fatalf("err = %#v", err)
		}
	})

	t.Run("non-200 is APIError", func(t *testing.T) {
		_, err := c.Call(ctx, "fail.status", nil)
		var ae *APIError
		if !errors.As(err, &ae) {
			t.Fatalf("err = %#v", err)
		}
	})

	t.Run("delete methods are refused without a request", func(t *testing.T) {
		before := hits.Load()
		for _, m := range []string{"chat.delete", "files.delete", "chat.deleteScheduledMessage", "Chat.Delete"} {
			if _, err := c.Call(ctx, m, nil); !errors.Is(err, ErrDeleteNotSupported) {
				t.Errorf("%s: err = %v", m, err)
			}
		}
		if hits.Load() != before {
			t.Fatal("a request was sent")
		}
	})

	t.Run("bad method names are refused without a request", func(t *testing.T) {
		before := hits.Load()
		for _, m := range []string{"", "/auth.test", "https://evil.example/x", "auth.test?x=1", "../auth.test", `a\b`, "a b"} {
			if _, err := c.Call(ctx, m, nil); err == nil {
				t.Errorf("method %q accepted", m)
			}
		}
		if hits.Load() != before {
			t.Fatal("a request was sent")
		}
	})
}
