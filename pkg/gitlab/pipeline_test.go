// @author Seok Kyun. Choi.
// @since 2026-10-17
package gitlab

import (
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
