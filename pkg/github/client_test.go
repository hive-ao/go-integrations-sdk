// @author Seok Kyun. Choi.
// @since 2026-10-10
package github

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClientWithBaseURL(t *testing.T) {
	var gotPath, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotAuth = r.URL.Path, r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"login":"u"}`))
	}))
	defer srv.Close()

	c, err := NewClientWithBaseURL("tok", 5, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Users.Get(t.Context(), "u"); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/api/v3/users/u" || gotAuth != "Bearer tok" {
		t.Fatalf("path=%q auth=%q", gotPath, gotAuth)
	}
}

func TestNewClientDefaultsToGitHubCom(t *testing.T) {
	for name, build := range map[string]func() (string, error){
		"NewClient": func() (string, error) {
			c, err := NewClient("tok", 5)
			return c.BaseURL.String(), err
		},
		"emptyBaseURL": func() (string, error) {
			c, err := NewClientWithBaseURL("tok", 5, "")
			return c.BaseURL.String(), err
		},
	} {
		got, err := build()
		if err != nil || got != "https://api.github.com/" {
			t.Errorf("%s: got %q err %v", name, got, err)
		}
	}
}

func TestNewClientEmptyToken(t *testing.T) {
	if _, err := NewClientWithBaseURL("", 5, ""); err == nil {
		t.Fatal("expected error")
	}
}
