// @author Seok Kyun. Choi.
// @since 2026-10-09
package cloudflare

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const zoneID = "0123456789abcdef0123456789abcdef"

// newTestClient serves handler under the /client/v4/ base path the real API uses.
func newTestClient(t *testing.T, accountID string, handler http.HandlerFunc) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle("/client/v4/", http.StripPrefix("/client/v4", handler))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := New(Options{APIToken: "tok", AccountID: accountID, BaseURL: srv.URL + "/client/v4/"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func ok(w http.ResponseWriter, result string, totalPages int) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"success":true,"errors":[],"result":` + result + `,"result_info":{"page":1,"total_pages":` + itoa(totalPages) + `}}`))
}

func itoa(i int) string { return string(rune('0' + i)) }

func TestNewRequiresToken(t *testing.T) {
	if _, err := New(Options{}); err == nil {
		t.Error("empty token accepted")
	}
}

func TestListZones(t *testing.T) {
	c := newTestClient(t, "acct1", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/zones" || q.Get("name") != "example.com" || q.Get("account.id") != "acct1" || q.Get("per_page") != "5" {
			t.Errorf("request %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("auth %q", r.Header.Get("Authorization"))
		}
		ok(w, `[{"id":"`+zoneID+`","name":"example.com","status":"active","paused":false,"type":"full","name_servers":["a.ns","b.ns"],"modified_on":"2026-01-01","plan":{"name":"Free"}}]`, 1)
	})
	got, err := c.ListZones(context.Background(), ZonesOptions{Name: "example.com", Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Plan != "Free" || got[0].NameServers[1] != "b.ns" || got[0].Status != "active" {
		t.Errorf("got %+v", got)
	}
}

func TestGetZoneByNameAndID(t *testing.T) {
	var paths []string
	c := newTestClient(t, "", func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.URL.Path == "/zones" {
			if r.URL.Query().Get("name") != "example.com" {
				t.Errorf("query %s", r.URL.RawQuery)
			}
			ok(w, `[]`, 1)
			return
		}
		ok(w, `{"id":"`+zoneID+`","name":"example.com","status":"pending","plan":{"name":"Pro"}}`, 1)
	})
	if z, err := c.GetZone(context.Background(), zoneID); err != nil || z.Plan != "Pro" {
		t.Errorf("by id: %+v %v", z, err)
	}
	if _, err := c.GetZone(context.Background(), "Example.com"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("by name: %v", err)
	}
	if paths[0] != "/zones/"+zoneID || paths[1] != "/zones" {
		t.Errorf("paths %v", paths)
	}
}

func TestQualifyName(t *testing.T) {
	for in, want := range map[string]string{
		"www": "www.example.com", "@": "example.com", "": "example.com", "example.com": "example.com",
		"a.b.example.com.": "a.b.example.com", "WWW": "www.example.com", "a.b": "a.b.example.com",
	} {
		if got := qualifyName(in, "example.com"); got != want {
			t.Errorf("qualifyName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestListDNSRecords(t *testing.T) {
	c := newTestClient(t, "", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/zones/"+zoneID+"/dns_records" {
			t.Errorf("path %s", r.URL.Path)
			return
		}
		q := r.URL.Query()
		if q.Get("type") != "A" || q.Get("name") != "www.example.com" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		ok(w, `[{"id":"r1","type":"A","name":"www.example.com","content":"1.2.3.4","ttl":1,"proxied":true,"modified_on":"x"}]`, 1)
	})
	zone := &Zone{ID: zoneID, Name: "example.com"}
	got, err := c.listRecords(context.Background(), zone, DNSRecordsOptions{Type: "a", Name: "www"})
	if err != nil || len(got) != 1 || !got[0].Proxied || got[0].Content != "1.2.3.4" {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestCreateDNSRecord(t *testing.T) {
	var posted map[string]any
	exists := false
	c := newTestClient(t, "", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/zones" && r.Method == "GET":
			ok(w, `[{"id":"`+zoneID+`","name":"example.com"}]`, 1)
		case r.URL.Path == "/zones/"+zoneID+"/dns_records" && r.Method == "GET":
			if exists {
				ok(w, `[{"id":"old","type":"CNAME","name":"app.example.com","content":"x"}]`, 1)
			} else {
				ok(w, `[]`, 1)
			}
		case r.URL.Path == "/zones/"+zoneID+"/dns_records" && r.Method == "POST":
			b, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(b, &posted); err != nil {
				t.Errorf("body %q: %v", b, err)
			}
			ok(w, `{"id":"new","type":"CNAME","name":"app.example.com","content":"target.example.net","ttl":1,"proxied":false}`, 1)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
	})
	got, err := c.CreateDNSRecord(context.Background(), "example.com", CreateDNSRecordInput{
		Type: "cname", Name: "app", Content: "target.example.net", Comment: "c",
	})
	if err != nil || got.ID != "new" {
		t.Fatalf("create: %+v %v", got, err)
	}
	if posted["type"] != "CNAME" || posted["name"] != "app.example.com" || posted["ttl"] != float64(1) ||
		posted["proxied"] != false || posted["content"] != "target.example.net" || posted["comment"] != "c" {
		t.Errorf("posted %+v", posted)
	}

	exists, posted = true, nil
	_, err = c.CreateDNSRecord(context.Background(), "example.com", CreateDNSRecordInput{Type: "CNAME", Name: "app", Content: "t"})
	if !errors.Is(err, ErrDNSRecordExists) || posted != nil {
		t.Errorf("duplicate: err=%v posted=%v", err, posted)
	}
	if _, err := c.CreateDNSRecord(context.Background(), "example.com", CreateDNSRecordInput{Type: "A"}); err == nil {
		t.Error("missing fields accepted")
	}
}

func TestWorkersAndPages(t *testing.T) {
	c := newTestClient(t, "acct1", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/accounts/acct1/workers/scripts":
			ok(w, `[{"id":"my-worker","created_on":"c","modified_on":"m"}]`, 1)
		case "/accounts/acct1/pages/projects":
			ok(w, `[{"name":"site","subdomain":"site.pages.dev","domains":["site.pages.dev"],"production_branch":"main","created_on":"c","latest_deployment":{"latest_stage":{"status":"success"}}},{"name":"empty"}]`, 1)
		case "/accounts/acct1/pages/projects/site/deployments":
			if r.URL.Query().Get("per_page") != "2" {
				t.Errorf("query %s", r.URL.RawQuery)
			}
			ok(w, `[{"id":"d1","environment":"production","url":"https://d1.site.pages.dev","created_on":"t","latest_stage":{"name":"deploy","status":"success"},"deployment_trigger":{"metadata":{"branch":"main","commit_hash":"abc","commit_message":"msg"}}}]`, 1)
		default:
			t.Errorf("unexpected %s", r.URL.Path)
		}
	})
	ctx := context.Background()
	ws, err := c.ListWorkers(ctx)
	if err != nil || len(ws) != 1 || ws[0].Name != "my-worker" || ws[0].ModifiedOn != "m" {
		t.Errorf("workers %+v %v", ws, err)
	}
	ps, err := c.ListPagesProjects(ctx)
	if err != nil || len(ps) != 2 || ps[0].LatestStatus != "success" || ps[1].LatestStatus != "" {
		t.Errorf("projects %+v %v", ps, err)
	}
	ds, err := c.ListPagesDeployments(ctx, "site", 2)
	if err != nil || len(ds) != 1 || ds[0].Status != "success" || ds[0].Branch != "main" || ds[0].CommitHash != "abc" {
		t.Errorf("deployments %+v %v", ds, err)
	}
}

func TestResolveAccount(t *testing.T) {
	n := 0
	c := newTestClient(t, "", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/accounts" {
			n++
			ok(w, `[{"id":"only"}]`, 1)
			return
		}
		if r.URL.Path != "/accounts/only/workers/scripts" {
			t.Errorf("path %s", r.URL.Path)
		}
		ok(w, `[]`, 1)
	})
	for i := 0; i < 2; i++ {
		if _, err := c.ListWorkers(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if n != 1 {
		t.Errorf("account lookups = %d, want cached 1", n)
	}

	multi := newTestClient(t, "", func(w http.ResponseWriter, r *http.Request) { ok(w, `[{"id":"a"},{"id":"b"}]`, 1) })
	if _, err := multi.ListWorkers(context.Background()); err == nil || !strings.Contains(err.Error(), "account ID is required") {
		t.Errorf("multi: %v", err)
	}
}

func TestAPIError(t *testing.T) {
	c := newTestClient(t, "", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		w.Write([]byte(`{"success":false,"errors":[{"code":10000,"message":"Authentication error"}],"result":null}`))
	})
	_, err := c.ListZones(context.Background(), ZonesOptions{})
	var ae *APIError
	if !errors.As(err, &ae) || ae.StatusCode != 403 || ae.Message != "Authentication error" || !ae.IsAuth() {
		t.Errorf("err = %v", err)
	}
}

func TestCollectPages(t *testing.T) {
	var pages []int
	err := collectPages(5, 2, func(page, size int) (int, int, error) {
		pages = append(pages, page)
		return 2, 10, nil
	})
	if err != nil || len(pages) != 3 {
		t.Errorf("pages %v err %v", pages, err)
	}
}
