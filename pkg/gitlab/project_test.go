// @author Seok Kyun. Choi.
// @since 2026-10-20
package gitlab

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xanzy/go-gitlab"
)

func TestArchiveProject(t *testing.T) {
	var gotMethod, gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.EscapedPath()
		_ = json.NewEncoder(w).Encode(gitlab.Project{ID: 7, PathWithNamespace: "frefins/abfi-account", Archived: true})
	}))
	defer server.Close()

	project, err := ArchiveProject(newTestClient(t, server), "frefins/abfi-account")
	if err != nil {
		t.Fatalf("ArchiveProject: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v4/projects/frefins%2Fabfi-account/archive" {
		t.Fatalf("unexpected request %s %s", gotMethod, gotPath)
	}
	if !project.Archived {
		t.Fatalf("expected archived project, got %+v", project)
	}
}

func TestUnarchiveProject(t *testing.T) {
	var gotMethod, gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.EscapedPath()
		_ = json.NewEncoder(w).Encode(gitlab.Project{ID: 7, PathWithNamespace: "frefins/abfi-account", Archived: false})
	}))
	defer server.Close()

	project, err := UnarchiveProject(newTestClient(t, server), "frefins/abfi-account")
	if err != nil {
		t.Fatalf("UnarchiveProject: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v4/projects/frefins%2Fabfi-account/unarchive" {
		t.Fatalf("unexpected request %s %s", gotMethod, gotPath)
	}
	if project.Archived {
		t.Fatalf("expected unarchived project, got %+v", project)
	}
}

func TestArchiveProject_ErrorWrapsContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"403 Forbidden"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server)
	if _, err := ArchiveProject(client, "g/p"); err == nil || !strings.Contains(err.Error(), "아카이브할 수 없습니다 (g/p)") {
		t.Fatalf("ArchiveProject error = %v", err)
	}
	if _, err := UnarchiveProject(client, "g/p"); err == nil || !strings.Contains(err.Error(), "해제할 수 없습니다 (g/p)") {
		t.Fatalf("UnarchiveProject error = %v", err)
	}
}
