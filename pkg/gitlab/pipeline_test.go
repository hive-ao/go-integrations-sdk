// @author Seok Kyun. Choi.
// @since 2026-10-17
package gitlab

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetPipelineTestReport_MapsResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v4/projects/1/pipelines/7/test_report" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total_time":1.5,"total_count":10,"success_count":7,"failed_count":1,"skipped_count":1,"error_count":1,"test_suites":[{"name":"unit","total_count":10}]}`))
	}))
	defer server.Close()

	report, err := GetPipelineTestReport(newTestClient(t, server), "1", 7)
	if err != nil {
		t.Fatalf("GetPipelineTestReport: %v", err)
	}
	if report.TotalCount != 10 || report.SuccessCount != 7 || report.FailedCount != 1 || report.SkippedCount != 1 || report.ErrorCount != 1 {
		t.Errorf("counts = %+v", report)
	}
	if len(report.TestSuites) != 1 || report.TestSuites[0].Name != "unit" {
		t.Errorf("test_suites = %+v", report.TestSuites)
	}
}

func TestGetPipelineTestReport_ErrorIncludesProjectAndID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"404 Not found"}`, http.StatusNotFound)
	}))
	defer server.Close()

	_, err := GetPipelineTestReport(newTestClient(t, server), "grp/proj", 9)
	if err == nil {
		t.Fatal("want error")
	}
	if msg := err.Error(); !strings.Contains(msg, "grp/proj #9") {
		t.Errorf("error = %q", msg)
	}
}

func TestGetPipelineTestReportSummary_MapsResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v4/projects/1/pipelines/7/test_report_summary" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":{"time":1.5,"count":10,"success":7,"failed":1,"skipped":1,"error":1,"suite_error":null},"test_suites":[{"name":"unit","total_time":1.5,"total_count":10,"success_count":7,"failed_count":1,"skipped_count":1,"error_count":1,"build_ids":[42],"suite_error":null}]}`))
	}))
	defer server.Close()

	got, err := GetPipelineTestReportSummary(context.Background(), newTestClient(t, server), "1", 7)
	if err != nil {
		t.Fatalf("GetPipelineTestReportSummary: %v", err)
	}
	if got.Total.Count != 10 || got.Total.Success != 7 || got.Total.Failed != 1 || got.Total.Skipped != 1 || got.Total.Error != 1 {
		t.Errorf("total = %+v", got.Total)
	}
	if len(got.TestSuites) != 1 || got.TestSuites[0].Name != "unit" || got.TestSuites[0].SuccessCount != 7 || got.TestSuites[0].BuildIDs[0] != 42 {
		t.Errorf("test_suites = %+v", got.TestSuites)
	}
}

func TestGetPipelineTestReportSummary_ErrorIncludesProjectAndID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"404 Not found"}`, http.StatusNotFound)
	}))
	defer server.Close()

	_, err := GetPipelineTestReportSummary(context.Background(), newTestClient(t, server), "grp/proj", 9)
	if err == nil || !strings.Contains(err.Error(), "grp/proj #9") {
		t.Errorf("error = %v", err)
	}
}
