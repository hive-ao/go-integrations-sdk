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

// newTestClient returns a gitlab.Client pointed at server.
func newTestClient(t *testing.T, server *httptest.Server) *gitlab.Client {
	t.Helper()
	client, err := gitlab.NewClient("test-token", gitlab.WithBaseURL(server.URL))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	return client
}

func TestApplyProtectedBranches_ConvergeUpdatesDifferingBranch(t *testing.T) {
	var unprotected, protected bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/1/protected_branches/main":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(gitlab.ProtectedBranch{
				Name:              "main",
				PushAccessLevels:  []*gitlab.BranchAccessDescription{{AccessLevel: gitlab.MaintainerPermissions}},
				MergeAccessLevels: []*gitlab.BranchAccessDescription{{AccessLevel: gitlab.DeveloperPermissions}},
			})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v4/projects/1/protected_branches/main":
			unprotected = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v4/projects/1/protected_branches":
			protected = true
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(gitlab.ProtectedBranch{Name: "main"})
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client := newTestClient(t, server)
	branches := []ProtectedBranchInput{{Name: "main", Push: "developer", Merge: "developer"}}
	if err := ApplyProtectedBranches(client, 1, branches, ApplyModeConverge); err != nil {
		t.Fatalf("ApplyProtectedBranches: %v", err)
	}
	if !unprotected || !protected {
		t.Fatalf("expected differing branch to be unprotected and re-protected, got unprotected=%v protected=%v", unprotected, protected)
	}
}

func TestApplyProtectedBranches_SkipExistingLeavesDifferingBranchUntouched(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/1/protected_branches/main":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(gitlab.ProtectedBranch{
				Name:              "main",
				PushAccessLevels:  []*gitlab.BranchAccessDescription{{AccessLevel: gitlab.MaintainerPermissions}},
				MergeAccessLevels: []*gitlab.BranchAccessDescription{{AccessLevel: gitlab.DeveloperPermissions}},
			})
		default:
			t.Fatalf("unexpected request %s %s — skip mode must not unprotect/protect", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client := newTestClient(t, server)
	branches := []ProtectedBranchInput{{Name: "main", Push: "developer", Merge: "developer"}}
	if err := ApplyProtectedBranches(client, 1, branches, ApplyModeSkipExisting); err != nil {
		t.Fatalf("ApplyProtectedBranches: %v", err)
	}
}

func TestApplyProtectedBranches_SkipExistingStillProtectsMissingBranch(t *testing.T) {
	var protected bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/1/protected_branches/develop":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v4/projects/1/protected_branches":
			protected = true
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(gitlab.ProtectedBranch{Name: "develop"})
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client := newTestClient(t, server)
	branches := []ProtectedBranchInput{{Name: "develop", Push: "developer", Merge: "developer"}}
	if err := ApplyProtectedBranches(client, 1, branches, ApplyModeSkipExisting); err != nil {
		t.Fatalf("ApplyProtectedBranches: %v", err)
	}
	if !protected {
		t.Fatal("expected branch with no existing protection to be protected even in skip mode")
	}
}

func TestApplyProtectedBranches_ConvergeSkipsMatchingBranch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/1/protected_branches/main":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(gitlab.ProtectedBranch{
				Name:              "main",
				PushAccessLevels:  []*gitlab.BranchAccessDescription{{AccessLevel: gitlab.DeveloperPermissions}},
				MergeAccessLevels: []*gitlab.BranchAccessDescription{{AccessLevel: gitlab.DeveloperPermissions}},
				AllowForcePush:    false,
			})
		default:
			t.Fatalf("unexpected request %s %s — matching branch must not be touched", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client := newTestClient(t, server)
	branches := []ProtectedBranchInput{{Name: "main", Push: "developer", Merge: "developer"}}
	if err := ApplyProtectedBranches(client, 1, branches, ApplyModeConverge); err != nil {
		t.Fatalf("ApplyProtectedBranches: %v", err)
	}
}
