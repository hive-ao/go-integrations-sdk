// @author Seok Kyun. Choi.
// @since 2026-10-20
package github

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestArchiveRepo(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotMethod, gotPath, gotBody = r.Method, r.URL.Path, string(body)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"full_name": "o/r", "archived": true})
	}))
	defer srv.Close()

	c, err := NewClientWithBaseURL("tok", 5, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	r, err := ArchiveRepo(t.Context(), c, "o", "r")
	if err != nil {
		t.Fatalf("ArchiveRepo: %v", err)
	}
	if gotMethod != http.MethodPatch || gotPath != "/api/v3/repos/o/r" {
		t.Fatalf("unexpected request %s %s", gotMethod, gotPath)
	}
	if gotBody != `{"archived":true}`+"\n" && gotBody != `{"archived":true}` {
		t.Fatalf("body = %q, want only archived flag", gotBody)
	}
	if !r.GetArchived() {
		t.Fatalf("expected archived repo, got %+v", r)
	}
}

func TestArchiveRepo_ErrorWrapsContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"Forbidden"}`))
	}))
	defer srv.Close()

	c, _ := NewClientWithBaseURL("tok", 5, srv.URL)
	if _, err := ArchiveRepo(t.Context(), c, "o", "r"); err == nil || !strings.Contains(err.Error(), "아카이브할 수 없습니다 (o/r)") {
		t.Fatalf("error = %v", err)
	}
}
