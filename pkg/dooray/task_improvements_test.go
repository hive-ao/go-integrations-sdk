// @author Seok Kyun. Choi.
// @since 2026-07-26
package dooray

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

func TestCreatePostWithInput(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/project/v1/projects/p1/posts" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		users := body["users"].(map[string]any)
		to := users["to"].([]any)
		member := to[0].(map[string]any)["member"].(map[string]any)
		if member["organizationMemberId"] != "m1" {
			t.Fatalf("assignee = %v", member)
		}
		if body["milestoneId"] != "stage1" || body["priority"] != "high" {
			t.Fatalf("metadata = %v", body)
		}
		_, _ = w.Write([]byte(`{"result":{"id":"post1"}}`))
	}))
	defer server.Close()

	client := New(server.URL, "token")
	id, err := client.CreatePostWithInput("p1", CreatePostInput{
		Subject: "subject", Body: "body",
		Users:       PostUsersInput{To: []PostUserInput{{OrganizationMemberID: "m1"}}},
		DueDate:     "2026-07-31T18:00:00+09:00",
		MilestoneID: "stage1",
		TagIDs:      []string{"tag1"},
		Priority:    "high",
	})
	if err != nil {
		t.Fatal(err)
	}
	if id != "post1" {
		t.Fatalf("id = %q", id)
	}
}

func TestUpdatePostWithInputCanReplaceUsers(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/project/v1/projects/p1/posts/post1" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		users := body["users"].(map[string]any)
		if len(users["to"].([]any)) != 0 {
			t.Fatalf("assignees = %v", users["to"])
		}
		cc := users["cc"].([]any)
		member := cc[0].(map[string]any)["member"].(map[string]any)
		if member["organizationMemberId"] != "m2" {
			t.Fatalf("references = %v", cc)
		}
		_, _ = w.Write([]byte(`{"result":null}`))
	}))
	defer server.Close()

	client := New(server.URL, "token")
	err := client.UpdatePostWithInput("p1", "post1", UpdatePostInput{
		Subject: "subject", Body: "body",
		Users: &PostUsersInput{To: []PostUserInput{}, CC: []PostUserInput{{OrganizationMemberID: "m2"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestListPostsFiltersAndRelations(t *testing.T) {
	t.Parallel()

	wantQuery := url.Values{
		"page": {"2"}, "size": {"50"}, "fromEmailAddress": {"author@example.com"},
		"fromMemberIds": {"from1,from2"}, "toMemberSize": {"0"}, "toMemberIds": {"to1"},
		"ccMemberIds": {"cc1"}, "tagIds": {"tag1"}, "parentPostId": {"parent1"},
		"postNumber": {"7"}, "postWorkflowClasses": {"working"}, "postWorkflowIds": {"wf1"},
		"milestoneIds": {"stage1"}, "subjects": {"subject"}, "createdAt": {"thisweek"},
		"updatedAt": {"today"}, "dueAt": {"next-7d"}, "order": {"-createdAt"},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !reflect.DeepEqual(r.URL.Query(), wantQuery) {
			t.Fatalf("query = %#v\nwant = %#v", r.URL.Query(), wantQuery)
		}
		_, _ = w.Write([]byte(`{"totalCount":1,"result":[{
			"id":"child1","number":8,"taskNumber":"DEV/8","subject":"child","priority":"normal",
			"parent":{"id":"parent1","number":7,"subject":"parent"},
			"milestone":{"id":"stage1","name":"단계 1"},
			"users":{"to":[{"type":"member","member":{"organizationMemberId":"to1"}}]}
		}]}`))
	}))
	defer server.Close()

	zero := 0
	client := New(server.URL, "token")
	posts, total, err := client.ListPosts("p1", ListPostsOptions{
		FromEmailAddress: "author@example.com", FromMemberIDs: []string{"from1", "from2"},
		ToMemberSize: &zero, ToMemberIDs: []string{"to1"}, CCMemberIDs: []string{"cc1"},
		TagIDs: []string{"tag1"}, ParentPostID: "parent1", PostNumber: 7,
		WorkflowClasses: []string{"working"}, WorkflowIDs: []string{"wf1"},
		MilestoneIDs: []string{"stage1"}, Subjects: []string{"subject"},
		CreatedAt: "thisweek", UpdatedAt: "today", DueAt: "next-7d",
		Order: "-createdAt", Page: 2, Size: 50,
	})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || posts[0].ParentPostID != "parent1" || posts[0].MilestoneID != "stage1" {
		t.Fatalf("posts = %#v, total = %d", posts, total)
	}
	if len(posts[0].Users) != 1 || posts[0].Users[0].MemberID != "to1" {
		t.Fatalf("users = %#v", posts[0].Users)
	}
}
