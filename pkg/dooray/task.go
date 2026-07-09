// @author Seok Kyun. Choi.
// @since 2026-07-09
package dooray

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Post represents a Dooray task post.
type Post struct {
	ID         string
	TaskNumber string // e.g. "DEV/42"
}

// ProjectInfo holds project identifiers resolved by code.
type ProjectInfo struct {
	ID     string
	WikiID string
	Code   string
}

// FindProject searches all accessible projects and returns the identifiers
// for the given code or, since Dooray URLs/API paths are id-based rather
// than code-based, the raw project id. Callers that resolve the same
// code/id repeatedly should cache this (expensive, paginated) lookup.
func (c *Client) FindProject(code string) (*ProjectInfo, error) {
	const size = 100
	for page := 0; ; page++ {
		u := fmt.Sprintf("%s/project/v1/projects?member=me&size=%d&page=%d", c.host, size, page)
		body, err := c.get(u)
		if err != nil {
			return nil, fmt.Errorf("fetch projects: %w", err)
		}
		var resp struct {
			TotalCount int `json:"totalCount"`
			Result     []struct {
				ID   string `json:"id"`
				Code string `json:"code"`
				Wiki struct {
					ID string `json:"id"`
				} `json:"wiki"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("parse projects: %w", err)
		}
		for _, r := range resp.Result {
			if r.Code == code || r.ID == code {
				return &ProjectInfo{ID: r.ID, WikiID: r.Wiki.ID, Code: r.Code}, nil
			}
		}
		if len(resp.Result) == 0 || (page+1)*size >= resp.TotalCount {
			break
		}
	}
	return nil, fmt.Errorf("project %q not found", code)
}

// CreatePost creates a new Dooray task and returns its post ID.
func (c *Client) CreatePost(projectID, subject, body string) (string, error) {
	payload := map[string]any{
		"subject": subject,
		"body": map[string]string{
			"mimeType": "text/x-markdown",
			"content":  body,
		},
		"priority": "none",
	}
	data, err := c.postJSON(c.projectBase(projectID)+"/posts", payload)
	if err != nil {
		return "", fmt.Errorf("create post: %w", err)
	}
	var resp struct {
		Result struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse create post response: %w", err)
	}
	return resp.Result.ID, nil
}

// UpdatePost updates the subject and body of an existing Dooray task.
func (c *Client) UpdatePost(projectID, postID, subject, body string) error {
	payload := map[string]any{
		"subject": subject,
		"body": map[string]string{
			"mimeType": "text/x-markdown",
			"content":  body,
		},
	}
	_, err := c.sendJSON(http.MethodPut, c.projectBase(projectID)+"/posts/"+postID, payload)
	if err != nil {
		return fmt.Errorf("update post: %w", err)
	}
	return nil
}

// UpdatePostTags replaces a post's tag assignments. Dooray's PUT
// /posts/{post-id} replaces the whole post in one request — there is no
// separate add/remove-tag endpoint — so this fetches the post's current
// subject/body first and resends them unchanged alongside the new tagIds.
// Calling this always replaces the full tag set; it cannot add or remove a
// single tag while leaving the others untouched.
func (c *Client) UpdatePostTags(projectID, postID string, tagIDs []string) error {
	current, err := c.GetPost(projectID, postID)
	if err != nil {
		return fmt.Errorf("fetch current post for tag update: %w", err)
	}
	payload := map[string]any{
		"subject": current.Subject,
		"body": map[string]string{
			"mimeType": "text/x-markdown",
			"content":  current.Body,
		},
		"tagIds": tagIDs,
	}
	_, err = c.sendJSON(http.MethodPut, c.projectBase(projectID)+"/posts/"+postID, payload)
	if err != nil {
		return fmt.Errorf("update post tags: %w", err)
	}
	return nil
}

// SetPostWorkflow changes a post's workflow (status) to the given workflow ID.
func (c *Client) SetPostWorkflow(projectID, postID, workflowID string) error {
	payload := map[string]any{"workflowId": workflowID}
	_, err := c.postJSON(c.projectBase(projectID)+"/posts/"+postID+"/set-workflow", payload)
	if err != nil {
		return fmt.Errorf("set post workflow: %w", err)
	}
	return nil
}

// SetPostDone marks a post done (its completion workflow class). If the
// completion class has multiple workflows, Dooray moves the post to its
// representative done state.
func (c *Client) SetPostDone(projectID, postID string) error {
	_, err := c.post(c.projectBase(projectID) + "/posts/" + postID + "/set-done")
	if err != nil {
		return fmt.Errorf("set post done: %w", err)
	}
	return nil
}

// FetchPostByNumber retrieves a post by its task number within a project.
func (c *Client) FetchPostByNumber(projectID, number string) (*Post, error) {
	n, err := strconv.Atoi(number)
	if err != nil {
		return nil, fmt.Errorf("invalid post number %q: %w", number, err)
	}
	// postNumber is Dooray's documented exact-match filter. An earlier
	// version of this code used postNumberFrom/postNumberTo, which Dooray
	// silently ignores as unknown parameters — that returned the default
	// unfiltered page instead of the requested post, and only "matched" by
	// coincidence when the target happened to be on that page.
	u := fmt.Sprintf("%s/posts?postNumber=%d", c.projectBase(projectID), n)
	data, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("fetch post by number: %w", err)
	}
	var resp struct {
		Result []struct {
			ID         string `json:"id"`
			TaskNumber string `json:"taskNumber"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse post: %w", err)
	}
	suffix := strconv.Itoa(n)
	for _, r := range resp.Result {
		if taskNumberSuffix(r.TaskNumber) == suffix {
			return &Post{ID: r.ID, TaskNumber: r.TaskNumber}, nil
		}
	}
	return nil, fmt.Errorf("post %s/%s not found", projectID, number)
}

// taskNumberSuffix extracts the numeric part from a taskNumber like "DEV/1" → "1".
func taskNumberSuffix(taskNumber string) string {
	if i := strings.LastIndex(taskNumber, "/"); i >= 0 {
		return taskNumber[i+1:]
	}
	return taskNumber
}

// ResolvePost resolves id to a post ID and task number, for callers (e.g.
// CLI post get/update commands) that accept either a task number or a full
// post ID. An id of 15+ characters is treated as a post ID directly (Dooray
// IDs are long snowflake-style numbers); shorter ids are treated as the task
// number (e.g. "42") and resolved via FetchPostByNumber.
func ResolvePost(client *Client, projectID, projectCode, id string) (postID, taskNumber string, err error) {
	if len(id) >= 15 {
		return id, projectCode + "/" + id, nil
	}
	p, err := client.FetchPostByNumber(projectID, id)
	if err != nil {
		return "", "", err
	}
	return p.ID, p.TaskNumber, nil
}

// PostSummary represents one post/task entry as returned by ListPosts.
type PostSummary struct {
	ID            string
	Number        int
	TaskNumber    string
	Subject       string
	WorkflowClass string
	WorkflowName  string
	Closed        bool
	DueDate       string
}

// ListPostsOptions holds filters for ListPosts. Zero values are omitted
// from the request. Multi-value filters map to Dooray's comma-separated
// query parameter convention (e.g. postWorkflowClasses={},{}).
type ListPostsOptions struct {
	TagIDs          []string
	WorkflowClasses []string
	WorkflowIDs     []string
	Subjects        []string
	Order           string
	Page            int
	Size            int
}

// ListPosts lists one page of posts (tasks) in a project, for callers that
// want CLI-style display fields. Callers collecting the full task record
// (e.g. for storage) should use FetchTasks instead.
func (c *Client) ListPosts(projectID string, opts ListPostsOptions) ([]PostSummary, int, error) {
	size := opts.Size
	if size <= 0 {
		size = 20
	}
	u := fmt.Sprintf("%s/posts?size=%d&page=%d", c.projectBase(projectID), size, opts.Page)
	if len(opts.TagIDs) > 0 {
		u += "&tagIds=" + url.QueryEscape(strings.Join(opts.TagIDs, ","))
	}
	if len(opts.WorkflowClasses) > 0 {
		u += "&postWorkflowClasses=" + url.QueryEscape(strings.Join(opts.WorkflowClasses, ","))
	}
	if len(opts.WorkflowIDs) > 0 {
		u += "&postWorkflowIds=" + url.QueryEscape(strings.Join(opts.WorkflowIDs, ","))
	}
	if len(opts.Subjects) > 0 {
		u += "&subjects=" + url.QueryEscape(strings.Join(opts.Subjects, ","))
	}
	if opts.Order != "" {
		u += "&order=" + url.QueryEscape(opts.Order)
	}

	body, err := c.get(u)
	if err != nil {
		return nil, 0, fmt.Errorf("list posts: %w", err)
	}
	var resp struct {
		TotalCount int `json:"totalCount"`
		Result     []struct {
			ID         string `json:"id"`
			Subject    string `json:"subject"`
			TaskNumber string `json:"taskNumber"`
			Closed     bool   `json:"closed"`
			DueDate    string `json:"dueDate"`
			Number     int    `json:"number"`
			Workflow   struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"workflow"`
			WorkflowClass string `json:"workflowClass"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, 0, fmt.Errorf("parse posts: %w", err)
	}
	items := make([]PostSummary, len(resp.Result))
	for i, r := range resp.Result {
		items[i] = PostSummary{
			ID:            r.ID,
			Number:        r.Number,
			TaskNumber:    r.TaskNumber,
			Subject:       r.Subject,
			WorkflowClass: r.WorkflowClass,
			WorkflowName:  r.Workflow.Name,
			Closed:        r.Closed,
			DueDate:       r.DueDate,
		}
	}
	return items, resp.TotalCount, nil
}

// PostDetail represents a single post's full detail, including body, for
// callers that want CLI-style display fields. Callers collecting the full
// task record should use FetchTaskDetail instead.
type PostDetail struct {
	TaskNumber    string
	Subject       string
	Body          string
	WorkflowClass string
	WorkflowName  string
	Closed        bool
	DueDate       string
	TagIDs        []string
}

// GetPost retrieves detail (including body) for one post by ID.
func (c *Client) GetPost(projectID, postID string) (*PostDetail, error) {
	u := c.projectBase(projectID) + "/posts/" + postID
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get post: %w", err)
	}
	var resp struct {
		Result struct {
			Subject    string `json:"subject"`
			TaskNumber string `json:"taskNumber"`
			Closed     bool   `json:"closed"`
			DueDate    string `json:"dueDate"`
			Workflow   struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"workflow"`
			WorkflowClass string `json:"workflowClass"`
			Tags          []struct {
				ID string `json:"id"`
			} `json:"tags"`
			Body struct {
				MimeType string `json:"mimeType"`
				Content  string `json:"content"`
			} `json:"body"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse post: %w", err)
	}
	tagIDs := make([]string, len(resp.Result.Tags))
	for i, t := range resp.Result.Tags {
		tagIDs[i] = t.ID
	}
	return &PostDetail{
		TaskNumber:    resp.Result.TaskNumber,
		Subject:       resp.Result.Subject,
		Body:          resp.Result.Body.Content,
		WorkflowClass: resp.Result.WorkflowClass,
		WorkflowName:  resp.Result.Workflow.Name,
		Closed:        resp.Result.Closed,
		DueDate:       resp.Result.DueDate,
		TagIDs:        tagIDs,
	}, nil
}

// TaskUser represents a user assigned to a task (to/cc/from role).
type TaskUser struct {
	Role         string // to | cc | from
	Type         string // member | emailUser | group
	MemberID     string // organizationMemberId (member type only)
	EmailAddress string // emailUser type only
	WorkflowID   string // to role only
	WorkflowName string
}

// TaskTag is a tag reference attached to a Task. It carries only the tag ID
// Dooray includes on a task record — for the tag's name/color/group, look
// it up via GetTag.
type TaskTag struct {
	ID string
}

// Task represents a Dooray task as returned by the list/detail API, with
// fields parsed into their typed Go representation. Callers that just need
// CLI-style display fields should use ListPosts/GetPost instead.
type Task struct {
	ID             string
	ProjectID      string
	PostNumber     string // e.g. "DEV/1"
	Subject        string
	WorkflowClass  string // registered | working | closed | backlog
	WorkflowID     string
	WorkflowName   string
	Priority       string
	Closed         bool
	DueDate        *time.Time
	DueDateFlag    bool
	StartedAt      *time.Time
	EndedAt        *time.Time
	MilestoneID    string
	MilestoneName  string
	ParentPostID   string
	AuthorType     string
	AuthorMemberID string
	Users          []TaskUser
	Tags           []TaskTag
	Body           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// FetchTaskByNumber retrieves a task by its post number within a project.
func (c *Client) FetchTaskByNumber(projectID, postNumber string) (*Task, error) {
	n, err := strconv.Atoi(postNumber)
	if err != nil {
		return nil, fmt.Errorf("invalid post number %q: %w", postNumber, err)
	}
	// postNumber is Dooray's documented exact-match filter (see the same
	// note on FetchPostByNumber above).
	u := fmt.Sprintf("%s/posts?postNumber=%d", c.projectBase(projectID), n)
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("fetch task by number: %w", err)
	}

	var resp struct {
		TotalCount int       `json:"totalCount"`
		Result     []taskRaw `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse task: %w", err)
	}
	if len(resp.Result) == 0 {
		return nil, fmt.Errorf("task %s/%s not found", projectID, postNumber)
	}
	// taskNumber 형식이 "DEV/1" 이므로 suffix 비교
	for _, raw := range resp.Result {
		if taskNumberSuffix(raw.TaskNumber) == postNumber {
			t := parseTask(raw, projectID)
			return &t, nil
		}
	}
	return nil, fmt.Errorf("task %s/%s not found in results (got taskNumbers: %v)", projectID, postNumber, taskNumbers(resp.Result))
}

// FetchTasks retrieves tasks with optional query parameters (pagination, date filters).
// params keys: createdAt, updatedAt, size, page, order (values url-encoded by caller).
func (c *Client) FetchTasks(projectID string, params url.Values) ([]Task, int, error) {
	u := c.projectBase(projectID) + "/posts"
	if len(params) > 0 {
		u += "?" + params.Encode()
	}
	body, err := c.get(u)
	if err != nil {
		return nil, 0, fmt.Errorf("fetch tasks: %w", err)
	}

	var resp struct {
		TotalCount int       `json:"totalCount"`
		Result     []taskRaw `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, 0, fmt.Errorf("parse tasks: %w", err)
	}

	tasks := make([]Task, len(resp.Result))
	for i, r := range resp.Result {
		tasks[i] = parseTask(r, projectID)
	}
	return tasks, resp.TotalCount, nil
}

// FetchTaskDetail retrieves a single task including body content, with
// fields parsed into their typed Go representation.
func (c *Client) FetchTaskDetail(projectID, postID string) (*Task, error) {
	body, err := c.get(c.projectBase(projectID) + "/posts/" + postID)
	if err != nil {
		return nil, fmt.Errorf("fetch task detail: %w", err)
	}

	var resp struct {
		Result taskRaw `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse task detail: %w", err)
	}
	t := parseTask(resp.Result, projectID)
	return &t, nil
}

func taskNumbers(raws []taskRaw) []string {
	nums := make([]string, len(raws))
	for i, r := range raws {
		nums[i] = r.TaskNumber
	}
	return nums
}

// taskRaw is the raw JSON shape returned by the Dooray posts API.
type taskRaw struct {
	ID            string `json:"id"`
	TaskNumber    string `json:"taskNumber"`
	Subject       string `json:"subject"`
	WorkflowClass string `json:"workflowClass"`
	Workflow      struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"workflow"`
	Priority    string `json:"priority"`
	Closed      bool   `json:"closed"`
	DueDate     string `json:"dueDate"`
	DueDateFlag bool   `json:"dueDateFlag"`
	StartedAt   string `json:"startedAt"`
	EndedAt     string `json:"endedAt"`
	Milestone   struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"milestone"`
	ParentPostID string `json:"parentPostId"`
	Users        struct {
		To []struct {
			Type   string `json:"type"`
			Member struct {
				OrganizationMemberID string `json:"organizationMemberId"`
			} `json:"member"`
			EmailAddress string `json:"emailAddress"`
			Workflow     struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"workflow"`
		} `json:"to"`
		CC []struct {
			Type   string `json:"type"`
			Member struct {
				OrganizationMemberID string `json:"organizationMemberId"`
			} `json:"member"`
			EmailAddress string `json:"emailAddress"`
		} `json:"cc"`
		// From은 Dooray API에서 단일 객체로 반환됨 (배열 아님)
		From struct {
			Type   string `json:"type"`
			Member struct {
				OrganizationMemberID string `json:"organizationMemberId"`
			} `json:"member"`
			EmailAddress string `json:"emailAddress"`
		} `json:"from"`
	} `json:"users"`
	Tags []struct {
		ID string `json:"id"`
	} `json:"tags"`
	Body struct {
		Content string `json:"content"`
	} `json:"body"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

func parseTask(r taskRaw, projectID string) Task {
	t := Task{
		ID:            r.ID,
		ProjectID:     projectID,
		PostNumber:    r.TaskNumber,
		Subject:       r.Subject,
		WorkflowClass: r.WorkflowClass,
		WorkflowID:    r.Workflow.ID,
		WorkflowName:  r.Workflow.Name,
		Priority:      r.Priority,
		Closed:        r.Closed,
		DueDateFlag:   r.DueDateFlag,
		MilestoneID:   r.Milestone.ID,
		MilestoneName: r.Milestone.Name,
		ParentPostID:  r.ParentPostID,
		Body:          r.Body.Content,
	}

	if r.DueDate != "" {
		if tt, err := time.Parse(time.RFC3339, r.DueDate); err == nil {
			t.DueDate = &tt
		}
	}
	if r.StartedAt != "" {
		if tt, err := time.Parse(time.RFC3339, r.StartedAt); err == nil {
			t.StartedAt = &tt
		}
	}
	if r.EndedAt != "" {
		if tt, err := time.Parse(time.RFC3339, r.EndedAt); err == nil {
			t.EndedAt = &tt
		}
	}
	if r.CreatedAt != "" {
		if tt, err := time.Parse(time.RFC3339, r.CreatedAt); err == nil {
			t.CreatedAt = tt
		}
	}
	if r.UpdatedAt != "" {
		if tt, err := time.Parse(time.RFC3339, r.UpdatedAt); err == nil {
			t.UpdatedAt = tt
		}
	}

	for _, u := range r.Users.To {
		t.Users = append(t.Users, TaskUser{
			Role: "to", Type: u.Type,
			MemberID:     u.Member.OrganizationMemberID,
			EmailAddress: u.EmailAddress,
			WorkflowID:   u.Workflow.ID, WorkflowName: u.Workflow.Name,
		})
		if t.AuthorType == "" && u.Type == "member" {
			t.AuthorType = "member"
			t.AuthorMemberID = u.Member.OrganizationMemberID
		}
	}
	for _, u := range r.Users.CC {
		t.Users = append(t.Users, TaskUser{
			Role: "cc", Type: u.Type,
			MemberID:     u.Member.OrganizationMemberID,
			EmailAddress: u.EmailAddress,
		})
	}
	if f := r.Users.From; f.Type != "" {
		t.Users = append(t.Users, TaskUser{
			Role:         "from",
			Type:         f.Type,
			MemberID:     f.Member.OrganizationMemberID,
			EmailAddress: f.EmailAddress,
		})
		if t.AuthorType == "" {
			t.AuthorType = f.Type
			t.AuthorMemberID = f.Member.OrganizationMemberID
		}
	}

	for _, tag := range r.Tags {
		t.Tags = append(t.Tags, TaskTag{ID: tag.ID})
	}

	return t
}
