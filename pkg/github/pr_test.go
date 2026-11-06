// @author Seok Kyun. Choi.
// @since 2026-11-06
package github

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ffServer serves GET pulls/7 with the given PR fields and records PATCH ref calls.
func ffServer(t *testing.T, state string, merged bool, patchStatus int, patchBody string) (*httptest.Server, *[]string) {
	t.Helper()
	var patches []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3/repos/o/r/pulls/7":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"number": 7, "state": state, "merged": merged,
				"head": map[string]any{"sha": "headsha", "ref": "feat"},
				"base": map[string]any{"ref": "develop"},
			})
		case r.Method == http.MethodPatch && r.URL.Path == "/api/v3/repos/o/r/git/refs/heads/develop":
			b, _ := io.ReadAll(r.Body)
			patches = append(patches, string(b))
			w.WriteHeader(patchStatus)
			_, _ = w.Write([]byte(patchBody))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &patches
}

func TestFastForwardPullRequest(t *testing.T) {
	srv, patches := ffServer(t, "open", false, 200, `{"ref":"refs/heads/develop","object":{"sha":"headsha"}}`)
	c, _ := NewClientWithBaseURL("tok", 5, srv.URL)
	ref, err := FastForwardPullRequest(t.Context(), c, "o", "r", 7, "headsha")
	if err != nil {
		t.Fatal(err)
	}
	if ref.GetObject().GetSHA() != "headsha" {
		t.Fatalf("ref = %+v", ref)
	}
	if len(*patches) != 1 || !strings.Contains((*patches)[0], `"sha":"headsha"`) || !strings.Contains((*patches)[0], `"force":false`) {
		t.Fatalf("patch body = %v", *patches)
	}
}

func TestFastForwardPullRequest_NotOpen(t *testing.T) {
	for name, tc := range map[string]struct {
		state  string
		merged bool
	}{"closed": {"closed", false}, "merged": {"closed", true}} {
		t.Run(name, func(t *testing.T) {
			srv, patches := ffServer(t, tc.state, tc.merged, 200, `{}`)
			c, _ := NewClientWithBaseURL("tok", 5, srv.URL)
			_, err := FastForwardPullRequest(t.Context(), c, "o", "r", 7, "")
			if !errors.Is(err, ErrPullRequestNotOpen) || len(*patches) != 0 {
				t.Fatalf("err = %v, patches = %v", err, *patches)
			}
		})
	}
}

func TestFastForwardPullRequest_HeadSHAMismatch(t *testing.T) {
	srv, patches := ffServer(t, "open", false, 200, `{}`)
	c, _ := NewClientWithBaseURL("tok", 5, srv.URL)
	_, err := FastForwardPullRequest(t.Context(), c, "o", "r", 7, "other")
	if !errors.Is(err, ErrHeadSHAMismatch) || len(*patches) != 0 {
		t.Fatalf("err = %v, patches = %v", err, *patches)
	}
}

func TestFastForwardPullRequest_NotFastForward(t *testing.T) {
	srv, _ := ffServer(t, "open", false, 422, `{"message":"Update is not a fast forward"}`)
	c, _ := NewClientWithBaseURL("tok", 5, srv.URL)
	_, err := FastForwardPullRequest(t.Context(), c, "o", "r", 7, "")
	if !errors.Is(err, ErrNotFastForward) || !strings.Contains(err.Error(), "리베이스") {
		t.Fatalf("err = %v", err)
	}
}

func TestFastForwardPullRequest_OtherErrorsKeepGitHubMessage(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		msg    string
	}{
		"protected": {422, "Cannot update this protected ref."},
		"forbidden": {403, "Resource not accessible by integration"},
	} {
		t.Run(name, func(t *testing.T) {
			srv, _ := ffServer(t, "open", false, tc.status, `{"message":"`+tc.msg+`"}`)
			c, _ := NewClientWithBaseURL("tok", 5, srv.URL)
			_, err := FastForwardPullRequest(t.Context(), c, "o", "r", 7, "")
			if err == nil || errors.Is(err, ErrNotFastForward) || !strings.Contains(err.Error(), tc.msg) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}
