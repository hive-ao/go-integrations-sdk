// @author Seok Kyun. Choi.
// @since 2026-08-11
package gitlab

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xanzy/go-gitlab"
)

func TestApplyWebhooks_SkipExistingLeavesMatchingURLUntouched(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/1/hooks":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode([]*gitlab.ProjectHook{{ID: 10, URL: "https://example.com/hook"}})
		default:
			t.Fatalf("unexpected request %s %s — skip mode must not add/edit", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client := newTestClient(t, server)
	hooks := []WebhookInput{{URL: "https://example.com/hook", Events: WebhookEventsInput{Push: true}}}
	if err := ApplyWebhooks(client, 1, hooks, ApplyModeSkipExisting); err != nil {
		t.Fatalf("ApplyWebhooks: %v", err)
	}
}

func TestApplyWebhooks_ConvergeUpdatesMatchingURL(t *testing.T) {
	var edited bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/1/hooks":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode([]*gitlab.ProjectHook{{ID: 10, URL: "https://example.com/hook", PushEvents: false}})
		case r.Method == http.MethodPut && r.URL.Path == "/api/v4/projects/1/hooks/10":
			edited = true
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(gitlab.ProjectHook{ID: 10, URL: "https://example.com/hook", PushEvents: true})
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client := newTestClient(t, server)
	hooks := []WebhookInput{{URL: "https://example.com/hook", Events: WebhookEventsInput{Push: true}}}
	if err := ApplyWebhooks(client, 1, hooks, ApplyModeConverge); err != nil {
		t.Fatalf("ApplyWebhooks: %v", err)
	}
	if !edited {
		t.Fatal("expected matching-URL webhook to be updated in converge mode")
	}
}

func TestApplyWebhooks_AlwaysCreatesMissingURL(t *testing.T) {
	for _, mode := range []ApplyMode{ApplyModeSkipExisting, ApplyModeConverge} {
		var added bool
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/1/hooks":
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode([]*gitlab.ProjectHook{})
			case r.Method == http.MethodPost && r.URL.Path == "/api/v4/projects/1/hooks":
				added = true
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(gitlab.ProjectHook{ID: 11, URL: "https://example.com/new"})
			default:
				t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
			}
		}))

		client := newTestClient(t, server)
		hooks := []WebhookInput{{URL: "https://example.com/new", Events: WebhookEventsInput{Push: true}}}
		if err := ApplyWebhooks(client, 1, hooks, mode); err != nil {
			server.Close()
			t.Fatalf("ApplyWebhooks mode=%v: %v", mode, err)
		}
		server.Close()
		if !added {
			t.Fatalf("expected missing-URL webhook to be created regardless of mode=%v", mode)
		}
	}
}
