// @author Seok Kyun. Choi.
// @since 2026-10-08
package dooray

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSearchMembers(t *testing.T) {
	t.Parallel()

	var pages []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/common/v1/members" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("name") != "양진혁" || q.Get("externalEmailAddresses") != "a@x.com,b@x.com" || q.Get("userCode") != "u1" {
			t.Fatalf("query = %v", q)
		}
		page := q.Get("page")
		pages = append(pages, page)
		if page == "0" {
			var items []string
			for i := 0; i < 100; i++ {
				items = append(items, fmt.Sprintf(`{"id":"m%d","name":"n","userCode":"u1","externalEmailAddress":"a@x.com","defaultOrganization":{"id":"o1"}}`, i))
			}
			_, _ = fmt.Fprintf(w, `{"totalCount":101,"result":[%s]}`, strings.Join(items, ","))
			return
		}
		_, _ = w.Write([]byte(`{"totalCount":101,"result":[{"id":"m100","name":"양진혁","userCode":"u1","externalEmailAddress":"b@x.com"}]}`))
	}))
	defer server.Close()

	got, err := New(server.URL, "t").SearchMembers(SearchMembersOptions{
		Name: "양진혁", ExternalEmailAddresses: []string{"a@x.com", " ", "b@x.com"}, UserCode: "u1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 101 || len(pages) != 2 {
		t.Fatalf("len = %d, pages = %v", len(got), pages)
	}
	if got[0].OrganizationMemberID != "m0" || got[0].OrganizationID != "o1" || got[100].Name != "양진혁" || got[100].Email != "b@x.com" {
		t.Fatalf("members = %#v / %#v", got[0], got[100])
	}
}

func TestSearchMembersRejectsEmptyFilter(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("unexpected request %s", r.URL)
	}))
	defer server.Close()

	_, err := New(server.URL, "t").SearchMembers(SearchMembersOptions{Name: " ", ExternalEmailAddresses: []string{""}})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGetMember(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/common/v1/members/m1" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"result":{"id":"m1","name":"양진혁","userCode":"yjh","externalEmailAddress":"y@x.com","defaultOrganization":{"id":"o1"}}}`))
	}))
	defer server.Close()

	m, err := New(server.URL, "t").GetMember("m1")
	if err != nil {
		t.Fatal(err)
	}
	if m.OrganizationMemberID != "m1" || m.Name != "양진혁" || m.Email != "y@x.com" || m.UserCode != "yjh" || m.OrganizationID != "o1" {
		t.Fatalf("member = %#v", m)
	}
}
