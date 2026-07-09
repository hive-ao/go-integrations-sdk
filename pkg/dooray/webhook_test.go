// @author Seok Kyun. Choi.
// @since 2026-07-09
package dooray

import "testing"

func TestParseWebhook_KnownEvents(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		check   func(t *testing.T, event any)
	}{
		{
			name: "postCreated",
			payload: `{
				"hookEventType": "postCreated",
				"hookVersion": 2,
				"post": {
					"id": "post-1", "subject": "제목", "createdAt": "2026-07-09T10:00:00+09:00",
					"dueDate": "2026-07-10T18:00:00+09:00", "dueDateFlag": true,
					"updatedAt": "2026-07-09T10:00:00+09:00", "number": 42, "priority": "high",
					"parent": { "id": "parent-1", "number": "41", "subject": "부모 업무" },
					"tags": [{ "id": "tag-1", "name": "버그" }],
					"body": { "mimeType": "text/x-markdown", "content": "본문" },
					"users": {
						"from": { "type": "member", "member": { "organizationMemberId": "m-1", "name": "작성자" } },
						"to": [{ "type": "member", "member": { "organizationMemberId": "m-2", "name": "담당자" } }],
						"cc": []
					}
				},
				"tenant": { "id": "t-1" },
				"project": { "id": "p-1", "code": "DEV" },
				"source": { "type": "member", "member": { "id": "m-1", "name": "작성자", "userCode": "u1", "emailAddress": "a@b.com" } }
			}`,
			check: func(t *testing.T, event any) {
				e, ok := event.(*PostCreatedEvent)
				if !ok {
					t.Fatalf("wrong type %T", event)
				}
				if e.Post.ID != "post-1" || e.Post.Number != 42 || e.Post.Priority != "high" {
					t.Errorf("post fields mismatch: %+v", e.Post)
				}
				if !e.Post.DueDateFlag {
					t.Errorf("dueDateFlag = false, want true")
				}
				if e.Post.Parent == nil || e.Post.Parent.ID != "parent-1" {
					t.Errorf("parent mismatch: %+v", e.Post.Parent)
				}
				if len(e.Post.Tags) != 1 || e.Post.Tags[0].Name != "버그" {
					t.Errorf("tags mismatch: %+v", e.Post.Tags)
				}
				if e.Post.Users.From.Member == nil || e.Post.Users.From.Member.OrganizationMemberID != "m-1" {
					t.Errorf("users.from mismatch: %+v", e.Post.Users.From)
				}
				if e.Project.Code != "DEV" {
					t.Errorf("project.code = %q, want DEV", e.Project.Code)
				}
			},
		},
		{
			name: "postTagChanged",
			payload: `{
				"hookEventType": "postTagChanged", "hookVersion": 2,
				"addedTags": [{ "id": "tag-2", "name": "긴급" }],
				"removedTags": [{ "id": "tag-3", "name": "보류" }],
				"tags": [{ "id": "tag-2", "name": "긴급" }],
				"post": { "id": "post-1", "subject": "제목", "number": 42 },
				"project": { "id": "p-1", "code": "DEV" },
				"organization": { "id": "o-1" },
				"tenant": { "id": "t-1" },
				"source": { "type": "member", "member": { "id": "m-1", "name": "작성자", "userCode": "u1", "emailAddress": "a@b.com" } }
			}`,
			check: func(t *testing.T, event any) {
				e, ok := event.(*PostTagChangedEvent)
				if !ok {
					t.Fatalf("wrong type %T", event)
				}
				if len(e.AddedTags) != 1 || e.AddedTags[0].Name != "긴급" {
					t.Errorf("addedTags mismatch: %+v", e.AddedTags)
				}
				if len(e.RemovedTags) != 1 || e.RemovedTags[0].Name != "보류" {
					t.Errorf("removedTags mismatch: %+v", e.RemovedTags)
				}
				if e.Post.Number != 42 {
					t.Errorf("post.number = %d, want 42", e.Post.Number)
				}
			},
		},
		{
			name: "postWorkflowChanged",
			payload: `{
				"hookEventType": "postWorkflowChanged", "hookVersion": 2,
				"workflow": { "id": "wf-1", "names": [{ "locale": "ko_KR", "name": "진행" }], "class": "working" },
				"post": { "id": "post-1", "subject": "제목", "number": 42 },
				"project": { "id": "p-1", "code": "DEV" },
				"tenant": { "id": "t-1" },
				"source": { "type": "member", "member": { "id": "m-1", "name": "작성자", "userCode": "u1", "emailAddress": "a@b.com" } }
			}`,
			check: func(t *testing.T, event any) {
				e, ok := event.(*PostWorkflowChangedEvent)
				if !ok {
					t.Fatalf("wrong type %T", event)
				}
				if e.Workflow.Class != "working" || e.Workflow.ID != "wf-1" {
					t.Errorf("workflow mismatch: %+v", e.Workflow)
				}
			},
		},
		{
			name: "postDueDateChanged",
			payload: `{
				"hookEventType": "postDueDateChanged", "hookVersion": 2,
				"dueDate": "2026-07-15T18:00:00+09:00", "dueDateFlag": true,
				"post": { "id": "post-1", "subject": "제목", "number": 42 },
				"project": { "id": "p-1", "code": "DEV" },
				"tenant": { "id": "t-1" },
				"source": { "type": "member", "member": { "id": "m-1", "name": "작성자", "userCode": "u1", "emailAddress": "a@b.com" } }
			}`,
			check: func(t *testing.T, event any) {
				e, ok := event.(*PostDueDateChangedEvent)
				if !ok {
					t.Fatalf("wrong type %T", event)
				}
				if e.DueDate != "2026-07-15T18:00:00+09:00" || !e.DueDateFlag {
					t.Errorf("dueDate fields mismatch: %+v", e)
				}
			},
		},
		{
			name: "postSubjectChanged",
			payload: `{
				"hookEventType": "postSubjectChanged", "hookVersion": 2,
				"subject": "새 제목",
				"post": { "id": "post-1", "subject": "새 제목", "number": 42 },
				"project": { "id": "p-1", "code": "DEV" },
				"tenant": { "id": "t-1" },
				"source": { "type": "member", "member": { "id": "m-1", "name": "작성자", "userCode": "u1", "emailAddress": "a@b.com" } }
			}`,
			check: func(t *testing.T, event any) {
				e, ok := event.(*PostSubjectChangedEvent)
				if !ok {
					t.Fatalf("wrong type %T", event)
				}
				if e.Subject != "새 제목" {
					t.Errorf("subject = %q, want 새 제목", e.Subject)
				}
			},
		},
		{
			name: "postBodyChanged",
			payload: `{
				"hookEventType": "postBodyChanged", "hookVersion": 2,
				"body": { "content": "새 본문", "mimeType": "text/plain" },
				"post": { "id": "post-1", "subject": "제목", "number": 42 },
				"project": { "id": "p-1", "code": "DEV" },
				"tenant": { "id": "t-1" },
				"source": { "type": "member", "member": { "id": "m-1", "name": "작성자", "userCode": "u1", "emailAddress": "a@b.com" } }
			}`,
			check: func(t *testing.T, event any) {
				e, ok := event.(*PostBodyChangedEvent)
				if !ok {
					t.Fatalf("wrong type %T", event)
				}
				if e.Body.Content != "새 본문" || e.Body.MimeType != "text/plain" {
					t.Errorf("body mismatch: %+v", e.Body)
				}
			},
		},
		{
			name: "postUserChanged",
			payload: `{
				"hookEventType": "postUserChanged", "hookVersion": 2,
				"users": {
					"to": [{ "type": "member", "member": { "organizationMemberId": "m-2", "name": "담당자" } }],
					"cc": [{ "type": "emailUser", "emailUser": { "emailAddress": "cc@b.com", "name": "참조자" } }]
				},
				"post": { "id": "post-1", "subject": "제목", "number": 42 },
				"project": { "id": "p-1", "code": "DEV" },
				"tenant": { "id": "t-1" },
				"source": { "type": "member", "member": { "id": "m-1", "name": "작성자", "userCode": "u1", "emailAddress": "a@b.com" } }
			}`,
			check: func(t *testing.T, event any) {
				e, ok := event.(*PostUserChangedEvent)
				if !ok {
					t.Fatalf("wrong type %T", event)
				}
				if len(e.Users.To) != 1 || e.Users.To[0].Member == nil || e.Users.To[0].Member.OrganizationMemberID != "m-2" {
					t.Errorf("users.to mismatch: %+v", e.Users.To)
				}
				if len(e.Users.Cc) != 1 || e.Users.Cc[0].EmailUser == nil || e.Users.Cc[0].EmailUser.EmailAddress != "cc@b.com" {
					t.Errorf("users.cc mismatch: %+v", e.Users.Cc)
				}
			},
		},
		{
			name: "postMilestoneChanged",
			payload: `{
				"hookEventType": "postMilestoneChanged", "hookVersion": 2,
				"milestone": {
					"name": "1차 릴리즈", "id": "ms-1", "status": "open", "projectId": "p-1",
					"createdAt": "2026-07-01T00:00:00+09:00", "updatedAt": "2026-07-01T00:00:00+09:00",
					"startedAt": "2026-07-01T00:00:00+09:00", "endedAt": "2026-08-01T00:00:00+09:00"
				},
				"post": { "id": "post-1", "subject": "제목", "number": 42 },
				"project": { "id": "p-1", "code": "DEV" },
				"tenant": { "id": "t-1" },
				"source": { "type": "member", "member": { "id": "m-1", "name": "작성자", "userCode": "u1", "emailAddress": "a@b.com" } }
			}`,
			check: func(t *testing.T, event any) {
				e, ok := event.(*PostMilestoneChangedEvent)
				if !ok {
					t.Fatalf("wrong type %T", event)
				}
				if e.Milestone.Name != "1차 릴리즈" || e.Milestone.Status != "open" {
					t.Errorf("milestone mismatch: %+v", e.Milestone)
				}
			},
		},
		{
			name: "postCommentCreated",
			payload: `{
				"hookEventType": "postCommentCreated", "hookVersion": 2,
				"comment": {
					"id": "c-1", "subtype": "general", "createdAt": "2026-07-09T10:00:00+09:00",
					"body": { "mimeType": "text/x-markdown", "content": "댓글 내용" },
					"creator": { "type": "member", "member": { "organizationMemberId": "m-1", "name": "작성자" } }
				},
				"post": { "id": "post-1", "subject": "제목", "number": 42 },
				"project": { "id": "p-1", "code": "DEV" },
				"organization": { "id": "o-1" },
				"tenant": { "id": "t-1" },
				"source": { "type": "emailUser", "emailUser": { "name": "외부인", "emailAddress": "ext@b.com" } }
			}`,
			check: func(t *testing.T, event any) {
				e, ok := event.(*PostCommentCreatedEvent)
				if !ok {
					t.Fatalf("wrong type %T", event)
				}
				if e.Comment.Body.Content != "댓글 내용" {
					t.Errorf("comment body = %q", e.Comment.Body.Content)
				}
				if e.Source.EmailUser == nil || e.Source.EmailUser.EmailAddress != "ext@b.com" {
					t.Errorf("source.emailUser mismatch: %+v", e.Source.EmailUser)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			eventType, event, err := ParseWebhook([]byte(tc.payload))
			if err != nil {
				t.Fatalf("ParseWebhook: %v", err)
			}
			if string(eventType) != tc.name {
				t.Errorf("eventType = %q, want %q", eventType, tc.name)
			}
			tc.check(t, event)
		})
	}
}

// TestParseWebhook_DocumentedCasingQuirks verifies that encoding/json's
// case-insensitive key fallback decodes the exact field casing Dooray's docs
// show for users.from.member ("organizationmemberid") and postTagChanged
// ("removedtags"), which otherwise diverge from every other camelCase
// occurrence of the same field names.
func TestParseWebhook_DocumentedCasingQuirks(t *testing.T) {
	t.Run("postCreated users.from.member.organizationmemberid", func(t *testing.T) {
		payload := `{
			"hookEventType": "postCreated", "hookVersion": 2,
			"post": {
				"id": "post-1", "subject": "제목", "number": 42,
				"users": {
					"from": { "type": "member", "member": { "organizationmemberid": "m-1", "name": "작성자" } },
					"to": [], "cc": []
				}
			},
			"tenant": { "id": "t-1" }, "project": { "id": "p-1", "code": "DEV" },
			"source": { "type": "member", "member": { "id": "m-1", "name": "작성자" } }
		}`
		_, event, err := ParseWebhook([]byte(payload))
		if err != nil {
			t.Fatalf("ParseWebhook: %v", err)
		}
		e := event.(*PostCreatedEvent)
		if e.Post.Users.From.Member == nil || e.Post.Users.From.Member.OrganizationMemberID != "m-1" {
			t.Errorf("lowercase organizationmemberid did not decode: %+v", e.Post.Users.From)
		}
	})

	t.Run("postTagChanged removedtags", func(t *testing.T) {
		payload := `{
			"hookEventType": "postTagChanged", "hookVersion": 2,
			"addedTags": [], "removedtags": [{ "id": "tag-3", "name": "보류" }], "tags": [],
			"post": { "id": "post-1", "subject": "제목", "number": 42 },
			"project": { "id": "p-1", "code": "DEV" }, "organization": { "id": "o-1" },
			"tenant": { "id": "t-1" }, "source": { "type": "member", "member": { "id": "m-1", "name": "작성자" } }
		}`
		_, event, err := ParseWebhook([]byte(payload))
		if err != nil {
			t.Fatalf("ParseWebhook: %v", err)
		}
		e := event.(*PostTagChangedEvent)
		if len(e.RemovedTags) != 1 || e.RemovedTags[0].Name != "보류" {
			t.Errorf("lowercase removedtags did not decode: %+v", e.RemovedTags)
		}
	})
}

func TestParseWebhook_UnknownEventType(t *testing.T) {
	cases := []string{"postMoved", "postParentChanged", "stateChanged", "bogus"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			payload := `{"hookEventType": "` + name + `", "hookVersion": 2}`
			_, _, err := ParseWebhook([]byte(payload))
			if err == nil {
				t.Fatalf("ParseWebhook(%q): expected error, got nil", name)
			}
		})
	}
}
