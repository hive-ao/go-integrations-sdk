// @author Seok Kyun. Choi.
// @since 2026-11-05
package dooray

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func readBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("body %q: %v", raw, err)
	}
	return m
}

func TestCreateWikiPageReferrers(t *testing.T) {
	t.Parallel()

	var got map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/wiki/v1/wikis/w1/pages" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		got = readBody(t, r)
		_, _ = w.Write([]byte(`{"result":{"id":"p1"}}`))
	}))
	defer server.Close()

	id, err := New(server.URL, "t").CreateWikiPage("w1", "parent", "s", "b", "m1", "m2")
	if err != nil || id != "p1" {
		t.Fatalf("id = %q, err = %v", id, err)
	}
	want := []any{
		map[string]any{"type": "member", "member": map[string]any{"organizationMemberId": "m1"}},
		map[string]any{"type": "member", "member": map[string]any{"organizationMemberId": "m2"}},
	}
	if !reflect.DeepEqual(got["referrers"], want) {
		t.Fatalf("referrers = %#v", got["referrers"])
	}
}

func TestCreateWikiPageWithoutReferrers(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := readBody(t, r)["referrers"]; ok {
			t.Fatal("referrers key must be absent")
		}
		_, _ = w.Write([]byte(`{"result":{"id":"p1"}}`))
	}))
	defer server.Close()

	if _, err := New(server.URL, "t").CreateWikiPage("w1", "parent", "s", "b"); err != nil {
		t.Fatal(err)
	}
}

func TestSetWikiPageReferrers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ids  []string
		want []any
	}{
		{"one", []string{"m1"}, []any{map[string]any{"type": "member", "member": map[string]any{"organizationMemberId": "m1"}}}},
		{"empty", []string{}, []any{}},
		{"nil", nil, []any{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPut || r.URL.Path != "/wiki/v1/wikis/w1/pages/p1/referrers" {
					t.Fatalf("request = %s %s", r.Method, r.URL.Path)
				}
				got = readBody(t, r)
				_, _ = w.Write([]byte(`{}`))
			}))
			defer server.Close()

			if err := New(server.URL, "t").SetWikiPageReferrers("w1", "p1", tt.ids); err != nil {
				t.Fatal(err)
			}
			refs, ok := got["referrers"]
			if !ok || refs == nil || !reflect.DeepEqual(refs, tt.want) {
				t.Fatalf("referrers = %#v (present=%v)", refs, ok)
			}
		})
	}
}

func TestUpdateWikiPageOmitsReferrers(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/wiki/v1/wikis/w1/pages/p1" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		if _, ok := readBody(t, r)["referrers"]; ok {
			t.Fatal("referrers key must be absent")
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	if err := New(server.URL, "t").UpdateWikiPage("w1", "p1", "s", "b"); err != nil {
		t.Fatal(err)
	}
}

func TestGetWikiPageReferrers(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/wiki/v1/pages/p1" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"result":{"id":"p1","wikiId":"w1","subject":"s","body":{"content":"b"},"referrers":[{"type":"member","member":{"organizationMemberId":"m1"}},{"type":"member","member":{"organizationMemberId":"m2"}}]}}`))
	}))
	defer server.Close()

	d, err := New(server.URL, "t").GetWikiPage("p1")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d.Referrers, []string{"m1", "m2"}) || d.Body != "b" {
		t.Fatalf("detail = %#v", d)
	}
}
