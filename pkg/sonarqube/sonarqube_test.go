// @author Seok Kyun. Choi.
// @since 2026-10-09
package sonarqube

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newTestClient serves handler and builds a client of the given type.
func newTestClient(t *testing.T, typ Type, org string, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := New(Options{URL: srv.URL, Token: "tok", Type: typ, Organization: org})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNewAndDetectType(t *testing.T) {
	for url, want := range map[string]Type{
		"http://localhost:9000":     TypeServer,
		"https://sonarcloud.io":     TypeCloud,
		"https://sonarqube.us/":     TypeCloud,
		"https://sonar.example.com": TypeServer,
	} {
		if got := DetectType(url); got != want {
			t.Errorf("DetectType(%q) = %s, want %s", url, got, want)
		}
	}
	if _, err := New(Options{URL: "https://sonarcloud.io"}); !errors.Is(err, ErrOrganizationRequired) {
		t.Errorf("cloud without org: %v", err)
	}
	if _, err := New(Options{URL: "http://x", Type: TypeCloud}); !errors.Is(err, ErrOrganizationRequired) {
		t.Errorf("explicit cloud without org: %v", err)
	}
	if _, err := New(Options{URL: "http://x", Type: "bogus"}); err == nil {
		t.Error("unknown type accepted")
	}
	if _, err := New(Options{}); err == nil {
		t.Error("empty URL accepted")
	}
	c, err := New(Options{URL: "https://sonarcloud.io", Organization: "acme"})
	if err != nil || c.Type() != TypeCloud {
		t.Errorf("cloud detect: %v %v", c, err)
	}
}

func TestOrganizationOnlyOnCloud(t *testing.T) {
	var gotOrg []string
	h := func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("auth header = %q", r.Header.Get("Authorization"))
		}
		gotOrg = append(gotOrg, r.URL.Query().Get("organization"))
		w.Write([]byte(`{"paging":{"total":1},"components":[{"key":"p","name":"P"}],"issues":[],"rule":{"key":"r"}}`))
	}
	server := newTestClient(t, TypeServer, "ignored", h)
	cloud := newTestClient(t, TypeCloud, "acme", h)
	ctx := context.Background()
	for _, c := range []*Client{server, cloud} {
		if _, err := c.ListProjects(ctx, ProjectsOptions{}); err != nil {
			t.Fatal(err)
		}
		if _, err := c.ListIssues(ctx, IssuesOptions{Project: "p"}); err != nil {
			t.Fatal(err)
		}
		if _, err := c.GetRule(ctx, "go:S1"); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"", "", "", "acme", "acme", "acme"}
	for i, w := range want {
		if gotOrg[i] != w {
			t.Errorf("call %d organization = %q, want %q", i, gotOrg[i], w)
		}
	}
}

func TestListProjectsPaging(t *testing.T) {
	c := newTestClient(t, TypeServer, "", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/api/components/search" || q.Get("qualifiers") != "TRK" || q.Get("q") != "foo" || q.Get("ps") != "2" {
			t.Errorf("request %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		w.Write([]byte(`{"paging":{"total":5},"components":[{"key":"a","name":"A"},{"key":"b","name":"B"}]}`))
	})
	got, err := c.ListProjects(context.Background(), ProjectsOptions{Query: "foo", Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1].Key != "b" {
		t.Errorf("got %+v", got)
	}
}

func TestCollectPages(t *testing.T) {
	var pages []int
	err := collectPages(5, 2, func(page, size int) (int, int, error) {
		pages = append(pages, page)
		if size != 2 {
			t.Errorf("size %d", size)
		}
		return 2, 10, nil
	})
	if err != nil || len(pages) != 3 {
		t.Errorf("pages %v err %v", pages, err)
	}
}

func TestQualityGate(t *testing.T) {
	c := newTestClient(t, TypeServer, "", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("projectKey") != "p" || q.Get("pullRequest") != "7" || q.Get("branch") != "" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		w.Write([]byte(`{"projectStatus":{"status":"ERROR","conditions":[
			{"status":"OK","metricKey":"new_bugs","comparator":"GT","errorThreshold":"0","actualValue":"0"},
			{"status":"ERROR","metricKey":"new_coverage","comparator":"LT","errorThreshold":"80","actualValue":"61.5"}]}}`))
	})
	got, err := c.GetQualityGateStatus(context.Background(), "p", Scope{PullRequest: "7"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "ERROR" || len(got.Failed) != 1 || got.Failed[0].Metric != "new_coverage" || got.Failed[0].ActualValue != "61.5" {
		t.Errorf("got %+v", got)
	}
}

func TestIssuesSeverityNormalizationAndParams(t *testing.T) {
	c := newTestClient(t, TypeServer, "", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("componentKeys") != "p" || q.Get("inNewCodePeriod") != "true" || q.Get("resolved") != "false" ||
			q.Get("impactSeverities") != "HIGH" || q.Get("severities") != "BLOCKER" || q.Get("types") != "BUG" ||
			q.Get("files") != "src/a.go" || q.Get("branch") != "dev" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		w.Write([]byte(`{"paging":{"total":3},"issues":[
			{"key":"1","rule":"r1","severity":"MINOR","type":"BUG","message":"m","component":"p:src/a.go","textRange":{"startLine":4,"endLine":5},
			 "impacts":[{"softwareQuality":"RELIABILITY","severity":"HIGH"},{"softwareQuality":"MAINTAINABILITY","severity":"LOW"}]},
			{"key":"2","rule":"r2","severity":"CRITICAL","type":"CODE_SMELL","message":"m2","component":"p:src/a.go","line":9}]}`))
	})
	got, err := c.ListIssues(context.Background(), IssuesOptions{
		Project: "p", Scope: Scope{Branch: "dev"}, NewCode: true,
		Severities: []string{"high", "BLOCKER"}, Types: []string{"bug"}, File: "src/a.go", Limit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Issues) != 2 || got.Total != 3 || !got.Truncated {
		t.Fatalf("got %+v", got)
	}
	if got.Issues[0].Severity != "HIGH" || got.Issues[0].Line != 4 {
		t.Errorf("impacts should win: %+v", got.Issues[0])
	}
	if got.Issues[1].Severity != "CRITICAL" || got.Issues[1].Line != 9 {
		t.Errorf("legacy fallback: %+v", got.Issues[1])
	}
}

func TestMeasuresNormalizePeriod(t *testing.T) {
	c := newTestClient(t, TypeServer, "", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("metricKeys"); got != strings.Join(DefaultMetrics, ",") {
			t.Errorf("metricKeys %q", got)
		}
		w.Write([]byte(`{"component":{"key":"p","name":"P","measures":[
			{"metric":"coverage","value":"71.2"},
			{"metric":"new_coverage","period":{"value":"55.0"}},
			{"metric":"new_uncovered_lines","periods":[{"value":"12"}]}]}}`))
	})
	got, err := c.GetMeasures(context.Background(), "p", Scope{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"coverage": "71.2", "new_coverage": "55.0", "new_uncovered_lines": "12"}
	for _, m := range got.Measures {
		if want[m.Metric] != m.Value {
			t.Errorf("%s = %q, want %q", m.Metric, m.Value, want[m.Metric])
		}
	}
}

func TestCoverageFiles(t *testing.T) {
	c := newTestClient(t, TypeServer, "", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("qualifiers") != "FIL" || q.Get("metricSort") != "new_uncovered_lines" || q.Get("metricKeys") != "new_uncovered_lines,new_lines_to_cover,new_coverage" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		w.Write([]byte(`{"paging":{"total":3},"components":[
			{"key":"p:a.go","path":"a.go","measures":[{"metric":"new_uncovered_lines","period":{"value":"3"}},{"metric":"new_lines_to_cover","period":{"value":"10"}},{"metric":"new_coverage","period":{"value":"70.0"}}]},
			{"key":"p:b.go","path":"b.go","measures":[{"metric":"new_uncovered_lines","period":{"value":"9"}}]},
			{"key":"p:c.go","path":"c.go","measures":[{"metric":"new_uncovered_lines","period":{"value":"0"}}]}]}`))
	})
	got, err := c.ListCoverageFiles(context.Background(), CoverageFilesOptions{Project: "p", NewCode: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Path != "b.go" || got[1].UncoveredLines != 3 || got[1].LinesToCover != 10 || got[1].Coverage != 70 {
		t.Errorf("got %+v", got)
	}
}

func TestUncoveredLines(t *testing.T) {
	c := newTestClient(t, TypeServer, "", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("key") != "p:a.go" || q.Get("from") != "2" || q.Get("to") != "6" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		w.Write([]byte(`{"sources":[
			{"line":2,"code":"x"},
			{"line":3,"lineHits":4,"isNew":true},
			{"line":4,"lineHits":0,"isNew":true},
			{"line":5,"lineHits":0,"isNew":false}]}`))
	})
	got, err := c.UncoveredLines(context.Background(), "p:a.go", LinesOptions{From: 2, To: 6})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != (UncoveredLine{4, true}) || got[1] != (UncoveredLine{5, false}) {
		t.Errorf("got %+v", got)
	}
}

func TestGetRule(t *testing.T) {
	c := newTestClient(t, TypeCloud, "acme", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "go:S1" || r.URL.Query().Get("organization") != "acme" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		w.Write([]byte(`{"rule":{"key":"go:S1","name":"N","severity":"MAJOR","type":"BUG","langName":"Go",
			"impacts":[{"softwareQuality":"RELIABILITY","severity":"HIGH"}],
			"descriptionSections":[
			 {"key":"root_cause","content":"<p>Why &amp; how</p><ul><li>one</li><li>two</li></ul>"},
			 {"key":"how_to_fix","content":"<p>Do <code>x</code></p>"}]}}`))
	})
	got, err := c.GetRule(context.Background(), "go:S1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Severity != "HIGH" || got.Language != "Go" || got.Description != "Why & how\n\n- one\n- two" || got.HowToFix != "Do x" {
		t.Errorf("got %+v", got)
	}
}

func TestGetRuleHTMLDescFallback(t *testing.T) {
	c := newTestClient(t, TypeServer, "", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"rule":{"key":"k","severity":"MINOR","htmlDesc":"<p>old</p>"}}`))
	})
	got, err := c.GetRule(context.Background(), "k")
	if err != nil || got.Description != "old" || got.Severity != "MINOR" {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestAPIError(t *testing.T) {
	c := newTestClient(t, TypeServer, "", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"errors":[{"msg":"Insufficient privileges"}]}`))
	})
	_, err := c.ListProjects(context.Background(), ProjectsOptions{})
	var ae *APIError
	if !errors.As(err, &ae) || ae.StatusCode != 401 || ae.Message != "Insufficient privileges" || !ae.IsAuth() {
		t.Errorf("err = %v", err)
	}
}
