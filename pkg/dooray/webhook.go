// @author Seok Kyun. Choi.
// @since 2026-07-09
package dooray

import (
	"encoding/json"
	"fmt"
)

// HookEventType identifies which project/task event a webhook payload represents
// (the payload's "hookEventType" field). See CreateProjectHookInput.SendEvents
// for events Dooray can send that have no constant here yet.
type HookEventType string

const (
	HookEventPostCreated          HookEventType = "postCreated"
	HookEventPostTagChanged       HookEventType = "postTagChanged"
	HookEventPostWorkflowChanged  HookEventType = "postWorkflowChanged"
	HookEventPostDueDateChanged   HookEventType = "postDueDateChanged"
	HookEventPostSubjectChanged   HookEventType = "postSubjectChanged"
	HookEventPostBodyChanged      HookEventType = "postBodyChanged"
	HookEventPostUserChanged      HookEventType = "postUserChanged"
	HookEventPostMilestoneChanged HookEventType = "postMilestoneChanged"
	HookEventPostCommentCreated   HookEventType = "postCommentCreated"
)

// HookPost is the brief post reference included in most hook payloads.
type HookPost struct {
	ID      string `json:"id"`
	Subject string `json:"subject"`
	Number  int    `json:"number"`
}

// HookProject is the brief project reference included in every hook payload.
type HookProject struct {
	ID   string `json:"id"`
	Code string `json:"code"`
}

// HookTenant is the tenant reference included in every hook payload.
type HookTenant struct {
	ID string `json:"id"`
}

// HookOrganization is the organization reference some hook payloads include.
type HookOrganization struct {
	ID string `json:"id"`
}

// HookMember identifies a Dooray member referenced by a hook payload (e.g. HookSource.Member).
type HookMember struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	UserCode     string `json:"userCode"`
	EmailAddress string `json:"emailAddress"`
}

// HookEmailUser identifies a non-member participant referenced by a hook payload.
type HookEmailUser struct {
	Name         string `json:"name"`
	EmailAddress string `json:"emailAddress"`
}

// HookSource describes who triggered the event: a Dooray member or an email user.
type HookSource struct {
	Type      string         `json:"type"` // "member" | "emailUser"
	Member    *HookMember    `json:"member,omitempty"`
	EmailUser *HookEmailUser `json:"emailUser,omitempty"`
}

// HookTag is a tag reference used across hook payloads.
type HookTag struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// HookGroupMember is a member entry inside a HookParticipant's group.
type HookGroupMember struct {
	OrganizationMemberID string `json:"organizationMemberId"`
	Name                 string `json:"name"`
}

// HookParticipant is a users.to/cc/from (or comment creator) entry: a member,
// email user, or project member group.
//
// Dooray's docs show users.from.member using a lowercase "organizationmemberid"
// key, unlike every other occurrence of that field ("organizationMemberId").
// encoding/json falls back to case-insensitive key matching when no exact tag
// match is found, so the camelCase tag below decodes both spellings.
type HookParticipant struct {
	Type   string `json:"type"` // "member" | "emailUser" | "group"
	Member *struct {
		OrganizationMemberID string `json:"organizationMemberId"`
		Name                 string `json:"name"`
	} `json:"member,omitempty"`
	EmailUser *struct {
		EmailAddress string `json:"emailAddress"`
		Name         string `json:"name"`
	} `json:"emailUser,omitempty"`
	Group *struct {
		ProjectMemberGroupID string            `json:"projectMemberGroupId"`
		Members              []HookGroupMember `json:"members"`
	} `json:"group,omitempty"`
}

// HookBody is mime-typed body content included in some hook payloads.
type HookBody struct {
	MimeType string `json:"mimeType"`
	Content  string `json:"content"`
}

// HookWorkflow is the post workflow (status) state in a postWorkflowChanged payload.
type HookWorkflow struct {
	ID    string `json:"id"`
	Names []struct {
		Locale string `json:"locale"`
		Name   string `json:"name"`
	} `json:"names"`
	Class string `json:"class"` // backlog | registered | working | closed
}

// HookMilestone is the post milestone state in a postMilestoneChanged payload.
type HookMilestone struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"` // open | closed
	ProjectID string `json:"projectId"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	StartedAt string `json:"startedAt"`
	EndedAt   string `json:"endedAt"`
}

// HookComment is the comment created in a postCommentCreated payload.
type HookComment struct {
	ID        string          `json:"id"`
	Subtype   string          `json:"subtype"` // general | from_email | sent_email
	CreatedAt string          `json:"createdAt"`
	Body      HookBody        `json:"body"`
	Creator   HookParticipant `json:"creator"`
}

// PostCreatedEvent is the payload for the postCreated hook event. Unlike the
// other events, Post here carries full detail (body, users, tags, parent), not
// just the brief id/subject/number.
type PostCreatedEvent struct {
	HookEventType HookEventType `json:"hookEventType"`
	HookVersion   int           `json:"hookVersion"`
	Post          struct {
		ID          string `json:"id"`
		Subject     string `json:"subject"`
		CreatedAt   string `json:"createdAt"`
		DueDate     string `json:"dueDate"`
		DueDateFlag bool   `json:"dueDateFlag"`
		UpdatedAt   string `json:"updatedAt"`
		Number      int    `json:"number"`
		Priority    string `json:"priority"`
		Parent      *struct {
			ID      string `json:"id"`
			Number  string `json:"number"`
			Subject string `json:"subject"`
		} `json:"parent,omitempty"`
		Tags  []HookTag `json:"tags"`
		Body  HookBody  `json:"body"`
		Users struct {
			From HookParticipant   `json:"from"`
			To   []HookParticipant `json:"to"`
			Cc   []HookParticipant `json:"cc"`
		} `json:"users"`
	} `json:"post"`
	Tenant  HookTenant  `json:"tenant"`
	Project HookProject `json:"project"`
	Source  HookSource  `json:"source"`
}

// PostTagChangedEvent is the payload for the postTagChanged hook event.
type PostTagChangedEvent struct {
	HookEventType HookEventType    `json:"hookEventType"`
	HookVersion   int              `json:"hookVersion"`
	AddedTags     []HookTag        `json:"addedTags"`
	RemovedTags   []HookTag        `json:"removedTags"` // docs show lowercase "removedtags"; see HookParticipant doc
	Tags          []HookTag        `json:"tags"`        // full tag list after the change
	Post          HookPost         `json:"post"`
	Project       HookProject      `json:"project"`
	Organization  HookOrganization `json:"organization"`
	Tenant        HookTenant       `json:"tenant"`
	Source        HookSource       `json:"source"`
}

// PostWorkflowChangedEvent is the payload for the postWorkflowChanged hook event.
type PostWorkflowChangedEvent struct {
	HookEventType HookEventType `json:"hookEventType"`
	HookVersion   int           `json:"hookVersion"`
	Workflow      HookWorkflow  `json:"workflow"`
	Post          HookPost      `json:"post"`
	Project       HookProject   `json:"project"`
	Tenant        HookTenant    `json:"tenant"`
	Source        HookSource    `json:"source"`
}

// PostDueDateChangedEvent is the payload for the postDueDateChanged hook event.
//
// DueDateFlag/DueDate combinations: no schedule (DueDateFlag=false); scheduled
// but undecided (DueDateFlag=true, DueDate=""); scheduled (DueDateFlag=true,
// DueDate set).
type PostDueDateChangedEvent struct {
	HookEventType HookEventType `json:"hookEventType"`
	HookVersion   int           `json:"hookVersion"`
	DueDate       string        `json:"dueDate"`
	DueDateFlag   bool          `json:"dueDateFlag"`
	Post          HookPost      `json:"post"`
	Project       HookProject   `json:"project"`
	Tenant        HookTenant    `json:"tenant"`
	Source        HookSource    `json:"source"`
}

// PostSubjectChangedEvent is the payload for the postSubjectChanged hook event.
type PostSubjectChangedEvent struct {
	HookEventType HookEventType `json:"hookEventType"`
	HookVersion   int           `json:"hookVersion"`
	Subject       string        `json:"subject"`
	Post          HookPost      `json:"post"`
	Project       HookProject   `json:"project"`
	Tenant        HookTenant    `json:"tenant"`
	Source        HookSource    `json:"source"`
}

// PostBodyChangedEvent is the payload for the postBodyChanged hook event.
type PostBodyChangedEvent struct {
	HookEventType HookEventType `json:"hookEventType"`
	HookVersion   int           `json:"hookVersion"`
	Body          HookBody      `json:"body"`
	Post          HookPost      `json:"post"`
	Project       HookProject   `json:"project"`
	Tenant        HookTenant    `json:"tenant"`
	Source        HookSource    `json:"source"`
}

// PostUserChangedEvent is the payload for the postUserChanged hook event.
// Users reflects the final to/cc state after the change, not a diff.
type PostUserChangedEvent struct {
	HookEventType HookEventType `json:"hookEventType"`
	HookVersion   int           `json:"hookVersion"`
	Users         struct {
		To []HookParticipant `json:"to"`
		Cc []HookParticipant `json:"cc"`
	} `json:"users"`
	Post    HookPost    `json:"post"`
	Project HookProject `json:"project"`
	Tenant  HookTenant  `json:"tenant"`
	Source  HookSource  `json:"source"`
}

// PostMilestoneChangedEvent is the payload for the postMilestoneChanged hook event.
type PostMilestoneChangedEvent struct {
	HookEventType HookEventType `json:"hookEventType"`
	HookVersion   int           `json:"hookVersion"`
	Milestone     HookMilestone `json:"milestone"`
	Post          HookPost      `json:"post"`
	Project       HookProject   `json:"project"`
	Tenant        HookTenant    `json:"tenant"`
	Source        HookSource    `json:"source"`
}

// PostCommentCreatedEvent is the payload for the postCommentCreated hook event.
type PostCommentCreatedEvent struct {
	HookEventType HookEventType    `json:"hookEventType"`
	HookVersion   int              `json:"hookVersion"`
	Comment       HookComment      `json:"comment"`
	Post          HookPost         `json:"post"`
	Project       HookProject      `json:"project"`
	Organization  HookOrganization `json:"organization"`
	Tenant        HookTenant       `json:"tenant"`
	Source        HookSource       `json:"source"`
}

// ParseWebhook reads payload's "hookEventType" field and unmarshals the rest
// into the matching typed event (e.g. *PostCreatedEvent, *PostCommentCreatedEvent).
// The caller type-switches on the returned value using the HookEventType constants.
//
// postParentChanged, postMoved, and the project-type events (stateChanged,
// codeChanged, memberChanged) are valid CreateProjectHookInput.SendEvents values
// but have no documented payload shape yet, so ParseWebhook returns an error for them.
func ParseWebhook(payload []byte) (HookEventType, any, error) {
	var probe struct {
		HookEventType HookEventType `json:"hookEventType"`
	}
	if err := json.Unmarshal(payload, &probe); err != nil {
		return "", nil, fmt.Errorf("parse hook event type: %w", err)
	}

	var event any
	switch probe.HookEventType {
	case HookEventPostCreated:
		event = &PostCreatedEvent{}
	case HookEventPostTagChanged:
		event = &PostTagChangedEvent{}
	case HookEventPostWorkflowChanged:
		event = &PostWorkflowChangedEvent{}
	case HookEventPostDueDateChanged:
		event = &PostDueDateChangedEvent{}
	case HookEventPostSubjectChanged:
		event = &PostSubjectChangedEvent{}
	case HookEventPostBodyChanged:
		event = &PostBodyChangedEvent{}
	case HookEventPostUserChanged:
		event = &PostUserChangedEvent{}
	case HookEventPostMilestoneChanged:
		event = &PostMilestoneChangedEvent{}
	case HookEventPostCommentCreated:
		event = &PostCommentCreatedEvent{}
	default:
		return probe.HookEventType, nil, fmt.Errorf("dooray: unsupported hook event type %q", probe.HookEventType)
	}

	if err := json.Unmarshal(payload, event); err != nil {
		return probe.HookEventType, nil, fmt.Errorf("parse hook payload: %w", err)
	}
	return probe.HookEventType, event, nil
}
