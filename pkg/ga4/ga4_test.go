// @author Seok Kyun. Choi.
// @since 2026-10-09
package ga4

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

// newTestClient serves handler for both Data and Admin APIs.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := NewClient(context.Background(), Options{HTTPClient: srv.Client(), Endpoint: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func body(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	b, _ := io.ReadAll(r.Body)
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("body %q: %v", b, err)
	}
	return m
}

func TestNormalizeProperty(t *testing.T) {
	for in, want := range map[string]string{"123": "properties/123", "properties/9": "properties/9", " 5 ": "properties/5"} {
		got, err := NormalizeProperty(in)
		if err != nil || got != want {
			t.Errorf("%q: got %q %v", in, got, err)
		}
	}
	if _, err := NormalizeProperty(""); err == nil {
		t.Error("empty must fail")
	}
}

func TestRunReport(t *testing.T) {
	var gotPath string
	var req map[string]any
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		req = body(t, r)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"dimensionHeaders":[{"name":"country"}],"metricHeaders":[{"name":"sessions","type":"TYPE_INTEGER"}],
		"rows":[{"dimensionValues":[{"value":"KR"}],"metricValues":[{"value":"10"}]}],"rowCount":250,
		"metadata":{"currencyCode":"KRW","timeZone":"Asia/Seoul"}}`)
	})
	rep, err := c.RunReport(context.Background(), "123", ReportOptions{
		Metrics: []string{"sessions"}, Dimensions: []string{"country"},
		Filters: []Filter{{"country", OpEquals, "KR"}, {"city", OpContains, "eo"}},
		OrderBy: []OrderBy{{"sessions", true}}, Limit: 5000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(gotPath, "/properties/123:runReport") {
		t.Errorf("path %q", gotPath)
	}
	dr := req["dateRanges"].([]any)[0].(map[string]any)
	if dr["startDate"] != "7daysAgo" || dr["endDate"] != "today" {
		t.Errorf("date range %v", dr)
	}
	if req["limit"] != "1000" {
		t.Errorf("limit %v", req["limit"])
	}
	and := req["dimensionFilter"].(map[string]any)["andGroup"].(map[string]any)["expressions"].([]any)
	if len(and) != 2 {
		t.Errorf("and group %v", and)
	}
	f0 := and[0].(map[string]any)["filter"].(map[string]any)
	if f0["fieldName"] != "country" || f0["stringFilter"].(map[string]any)["matchType"] != "EXACT" {
		t.Errorf("filter %v", f0)
	}
	ob := req["orderBys"].([]any)[0].(map[string]any)
	if ob["desc"] != true || ob["metric"].(map[string]any)["metricName"] != "sessions" {
		t.Errorf("orderBy %v", ob)
	}
	if rep.RowCount != 250 || !rep.Truncated || rep.CurrencyCode != "KRW" || rep.TimeZone != "Asia/Seoul" {
		t.Errorf("report %+v", rep)
	}
	if rep.Rows[0]["country"] != "KR" || rep.Rows[0]["sessions"] != "10" {
		t.Errorf("row %v", rep.Rows[0])
	}
}

func TestRunReportValidation(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { t.Error("must not call API") })
	ctx := context.Background()
	if _, err := c.RunReport(ctx, "1", ReportOptions{}); err == nil {
		t.Error("no metrics must fail")
	}
	if _, err := c.RunReport(ctx, "1", ReportOptions{Metrics: []string{"sessions"}, OrderBy: []OrderBy{{"nope", false}}}); err == nil {
		t.Error("unknown order-by must fail")
	}
	if _, err := c.RunReport(ctx, "1", ReportOptions{Metrics: []string{"sessions"}, Filters: []Filter{{"a", "regex", "x"}}}); err == nil {
		t.Error("unknown op must fail")
	}
	if _, err := c.RunReport(ctx, "", ReportOptions{Metrics: []string{"sessions"}}); err == nil {
		t.Error("empty property must fail")
	}
}

func TestRunRealtimeReport(t *testing.T) {
	var gotPath string
	var req map[string]any
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		req = body(t, r)
		io.WriteString(w, `{"metricHeaders":[{"name":"activeUsers"}],"rows":[{"metricValues":[{"value":"3"}]}],"rowCount":1}`)
	})
	rep, err := c.RunRealtimeReport(context.Background(), "properties/7", RealtimeOptions{Metrics: []string{"activeUsers"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(gotPath, "/properties/7:runRealtimeReport") {
		t.Errorf("path %q", gotPath)
	}
	mr := req["minuteRanges"].([]any)[0].(map[string]any)
	if mr["startMinutesAgo"] != float64(29) {
		t.Errorf("minute range %v", mr)
	}
	if req["limit"] != "100" || rep.Truncated || rep.Rows[0]["activeUsers"] != "3" {
		t.Errorf("limit %v report %+v", req["limit"], rep)
	}
}

func TestCheckCompatibility(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/properties/7:checkCompatibility") {
			t.Errorf("path %q", r.URL.Path)
		}
		io.WriteString(w, `{"dimensionCompatibilities":[{"compatibility":"INCOMPATIBLE","dimensionMetadata":{"apiName":"city"}}],
		"metricCompatibilities":[{"compatibility":"COMPATIBLE","metricMetadata":{"apiName":"sessions"}}]}`)
	})
	res, err := c.CheckCompatibility(context.Background(), "7", []string{"sessions"}, []string{"city"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Dimensions[0] != (CompatibilityItem{"city", "INCOMPATIBLE"}) || res.Metrics[0] != (CompatibilityItem{"sessions", "COMPATIBLE"}) {
		t.Errorf("%+v", res)
	}
}

func TestGetMetadata(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/properties/7/metadata") {
			t.Errorf("path %q", r.URL.Path)
		}
		io.WriteString(w, `{"dimensions":[{"apiName":"country","uiName":"Country","description":"user country"},{"apiName":"city","uiName":"City","description":"user city"}],
		"metrics":[{"apiName":"sessions","uiName":"Sessions","description":"visits","type":"TYPE_INTEGER"}]}`)
	})
	ctx := context.Background()
	all, err := c.GetMetadata(ctx, "7", MetadataOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Dimensions) != 2 || len(all.Metrics) != 1 || all.Dimensions[0].UIName != "" || all.Metrics[0].Description != "" {
		t.Errorf("names-only expected: %+v", all)
	}
	q, _ := c.GetMetadata(ctx, "7", MetadataOptions{Query: "COUNTRY"})
	if len(q.Dimensions) != 1 || q.Dimensions[0].Description != "user country" || len(q.Metrics) != 0 {
		t.Errorf("query: %+v", q)
	}
	k, _ := c.GetMetadata(ctx, "7", MetadataOptions{Kind: KindMetric})
	if len(k.Dimensions) != 0 || k.Metrics[0].Type != "TYPE_INTEGER" {
		t.Errorf("kind: %+v", k)
	}
	if _, err := c.GetMetadata(ctx, "7", MetadataOptions{Kind: "x"}); err == nil {
		t.Error("bad kind must fail")
	}
}

func TestAccountSummariesPaging(t *testing.T) {
	calls := 0
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			io.WriteString(w, `{"accountSummaries":[{"account":"accounts/1","displayName":"A","propertySummaries":[{"property":"properties/10","displayName":"P"}]}],"nextPageToken":"t2"}`)
			return
		}
		if r.URL.Query().Get("pageToken") != "t2" {
			t.Errorf("pageToken %q", r.URL.Query().Get("pageToken"))
		}
		io.WriteString(w, `{"accountSummaries":[{"account":"accounts/2","displayName":"B"}]}`)
	})
	got, err := c.AccountSummaries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Properties[0].Property != "properties/10" || len(got[1].Properties) != 0 {
		t.Errorf("%+v", got)
	}
}

func TestGetPropertyAndAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/properties/404") {
			w.WriteHeader(404)
			io.WriteString(w, `{"error":{"code":404,"message":"not found","status":"NOT_FOUND"}}`)
			return
		}
		io.WriteString(w, `{"name":"properties/1","displayName":"P","timeZone":"Asia/Seoul","currencyCode":"KRW","createTime":"2026-01-01T00:00:00Z"}`)
	})
	p, err := c.GetProperty(context.Background(), "1")
	if err != nil || p.TimeZone != "Asia/Seoul" || p.CurrencyCode != "KRW" {
		t.Fatalf("%+v %v", p, err)
	}
	_, err = c.GetProperty(context.Background(), "404")
	var ae *APIError
	if !errors.As(err, &ae) || ae.StatusCode != 404 {
		t.Errorf("want APIError 404, got %v", err)
	}
}
