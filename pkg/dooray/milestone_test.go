// @author Seok Kyun. Choi.
// @since 2026-07-26
package dooray

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListMilestones(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/project/v1/projects/p1/milestones" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("status"); got != "open" {
			t.Fatalf("status = %q", got)
		}
		_, _ = w.Write([]byte(`{"totalCount":1,"result":[{"id":"stage1","name":"단계 1","status":"open"}]}`))
	}))
	defer server.Close()

	client := New(server.URL, "token")
	items, total, err := client.ListMilestones("p1", ListMilestonesOptions{Status: "open", Size: 100})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != "stage1" {
		t.Fatalf("items = %#v, total = %d", items, total)
	}
}
