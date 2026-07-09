// @author Seok Kyun. Choi.
// @since 2026-07-09
package gitlab

// X-Gitlab-Event header values.
const (
	EventPush         = "Push Hook"
	EventMergeRequest = "Merge Request Hook"
	EventPipeline     = "Pipeline Hook"
	EventNote         = "Note Hook"
	EventIssue        = "Issue Hook"
)

// Project is a GitLab project reference included in most webhook events.
type Project struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	WebURL            string `json:"web_url"`
	PathWithNamespace string `json:"path_with_namespace"`
}

// User is a GitLab user, as returned by the REST API (FetchGroupMembers,
// FindUserByEmail) and as embedded in webhook event payloads.
type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

// Author is a commit author (name + email only, no user ID).
type Author struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Commit represents a single commit in a push event.
type Commit struct {
	ID        string `json:"id"`
	Message   string `json:"message"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	Author    Author `json:"author"`
	Timestamp string `json:"timestamp"`
}

// PushEvent represents a GitLab Push Hook event.
type PushEvent struct {
	ObjectKind string   `json:"object_kind"`
	Ref        string   `json:"ref"`
	Before     string   `json:"before"`
	After      string   `json:"after"`
	UserName   string   `json:"user_name"`
	UserEmail  string   `json:"user_email"`
	Project    Project  `json:"project"`
	Commits    []Commit `json:"commits"`
}

// MergeRequestEvent represents a GitLab Merge Request Hook event.
type MergeRequestEvent struct {
	ObjectKind       string       `json:"object_kind"`
	User             User         `json:"user"`
	Project          Project      `json:"project"`
	ObjectAttributes MRAttributes `json:"object_attributes"`
	Assignees        []User       `json:"assignees"`
}

// MRAttributes holds merge request details.
type MRAttributes struct {
	ID           int    `json:"id"`
	Title        string `json:"title"`
	State        string `json:"state"`
	URL          string `json:"url"`
	SourceBranch string `json:"source_branch"`
	TargetBranch string `json:"target_branch"`
	Action       string `json:"action"`
}

// PipelineEvent represents a GitLab Pipeline Hook event.
type PipelineEvent struct {
	ObjectKind       string             `json:"object_kind"`
	User             User               `json:"user"`
	Project          Project            `json:"project"`
	ObjectAttributes PipelineAttributes `json:"object_attributes"`
}

// PipelineAttributes holds pipeline details.
type PipelineAttributes struct {
	ID       int    `json:"id"`
	Status   string `json:"status"`
	Ref      string `json:"ref"`
	SHA      string `json:"sha"`
	URL      string `json:"url"`
	Duration int    `json:"duration"`
}

// NoteEvent represents a GitLab Note Hook event.
type NoteEvent struct {
	ObjectKind       string         `json:"object_kind"`
	User             User           `json:"user"`
	Project          Project        `json:"project"`
	ObjectAttributes NoteAttributes `json:"object_attributes"`
}

// NoteAttributes holds comment details.
type NoteAttributes struct {
	ID           int    `json:"id"`
	Note         string `json:"note"`
	NoteableType string `json:"noteable_type"`
	URL          string `json:"url"`
}

// IssueEvent represents a GitLab Issue Hook event.
type IssueEvent struct {
	ObjectKind       string          `json:"object_kind"`
	User             User            `json:"user"`
	Project          Project         `json:"project"`
	ObjectAttributes IssueAttributes `json:"object_attributes"`
	Assignees        []User          `json:"assignees"`
}

// IssueAttributes holds issue details.
type IssueAttributes struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	State  string `json:"state"`
	URL    string `json:"url"`
	Action string `json:"action"`
}
